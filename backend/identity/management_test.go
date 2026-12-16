package identity

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// mgmtServer is a fake Auth0-compatible Management API.
type mgmtServer struct {
	ts     *httptest.Server
	mu     sync.Mutex
	tokens int64
	calls  []string
	users  []map[string]any
	roles  []map[string]any
	conns  []map[string]any
	// status is returned instead of 200 when set.
	status int
	// pageSize forces paging when non-zero.
	pageSize int
}

func newMgmtServer(t *testing.T) *mgmtServer {
	t.Helper()
	m := &mgmtServer{
		users: []map[string]any{
			{"user_id": "auth0|a", "email": "a@example.test", "app_metadata": map[string]any{"tributary": map[string]any{"daily_quick": 5}}},
			{"user_id": "auth0|b", "email": "b@example.test"},
		},
		roles: []map[string]any{{"id": "rol_1", "name": "reader"}, {"id": "rol_2", "name": "admin"}},
		conns: []map[string]any{
			{"name": "Username-Password-Authentication", "options": map[string]any{"disable_signup": true}},
			{"name": "open-signup", "options": map[string]any{"disable_signup": false}},
		},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&m.tokens, 1)
		if err := r.ParseForm(); err != nil {
			t.Errorf("token form: %v", err)
		}
		if r.Form.Get("grant_type") != "client_credentials" {
			t.Errorf("grant_type = %q", r.Form.Get("grant_type"))
		}
		if r.Form.Get("audience") != m.issuer()+"/api/v2/" {
			t.Errorf("audience = %q, want %q", r.Form.Get("audience"), m.issuer()+"/api/v2/")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "mgt-token", "expires_in": 3600})
	})
	mux.HandleFunc("/api/v2/users", func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		m.calls = append(m.calls, "users")
		status, pageSize := m.status, m.pageSize
		m.mu.Unlock()
		if status != 0 {
			w.WriteHeader(status)
			return
		}
		perPage := len(m.users)
		start := 0
		if pageSize > 0 {
			perPage = pageSize
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"start":  start,
			"limit":  perPage,
			"length": len(m.users),
			"total":  len(m.users),
			"users":  m.users,
		})
	})
	mux.HandleFunc("/api/v2/connections", func(w http.ResponseWriter, _ *http.Request) {
		m.mu.Lock()
		m.calls = append(m.calls, "connections")
		status := m.status
		conns := m.conns
		m.mu.Unlock()
		if status != 0 {
			w.WriteHeader(status)
			return
		}
		_ = json.NewEncoder(w).Encode(conns)
	})
	mux.HandleFunc("/api/v2/roles", func(w http.ResponseWriter, _ *http.Request) {
		m.mu.Lock()
		m.calls = append(m.calls, "roles")
		status := m.status
		m.mu.Unlock()
		if status != 0 {
			w.WriteHeader(status)
			return
		}
		_ = json.NewEncoder(w).Encode(m.roles)
	})
	m.ts = httptest.NewTLSServer(mux)
	t.Cleanup(m.ts.Close)
	return m
}

func (m *mgmtServer) issuer() string { return m.ts.URL }

func (m *mgmtServer) tokenCalls() int { return int(atomic.LoadInt64(&m.tokens)) }

func newMgmt(t *testing.T, m *mgmtServer) *Management {
	t.Helper()
	mg, err := NewManagement(ManagementSettings{
		Issuer: m.issuer(), ClientID: "admin-client", ClientSecret: "secret",
		Client: m.ts.Client(), Log: slog.New(slog.DiscardHandler), Now: time.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return mg
}

func TestManagementListUsers(t *testing.T) {
	m := newMgmtServer(t)
	mg := newMgmt(t, m)

	users, err := mg.ListUsers(t.Context())
	if err != nil {
		t.Fatalf("ListUsers: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("users = %d, want 2", len(users))
	}
	if users[0].ID != "auth0|a" || users[0].Email != "a@example.test" {
		t.Fatalf("user = %+v", users[0])
	}
	if users[0].Limits.DailyQuick != 5 {
		t.Fatalf("limits = %+v, want daily_quick 5", users[0].Limits)
	}
	if users[1].Limits.DailyQuick != 0 {
		t.Fatalf("absent metadata should leave limits zero, got %+v", users[1].Limits)
	}
}

func TestManagementTokenCached(t *testing.T) {
	m := newMgmtServer(t)
	mg := newMgmt(t, m)
	for range 3 {
		if _, err := mg.ListRoles(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if got := m.tokenCalls(); got != 1 {
		t.Fatalf("token requests = %d, want 1 (cached)", got)
	}
}

func TestManagementTokenRefreshedNearExpiry(t *testing.T) {
	m := newMgmtServer(t)
	now := time.Now()
	var mu sync.Mutex
	mg, err := NewManagement(ManagementSettings{
		Issuer: m.issuer(), ClientID: "c", ClientSecret: "s", Client: m.ts.Client(),
		Log: slog.New(slog.DiscardHandler),
		Now: func() time.Time { mu.Lock(); defer mu.Unlock(); return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mg.ListRoles(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := mg.ListRoles(t.Context()); err != nil {
		t.Fatal(err)
	}
	if m.tokenCalls() != 1 {
		t.Fatalf("token requests = %d, want 1", m.tokenCalls())
	}
	mu.Lock()
	now = now.Add(3600 * time.Second)
	mu.Unlock()
	if _, err := mg.ListRoles(t.Context()); err != nil {
		t.Fatal(err)
	}
	if m.tokenCalls() != 2 {
		t.Fatalf("token requests = %d, want 2 after expiry", m.tokenCalls())
	}
}

func TestManagementRetriesOnceOn401(t *testing.T) {
	m := newMgmtServer(t)
	var n int64
	m.ts.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/oauth/token") {
			atomic.AddInt64(&m.tokens, 1)
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "t", "expires_in": 3600})
			return
		}
		if atomic.AddInt64(&n, 1) == 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{{"id": "rol_1", "name": "reader"}})
	})
	mg := newMgmt(t, m)
	roles, err := mg.ListRoles(t.Context())
	if err != nil {
		t.Fatalf("ListRoles after one 401: %v", err)
	}
	if len(roles) != 1 {
		t.Fatalf("roles = %d", len(roles))
	}
	if m.tokenCalls() != 2 {
		t.Fatalf("token requests = %d, want 2 (initial + refresh)", m.tokenCalls())
	}
}

func TestManagementTypedErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		want   error
	}{
		{name: "rate limited", status: http.StatusTooManyRequests, want: ErrRateLimited},
		{name: "unauthorized", status: http.StatusUnauthorized, want: ErrManagementUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newMgmtServer(t)
			m.status = tt.status
			mg := newMgmt(t, m)
			_, err := mg.ListRoles(t.Context())
			if err == nil {
				t.Fatal("err = nil")
			}
			if !isErr(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestManagementConnection(t *testing.T) {
	t.Run("disabled sign-up", func(t *testing.T) {
		m := newMgmtServer(t)
		mg := newMgmt(t, m)
		c, err := mg.Connection(t.Context(), "Username-Password-Authentication")
		if err != nil {
			t.Fatalf("Connection: %v", err)
		}
		if !c.DisableSignUp {
			t.Fatal("DisableSignUp = false, want true")
		}
	})
	t.Run("enabled sign-up", func(t *testing.T) {
		m := newMgmtServer(t)
		mg := newMgmt(t, m)
		c, err := mg.Connection(t.Context(), "open-signup")
		if err != nil {
			t.Fatalf("Connection: %v", err)
		}
		if c.DisableSignUp {
			t.Fatal("DisableSignUp = true, want false")
		}
	})
	t.Run("missing connection", func(t *testing.T) {
		m := newMgmtServer(t)
		mg := newMgmt(t, m)
		if _, err := mg.Connection(t.Context(), "no-such-connection"); !errors.Is(err, errNotFound) {
			t.Fatalf("err = %v, want errNotFound", err)
		}
	})
	t.Run("unreadable connection", func(t *testing.T) {
		m := newMgmtServer(t)
		m.status = http.StatusInternalServerError
		mg := newMgmt(t, m)
		if _, err := mg.Connection(t.Context(), "Username-Password-Authentication"); err == nil {
			t.Fatal("err = nil, want an error")
		}
	})
}

func TestManagementNewValidates(t *testing.T) {
	if _, err := NewManagement(ManagementSettings{ClientID: "c", ClientSecret: "s", Client: http.DefaultClient}); err == nil {
		t.Fatal("NewManagement accepted an empty issuer")
	}
	if _, err := NewManagement(ManagementSettings{Issuer: "https://a.test/", ClientSecret: "s", Client: http.DefaultClient}); err == nil {
		t.Fatal("NewManagement accepted an empty client id")
	}
	if _, err := NewManagement(ManagementSettings{Issuer: "https://a.test/", ClientID: "c", Client: http.DefaultClient}); err == nil {
		t.Fatal("NewManagement accepted an empty secret")
	}
}

func isErr(err, want error) bool { return errors.Is(err, want) }

func TestSetRolesRemovesExistingRolesBeforeAssigning(t *testing.T) {
	m := newMgmtServer(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/oauth/token", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "mgt-token", "expires_in": 3600})
	})
	var calls []string
	mux.HandleFunc("/api/v2/users/", func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		body := ""
		if r.Body != nil {
			buf := make([]byte, 512)
			n, _ := r.Body.Read(buf)
			body = string(buf[:n])
		}
		calls = append(calls, r.Method+" "+body)
		m.mu.Unlock()
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/roles"):
			_ = json.NewEncoder(w).Encode([]map[string]any{{"id": "rol_old", "name": "reader"}})
		case r.Method == http.MethodDelete || r.Method == http.MethodPost:
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusOK)
		}
	})
	m.ts = httptest.NewTLSServer(mux)
	t.Cleanup(m.ts.Close)
	mg := newMgmt(t, m)
	if err := mg.SetRoles(t.Context(), "auth0|other", []string{"rol_new"}); err != nil {
		t.Fatalf("SetRoles: %v", err)
	}
	if len(calls) != 3 {
		t.Fatalf("calls = %v, want GET roles, DELETE current, POST new", calls)
	}
	if !strings.HasPrefix(calls[1], "DELETE") || !strings.Contains(calls[1], "rol_old") || strings.Contains(calls[1], "rol_new") {
		t.Fatalf("delete call = %q, want the user's existing roles only", calls[1])
	}
	if !strings.HasPrefix(calls[2], "POST") || !strings.Contains(calls[2], "rol_new") {
		t.Fatalf("post call = %q, want the new role", calls[2])
	}
}

func TestCreateUserSendsThrowawayPasswordAndReturnsID(t *testing.T) {
	m := newMgmtServer(t)
	seen := map[string]any{}
	m.ts.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/oauth/token") {
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "t", "expires_in": 3600})
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/api/v2/users" {
			_ = json.NewDecoder(r.Body).Decode(&seen)
			_ = json.NewEncoder(w).Encode(map[string]any{"user_id": "auth0|new"})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})
	mg := newMgmt(t, m)
	id, err := mg.CreateUser(t.Context(), "new@example.test", "Username-Password-Authentication", Limits{})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if id != "auth0|new" {
		t.Fatalf("id = %q", id)
	}
	pw, _ := seen["password"].(string)
	if len(pw) < 32 {
		t.Fatalf("password length = %d, want a long random throwaway", len(pw))
	}
	if seen["connection"] != "Username-Password-Authentication" || seen["email"] != "new@example.test" {
		t.Fatalf("body = %v", seen)
	}
	if seen["app_metadata"] != nil {
		t.Fatalf("zero limits should omit app_metadata, got %v", seen["app_metadata"])
	}
}

func TestCreateUserIncludesLimitsMetadata(t *testing.T) {
	m := newMgmtServer(t)
	var seen map[string]any
	m.ts.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/oauth/token") {
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "t", "expires_in": 3600})
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&seen)
		_ = json.NewEncoder(w).Encode(map[string]any{"user_id": "auth0|new"})
	})
	mg := newMgmt(t, m)
	if _, err := mg.CreateUser(t.Context(), "new@example.test", "conn", Limits{DailyQuick: 7}); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	meta, _ := seen["app_metadata"].(map[string]any)
	trib, _ := meta["tributary"].(map[string]any)
	if trib == nil || trib["daily_quick"] != float64(7) {
		t.Fatalf("app_metadata = %v", seen["app_metadata"])
	}
}

func TestPasswordChangeTicketReturnsOneTimeURL(t *testing.T) {
	m := newMgmtServer(t)
	var seen map[string]any
	m.ts.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/oauth/token") {
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "t", "expires_in": 3600})
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/api/v2/tickets/password-change" {
			_ = json.NewDecoder(r.Body).Decode(&seen)
			_ = json.NewEncoder(w).Encode(map[string]any{"ticket": "https://auth.test/cb?ticket=t1"})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})
	mg := newMgmt(t, m)
	ticket, err := mg.PasswordChangeTicket(t.Context(), "auth0|new", "https://app.test/")
	if err != nil {
		t.Fatalf("PasswordChangeTicket: %v", err)
	}
	if ticket != "https://auth.test/cb?ticket=t1" {
		t.Fatalf("ticket = %q", ticket)
	}
	if seen["user_id"] != "auth0|new" || seen["result_url"] != "https://app.test/" || seen["mark_email_as_verified"] != true {
		t.Fatalf("body = %v", seen)
	}
}

func TestUpdateLimitsPatchesAppMetadata(t *testing.T) {
	m := newMgmtServer(t)
	var method, path string
	var seen map[string]any
	m.ts.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/oauth/token") {
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "t", "expires_in": 3600})
			return
		}
		method, path = r.Method, r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&seen)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	})
	mg := newMgmt(t, m)
	if err := mg.UpdateLimits(t.Context(), "auth0|u", Limits{DailyQuick: 7, DailyResearch: 2}); err != nil {
		t.Fatalf("UpdateLimits: %v", err)
	}
	if method != http.MethodPatch || !strings.HasSuffix(path, "/api/v2/users/auth0|u") {
		t.Fatalf("%s %s", method, path)
	}
	meta, _ := seen["app_metadata"].(map[string]any)
	trib, _ := meta["tributary"].(map[string]any)
	if trib["daily_quick"] != float64(7) || trib["daily_research"] != float64(2) {
		t.Fatalf("body = %v", seen)
	}
}
