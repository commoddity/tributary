package identity

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

var _ UserReader = (*Management)(nil)

// Limits are the per-user daily overrides stored under app_metadata.tributary.
// A zero field means "use the instance default".
type Limits struct {
	DailyQuick    int `json:"daily_quick,omitempty"`
	DailyResearch int `json:"daily_research,omitempty"`
}

// User is one auth-server user as the admin screen needs it.
type User struct {
	ID            string
	Email         string
	EmailVerified bool
	Name          string
	Blocked       bool
	Limits        Limits
}

// Role is one auth-server role.
type Role struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ManagementSettings configure the Management API client.
type ManagementSettings struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	Client       *http.Client
	Log          *slog.Logger
	Now          func() time.Time
	// Audience overrides the Management API identifier. Empty means
	// `<issuer>/api/v2/`, which is the tenant's first domain.
	Audience string
}

// Management is an Auth0-compatible Management API client with a cached token.
type Management struct {
	issuer   string
	audience string
	clientID string
	secret   string
	client   *http.Client
	log      *slog.Logger
	now      func() time.Time

	mu     sync.Mutex
	token  string
	expiry time.Time
}

// tokenMargin refreshes this long before the reported expiry.
const tokenMargin = 60 * time.Second

// NewManagement validates settings and returns a client. Secrets come from the
// environment; nothing is read here.
func NewManagement(s ManagementSettings) (*Management, error) {
	if s.Issuer == "" {
		return nil, errors.New("identity: management issuer is required")
	}
	if s.ClientID == "" {
		return nil, errors.New("identity: management client id is required")
	}
	if s.ClientSecret == "" {
		return nil, errors.New("identity: management client secret is required")
	}
	if s.Client == nil {
		return nil, errors.New("identity: management client http.Client is required")
	}
	if s.Now == nil {
		s.Now = time.Now
	}
	if s.Log == nil {
		s.Log = discardLogger()
	}
	audience := s.Audience
	if audience == "" {
		audience = strings.TrimSuffix(s.Issuer, "/") + "/api/v2/"
	}
	return &Management{
		issuer: s.Issuer, audience: audience, clientID: s.ClientID, secret: s.ClientSecret,
		client: s.Client, log: s.Log, now: s.Now,
	}, nil
}

// ListUsers returns every user, following offset paging to the end.
func (m *Management) ListUsers(ctx context.Context) ([]User, error) {
	var out []User
	const perPage = 100
	for page := 0; page < 10; page++ {
		var body struct {
			Users []struct {
				UserID        string         `json:"user_id"`
				Email         string         `json:"email"`
				EmailVerified bool           `json:"email_verified"`
				Name          string         `json:"name"`
				Blocked       bool           `json:"blocked"`
				AppMetadata   map[string]any `json:"app_metadata"`
			} `json:"users"`
			Total int `json:"total"`
		}
		q := url.Values{}
		q.Set("page", fmt.Sprint(page))
		q.Set("per_page", fmt.Sprint(perPage))
		q.Set("include_totals", "true")
		if err := m.do(ctx, http.MethodGet, "/api/v2/users?"+q.Encode(), nil, &body); err != nil {
			return nil, err
		}
		for _, u := range body.Users {
			out = append(out, User{
				ID: u.UserID, Email: u.Email, EmailVerified: u.EmailVerified,
				Name: u.Name, Blocked: u.Blocked, Limits: limitsFrom(u.AppMetadata),
			})
		}
		if len(body.Users) < perPage || len(out) >= body.Total {
			break
		}
	}
	return out, nil
}

// User returns one user by id, including its app_metadata limits.
func (m *Management) User(ctx context.Context, id string) (User, error) {
	var body struct {
		UserID        string         `json:"user_id"`
		Email         string         `json:"email"`
		EmailVerified bool           `json:"email_verified"`
		Name          string         `json:"name"`
		Blocked       bool           `json:"blocked"`
		AppMetadata   map[string]any `json:"app_metadata"`
	}
	if err := m.do(ctx, http.MethodGet, "/api/v2/users/"+url.PathEscape(id), nil, &body); err != nil {
		return User{}, err
	}
	return User{
		ID: body.UserID, Email: body.Email, EmailVerified: body.EmailVerified,
		Name: body.Name, Blocked: body.Blocked, Limits: limitsFrom(body.AppMetadata),
	}, nil
}

// ListRoles returns the auth server's roles.
func (m *Management) ListRoles(ctx context.Context) ([]Role, error) {
	var roles []Role
	if err := m.do(ctx, http.MethodGet, "/api/v2/roles?per_page=100", nil, &roles); err != nil {
		return nil, err
	}
	return roles, nil
}

// RoleMembers returns each role's member user ids. It is one call per role,
// not one per user, so the admin table never becomes N+1.
func (m *Management) RoleMembers(ctx context.Context, roleIDs []string) (map[string][]string, error) {
	out := make(map[string][]string, len(roleIDs))
	for _, id := range roleIDs {
		var users []struct {
			UserID string `json:"user_id"`
		}
		if err := m.do(ctx, http.MethodGet,
			"/api/v2/roles/"+url.PathEscape(id)+"/users?per_page=100", nil, &users); err != nil {
			return nil, err
		}
		ids := make([]string, 0, len(users))
		for _, u := range users {
			ids = append(ids, u.UserID)
		}
		out[id] = ids
	}
	return out, nil
}

// CreateUser creates a user on connection and returns its id.
func (m *Management) CreateUser(ctx context.Context, email, connection string, limits Limits) (string, error) {
	password, err := generatedPassword()
	if err != nil {
		return "", err
	}
	body := map[string]any{
		"connection":     connection,
		"email":          email,
		"password":       password,
		"email_verified": false,
	}
	if limits != (Limits{}) {
		body["app_metadata"] = map[string]any{"tributary": limits}
	}
	var created struct {
		UserID string `json:"user_id"`
	}
	if err := m.do(ctx, http.MethodPost, "/api/v2/users", body, &created); err != nil {
		return "", err
	}
	if created.UserID == "" {
		return "", errors.New("identity: management create user returned no id")
	}
	return created.UserID, nil
}

// generatedPassword returns a high-entropy throwaway password. It never leaves
// this function: the invitee sets their own via a ticket.
func generatedPassword() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("identity: generate invite password: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// SetRoles replaces a user's roles with roleIDs. The Management API's DELETE
// removes only the roles it names, so read the current memberships first.
func (m *Management) SetRoles(ctx context.Context, userID string, roleIDs []string) error {
	path := "/api/v2/users/" + url.PathEscape(userID) + "/roles"
	var current []struct {
		ID string `json:"id"`
	}
	if err := m.do(ctx, http.MethodGet, path, nil, &current); err != nil {
		return err
	}
	if len(current) > 0 {
		existing := make([]string, 0, len(current))
		for _, r := range current {
			existing = append(existing, r.ID)
		}
		if err := m.do(ctx, http.MethodDelete, path, map[string]any{"roles": existing}, nil); err != nil &&
			!errors.Is(err, errNotFound) {
			return err
		}
	}
	return m.do(ctx, http.MethodPost, path, map[string]any{"roles": roleIDs}, nil)
}

// UpdateLimits writes app_metadata.tributary, merging the existing object.
// PATCH merges app_metadata at the top level, so the whole tributary object is
// sent each time rather than a partial one.
func (m *Management) UpdateLimits(ctx context.Context, userID string, limits Limits) error {
	path := "/api/v2/users/" + url.PathEscape(userID)
	return m.do(ctx, http.MethodPatch, path, map[string]any{
		"app_metadata": map[string]any{"tributary": limits},
	}, nil)
}

// PasswordChangeTicket returns a one-time URL the operator sends to the invitee.
func (m *Management) PasswordChangeTicket(ctx context.Context, userID, resultURL string) (string, error) {
	body := map[string]any{"user_id": userID, "mark_email_as_verified": true}
	if resultURL != "" {
		body["result_url"] = resultURL
	}
	var out struct {
		Ticket string `json:"ticket"`
	}
	if err := m.do(ctx, http.MethodPost, "/api/v2/tickets/password-change", body, &out); err != nil {
		return "", err
	}
	if out.Ticket == "" {
		return "", errors.New("identity: management ticket returned no url")
	}
	return out.Ticket, nil
}

// Connection is one auth-server connection as the sign-up guard needs it.
type Connection struct {
	Name          string
	DisableSignUp bool
}

// ListConnections returns the tenant's connections. zeroauthy implements the list
// endpoint and answers 400 for a single connection fetched by name, so the guard
// reads the list and matches by name.
func (m *Management) ListConnections(ctx context.Context) ([]Connection, error) {
	var raw []struct {
		Name    string `json:"name"`
		Options struct {
			DisableSignUp *bool `json:"disable_signup"`
		} `json:"options"`
	}
	if err := m.do(ctx, http.MethodGet, "/api/v2/connections?per_page=100", nil, &raw); err != nil {
		return nil, err
	}
	out := make([]Connection, 0, len(raw))
	for _, c := range raw {
		disabled := c.Options.DisableSignUp != nil && *c.Options.DisableSignUp
		out = append(out, Connection{Name: c.Name, DisableSignUp: disabled})
	}
	return out, nil
}

// Connection returns one connection by name. A name that is not in the tenant's
// list is errNotFound, which callers treat as unreadable.
func (m *Management) Connection(ctx context.Context, name string) (Connection, error) {
	conns, err := m.ListConnections(ctx)
	if err != nil {
		return Connection{}, err
	}
	for _, c := range conns {
		if c.Name == name {
			return c, nil
		}
	}
	return Connection{}, errNotFound
}

// errNotFound lets SetRoles treat a missing membership as already cleared.
var errNotFound = errors.New("identity: management not found")

// do performs one Management API call, refreshing the token once on a 401.
func (m *Management) do(ctx context.Context, method, path string, body, out any) error {
	for attempt := 0; attempt < 2; attempt++ {
		token, err := m.accessToken(ctx, attempt > 0)
		if err != nil {
			return err
		}
		status, raw, err := m.request(ctx, method, path, body, token)
		if err != nil {
			return err
		}
		switch {
		case status == http.StatusUnauthorized && attempt == 0:
			continue
		case status == http.StatusUnauthorized:
			return ErrManagementUnauthorized
		case status == http.StatusTooManyRequests:
			return ErrRateLimited
		case status == http.StatusConflict:
			return fmt.Errorf("identity: management %s %s: %w", method, path, ErrManagementConflict)
		case status == http.StatusBadRequest:
			return fmt.Errorf("identity: management %s %s: %w", method, path, ErrManagementRejected)
		case status == http.StatusNotFound:
			return fmt.Errorf("identity: management %s %s: %w", method, path, errNotFound)
		case status < 200 || status >= 300:
			return fmt.Errorf("identity: management %s %s: status %d", method, path, status)
		}
		if out == nil {
			return nil
		}
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("identity: management %s %s: %w", method, path, err)
		}
		return nil
	}
	return ErrManagementUnauthorized
}

func (m *Management) request(ctx context.Context, method, path string, body any, token string) (int, []byte, error) {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimSuffix(m.issuer, "/")+path, reader)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := m.client.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("identity: management %s %s: %w", method, path, err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return 0, nil, err
	}
	return res.StatusCode, raw, nil
}

// accessToken returns the cached token, fetching a new one when it is missing,
// inside the refresh margin, or when force is set.
func (m *Management) accessToken(ctx context.Context, force bool) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !force && m.token != "" && m.now().Add(tokenMargin).Before(m.expiry) {
		return m.token, nil
	}
	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", m.clientID)
	form.Set("client_secret", m.secret)
	form.Set("audience", m.audience)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimSuffix(m.issuer, "/")+"/oauth/token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	res, err := m.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("identity: management token: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("identity: management token: status %d", res.StatusCode)
	}
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", fmt.Errorf("identity: management token: %w", err)
	}
	if out.AccessToken == "" {
		return "", errors.New("identity: management token: empty token")
	}
	m.token = out.AccessToken
	m.expiry = m.now().Add(time.Duration(out.ExpiresIn) * time.Second)
	m.log.Info("management_token", "outcome", "success")
	return m.token, nil
}

// limitsFrom reads app_metadata.tributary. A missing or malformed object leaves
// the zero Limits, which means "use the instance default".
func limitsFrom(meta map[string]any) Limits {
	if meta == nil {
		return Limits{}
	}
	raw, ok := meta["tributary"]
	if !ok {
		return Limits{}
	}
	obj, ok := raw.(map[string]any)
	if !ok {
		return Limits{}
	}
	return Limits{DailyQuick: intFrom(obj["daily_quick"]), DailyResearch: intFrom(obj["daily_research"])}
}

func intFrom(v any) int {
	switch n := v.(type) {
	case float64:
		if n < 0 {
			return 0
		}
		return int(n)
	case int:
		if n < 0 {
			return 0
		}
		return n
	}
	return 0
}
