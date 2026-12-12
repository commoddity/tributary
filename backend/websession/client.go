package websession

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// maxTokenResponse caps what the authorization server may return.
const maxTokenResponse = 1 << 20

// ClientConfig is the confidential client's settings.
type ClientConfig struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	Audience     string
	RedirectURI  string
	// Scope is what the browser app may ask for. offline_access is what makes a
	// refresh token available at all.
	Scope string
}

// Client talks to the authorization server as a confidential client.
//
// The web app no longer holds a secret and no longer sees a token. This client
// performs the code exchange and the refresh instead, which is what makes the
// browser-only client unnecessary. The authorization server may live anywhere:
// every call here is server-to-server.
type Client struct {
	cfg    ClientConfig
	http   *http.Client
	now    func() time.Time
	lookup func(ctx context.Context) (Endpoints, error)
}

// Endpoints are the authorization server URLs this client uses.
type Endpoints struct {
	Authorize  string `json:"authorization_endpoint"`
	Token      string `json:"token_endpoint"`
	EndSession string `json:"end_session_endpoint"`
	Issuer     string `json:"issuer"`
}

// NewClient returns a client. It errors when a required setting is missing.
func NewClient(cfg ClientConfig, httpClient *http.Client, now func() time.Time) (*Client, error) {
	switch {
	case cfg.Issuer == "":
		return nil, errors.New("websession: issuer is required")
	case cfg.ClientID == "":
		return nil, errors.New("websession: client_id is required")
	case cfg.ClientSecret == "":
		return nil, errors.New("websession: client_secret is required")
	case cfg.RedirectURI == "":
		return nil, errors.New("websession: redirect_uri is required")
	}
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	if now == nil {
		now = time.Now
	}
	c := &Client{cfg: cfg, http: httpClient, now: now}
	c.lookup = c.discover
	return c, nil
}

// SetDiscovery replaces the discovery lookup. Tests use it.
func (c *Client) SetDiscovery(fn func(ctx context.Context) (Endpoints, error)) { c.lookup = fn }

// ClientID reports the public client id, for the sign-out redirect.
func (c *Client) ClientID() string { return c.cfg.ClientID }

// AuthorizeURL builds the sign-in request the browser is sent to.
func (c *Client) AuthorizeURL(ep Endpoints, state, nonce, challenge string) string {
	u, err := url.Parse(ep.Authorize)
	if err != nil {
		return ep.Authorize
	}
	q := u.Query()
	q.Set("response_type", "code")
	q.Set("client_id", c.cfg.ClientID)
	q.Set("redirect_uri", c.cfg.RedirectURI)
	if c.cfg.Audience != "" {
		q.Set("audience", c.cfg.Audience)
	}
	q.Set("scope", c.cfg.Scope)
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	q.Set("state", state)
	q.Set("nonce", nonce)
	u.RawQuery = q.Encode()
	return u.String()
}

// Begin returns the URL to send the browser to and the values to keep for the
// callback: the state, and the verifier and nonce joined by a dot.
func (c *Client) Begin(ctx context.Context) (target, state, pending string, err error) {
	ep, err := c.lookup(ctx)
	if err != nil {
		return "", "", "", err
	}
	verifier, err := randomToken()
	if err != nil {
		return "", "", "", err
	}
	nonce, err := randomToken()
	if err != nil {
		return "", "", "", err
	}
	state, err = randomToken()
	if err != nil {
		return "", "", "", err
	}
	return c.AuthorizeURL(ep, state, nonce, challengeFor(verifier)), state, verifier + "." + nonce, nil
}

// Verifier splits the value Begin returned as pending.
func Verifier(pending string) string {
	verifier, _, _ := strings.Cut(pending, ".")
	return verifier
}

// Nonce splits the value Begin returned as pending.
func Nonce(pending string) string {
	_, nonce, _ := strings.Cut(pending, ".")
	return nonce
}

// Exchange completes a sign-in: the code and verifier become tokens.
func (c *Client) Exchange(ctx context.Context, code, verifier string) (Tokens, error) {
	ep, err := c.lookup(ctx)
	if err != nil {
		return Tokens{}, err
	}
	return c.token(ctx, ep.Token, url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {c.cfg.RedirectURI},
		"code_verifier": {verifier},
	})
}

// Refresh trades a refresh token for a new access token.
func (c *Client) Refresh(ctx context.Context, refreshToken string) (Tokens, error) {
	ep, err := c.lookup(ctx)
	if err != nil {
		return Tokens{}, err
	}
	return c.token(ctx, ep.Token, url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
	})
}

// LogoutURL returns the authorization server's end-session URL, empty when it
// publishes none.
func (c *Client) LogoutURL(ctx context.Context, postLogout string) string {
	ep, err := c.lookup(ctx)
	if err != nil || ep.EndSession == "" {
		return ""
	}
	u, err := url.Parse(ep.EndSession)
	if err != nil {
		return ""
	}
	q := u.Query()
	q.Set("client_id", c.cfg.ClientID)
	if postLogout != "" {
		q.Set("post_logout_redirect_uri", postLogout)
	}
	u.RawQuery = q.Encode()
	return u.String()
}

func (c *Client) token(ctx context.Context, endpoint string, form url.Values) (Tokens, error) {
	// client_secret_post: a confidential client authenticates its own exchange.
	form.Set("client_id", c.cfg.ClientID)
	form.Set("client_secret", c.cfg.ClientSecret)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return Tokens{}, fmt.Errorf("websession: token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return Tokens{}, fmt.Errorf("websession: token exchange: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxTokenResponse))
	if err != nil {
		return Tokens{}, fmt.Errorf("websession: read token response: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		// The body names the OAuth error (invalid_grant and so on), which is what an
		// operator needs; the secret is never in it.
		return Tokens{}, fmt.Errorf("websession: token endpoint answered %d: %s", res.StatusCode, truncate(body, 300))
	}
	var payload struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		IDToken      string `json:"id_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return Tokens{}, fmt.Errorf("websession: decode token response: %w", err)
	}
	if payload.AccessToken == "" {
		return Tokens{}, errors.New("websession: token response has no access_token")
	}
	return Tokens{
		AccessToken:  payload.AccessToken,
		RefreshToken: payload.RefreshToken,
		IDToken:      payload.IDToken,
		ExpiresAt:    c.now().Add(time.Duration(payload.ExpiresIn) * time.Second),
	}, nil
}

func (c *Client) discover(ctx context.Context) (Endpoints, error) {
	u := strings.TrimSuffix(c.cfg.Issuer, "/") + "/.well-known/openid-configuration"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return Endpoints{}, fmt.Errorf("websession: discovery request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return Endpoints{}, fmt.Errorf("websession: discovery: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return Endpoints{}, fmt.Errorf("websession: discovery answered %d", res.StatusCode)
	}
	var ep Endpoints
	if err := json.NewDecoder(io.LimitReader(res.Body, maxTokenResponse)).Decode(&ep); err != nil {
		return Endpoints{}, fmt.Errorf("websession: decode discovery: %w", err)
	}
	if ep.Token == "" || ep.Authorize == "" {
		return Endpoints{}, errors.New("websession: discovery is missing an endpoint")
	}
	// Some servers report the issuer with and some without the trailing slash;
	// comparing trimmed keeps that one character from failing startup.
	if strings.TrimSuffix(ep.Issuer, "/") != strings.TrimSuffix(c.cfg.Issuer, "/") {
		return Endpoints{}, fmt.Errorf("websession: discovery issuer %q does not match %q", ep.Issuer, c.cfg.Issuer)
	}
	return ep, nil
}

// challengeFor returns the S256 PKCE challenge for verifier.
func challengeFor(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func randomToken() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}

// StateMatches compares two states without leaking their difference in timing.
func StateMatches(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func truncate(b []byte, n int) string {
	if len(b) <= n {
		return string(b)
	}
	return string(b[:n]) + "…"
}
