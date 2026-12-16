package admin_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/admin"
	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/identity"
	"github.com/commoddity/tributary/backend/server"
)

// fakeWriter records the mutations the handlers make.
type fakeWriter struct {
	created      []identity.User
	createdEmail string
	rolesSet     map[string][]string
	limitsSet    map[string]identity.Limits
	ticket       string
	err          error
}

func (f *fakeWriter) CreateUser(_ context.Context, email, _ string, limits identity.Limits) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	f.createdEmail = email
	f.created = append(f.created, identity.User{ID: "auth0|new", Email: email, Limits: limits})
	return "auth0|new", nil
}

func (f *fakeWriter) SetRoles(_ context.Context, userID string, roleIDs []string) error {
	if f.err != nil {
		return f.err
	}
	if f.rolesSet == nil {
		f.rolesSet = map[string][]string{}
	}
	f.rolesSet[userID] = roleIDs
	return nil
}

func (f *fakeWriter) UpdateLimits(_ context.Context, userID string, limits identity.Limits) error {
	if f.err != nil {
		return f.err
	}
	if f.limitsSet == nil {
		f.limitsSet = map[string]identity.Limits{}
	}
	f.limitsSet[userID] = limits
	return nil
}

func (f *fakeWriter) PasswordChangeTicket(_ context.Context, _, _ string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.ticket, nil
}

// fakeOverrides records cache invalidations.
type fakeOverrides struct{ invalidated []string }

func (f *fakeOverrides) Invalidate(subject string) { f.invalidated = append(f.invalidated, subject) }

// fakeSettings reads and writes the instance settings.
type fakeSettings struct {
	current admin.UsageSettings
	saved   admin.UsageSettings
	calls   int
}

func (f *fakeSettings) Settings(context.Context) (admin.UsageSettings, error) {
	return f.current, nil
}

func (f *fakeSettings) SaveSettings(_ context.Context, s admin.UsageSettings) error {
	f.saved = s
	f.calls++
	return nil
}

type fakeKeys struct {
	setSubject  string
	setProvider string
	setLabel    string
	setRaw      string
	calls       int
	err         error
}

func (f *fakeKeys) SetProviderKey(_ context.Context, subject, provider, label, rawKey string) (store.ProviderKeyMeta, error) {
	f.calls++
	f.setSubject = subject
	f.setProvider = provider
	f.setLabel = label
	f.setRaw = rawKey
	if f.err != nil {
		return store.ProviderKeyMeta{}, f.err
	}
	return store.ProviderKeyMeta{Provider: provider, Label: label, Last4: rawKey[len(rawKey)-4:]}, nil
}

func writeServerWithKeys(t *testing.T, w admin.UserWriter, keys admin.ProviderKeyStore, log *slog.Logger) *server.Server {
	t.Helper()
	srv := server.New(server.Options{
		Handler: slog.DiscardHandler, Auth: authtest.Token("admin-token", auth.AdminManage),
	})
	write := admin.WriteDeps{
		Writer: w, Overrides: &fakeOverrides{}, Settings: &fakeSettings{}, Keys: keys,
		Roles: []identity.Role{{ID: "rol_read", Name: "reader"}, {ID: "rol_admin", Name: "admin"}},
		Log:   log,
	}
	server.Mount(srv, server.Deps{Admin: &server.AdminDeps{Write: &write}})
	return srv
}

func writeServer(t *testing.T, w admin.UserWriter, ov *fakeOverrides, st admin.SettingsWriter) *server.Server {
	t.Helper()
	srv := server.New(server.Options{
		Handler: slog.DiscardHandler, Auth: authtest.Token("admin-token", auth.AdminManage),
	})
	srv.Handle("GET /who", auth.AdminManage, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, _ := auth.IdentityFromContext(r.Context())
		_, _ = w.Write([]byte(id.Subject))
	}))
	write := admin.WriteDeps{
		Writer: w, Overrides: ov, Settings: st,
		Roles: []identity.Role{{ID: "rol_read", Name: "reader"}, {ID: "rol_admin", Name: "admin"}},
		Log:   slog.New(slog.DiscardHandler),
	}
	server.Mount(srv, server.Deps{Admin: &server.AdminDeps{Write: &write}})
	return srv
}

func do(t *testing.T, srv *server.Server, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer admin-token")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func TestInviteUser(t *testing.T) {
	w := &fakeWriter{ticket: "https://auth.test/ticket/1"}
	ov := &fakeOverrides{}
	srv := writeServer(t, w, ov, &fakeSettings{})

	rec := do(t, srv, http.MethodPost, "/v1/admin/users", `{"email":"new@example.test","role":"reader"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["ticket"] != "https://auth.test/ticket/1" {
		t.Fatalf("ticket = %q", body["ticket"])
	}
	if w.createdEmail != "new@example.test" {
		t.Fatalf("created = %q", w.createdEmail)
	}
	if got := w.rolesSet["auth0|new"]; len(got) != 1 || got[0] != "rol_read" {
		t.Fatalf("roles = %v, want [rol_read]", got)
	}
}

func TestInviteValidates(t *testing.T) {
	tests := []struct {
		name string
		body string
		code int
	}{
		{name: "bad email", body: `{"email":"nope","role":"reader"}`, code: http.StatusBadRequest},
		{name: "unknown role", body: `{"email":"a@b.test","role":"wizard"}`, code: http.StatusBadRequest},
		{name: "empty body", body: `{}`, code: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &fakeWriter{ticket: "t"}
			srv := writeServer(t, w, &fakeOverrides{}, &fakeSettings{})
			rec := do(t, srv, http.MethodPost, "/v1/admin/users", tt.body)
			if rec.Code != tt.code {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tt.code, rec.Body.String())
			}
			if w.createdEmail != "" {
				t.Fatalf("the provider was called for an invalid request: %q", w.createdEmail)
			}
		})
	}
}

func TestSetRolesRefusesSelf(t *testing.T) {
	w := &fakeWriter{}
	ov := &fakeOverrides{}
	srv := server.New(server.Options{
		Handler: slog.DiscardHandler, Auth: authtest.Token("admin-token", auth.AdminManage),
	})
	write := admin.WriteDeps{
		Writer: w, Overrides: ov, Settings: &fakeSettings{},
		Roles: []identity.Role{{ID: "rol_admin", Name: "admin"}},
		Log:   slog.New(slog.DiscardHandler),
	}
	server.Mount(srv, server.Deps{Admin: &server.AdminDeps{Write: &write}})

	rec := do(t, srv, http.MethodPut, "/v1/admin/users/dev/roles", `{"role":"reader"}`)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403 when changing your own role", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["error"] != "cannot_change_own_role" {
		t.Fatalf("error = %q", body["error"])
	}
	if len(w.rolesSet) != 0 {
		t.Fatalf("the provider was called: %v", w.rolesSet)
	}
}

func TestSetRolesOtherUser(t *testing.T) {
	w := &fakeWriter{}
	ov := &fakeOverrides{}
	srv := writeServer(t, w, ov, &fakeSettings{})

	rec := do(t, srv, http.MethodPut, "/v1/admin/users/auth0|other/roles", `{"role":"admin"}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if got := w.rolesSet["auth0|other"]; len(got) != 1 || got[0] != "rol_admin" {
		t.Fatalf("roles = %v", got)
	}
}

func TestSetLimitsInvalidatesCache(t *testing.T) {
	w := &fakeWriter{}
	ov := &fakeOverrides{}
	srv := writeServer(t, w, ov, &fakeSettings{})

	rec := do(t, srv, http.MethodPut, "/v1/admin/users/auth0|other/limits",
		`{"daily_quick":5,"daily_research":2}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	got, ok := w.limitsSet["auth0|other"]
	if !ok || got.DailyQuick != 5 || got.DailyResearch != 2 {
		t.Fatalf("limits = %+v", got)
	}
	if len(ov.invalidated) != 1 || ov.invalidated[0] != "auth0|other" {
		t.Fatalf("invalidated = %v, want the target subject", ov.invalidated)
	}
}

func TestSetLimitsValidates(t *testing.T) {
	tests := []string{
		`{"daily_quick":-1}`,
		`{"daily_research":-1}`,
		`{"daily_quick":1000000}`,
	}
	for _, body := range tests {
		w := &fakeWriter{}
		srv := writeServer(t, w, &fakeOverrides{}, &fakeSettings{})
		rec := do(t, srv, http.MethodPut, "/v1/admin/users/auth0|u/limits", body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("body %s: status = %d, want 400", body, rec.Code)
		}
		if len(w.limitsSet) != 0 {
			t.Fatal("the provider was called for an invalid request")
		}
	}
}

func TestSaveSettings(t *testing.T) {
	st := &fakeSettings{}
	srv := writeServer(t, &fakeWriter{}, &fakeOverrides{}, st)

	rec := do(t, srv, http.MethodPut, "/v1/admin/settings",
		`{"daily_quick":25,"daily_research":2,"monthly_cap_usd":40}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if st.calls != 1 || st.saved.MonthlyCapUSD != 40 {
		t.Fatalf("saved = %+v", st.saved)
	}
}

func TestSaveSettingsValidates(t *testing.T) {
	st := &fakeSettings{}
	srv := writeServer(t, &fakeWriter{}, &fakeOverrides{}, st)
	rec := do(t, srv, http.MethodPut, "/v1/admin/settings", `{"monthly_cap_usd":-5}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if st.calls != 0 {
		t.Fatal("settings were written for an invalid request")
	}
}

func TestWriteRequiresAdmin(t *testing.T) {
	srv := server.New(server.Options{
		Handler: slog.DiscardHandler, Auth: authtest.Token("chat", auth.ChatUse),
	})
	write := admin.WriteDeps{
		Writer: &fakeWriter{}, Overrides: &fakeOverrides{}, Settings: &fakeSettings{},
		Log: slog.New(slog.DiscardHandler),
	}
	server.Mount(srv, server.Deps{Admin: &server.AdminDeps{Write: &write}})
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/users", strings.NewReader(`{"email":"a@b.test","role":"reader"}`))
	req.Header.Set("Authorization", "Bearer chat")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

func TestInviteWithKeyStoresKey(t *testing.T) {
	const planted = "sk-test-planted-invite-key-0001"
	var logBuf strings.Builder
	log := slog.New(slog.NewJSONHandler(&logBuf, nil))
	w := &fakeWriter{ticket: "https://auth.test/ticket/1"}
	keys := &fakeKeys{}
	srv := writeServerWithKeys(t, w, keys, log)

	rec := do(t, srv, http.MethodPost, "/v1/admin/users",
		`{"email":"new@example.test","role":"reader","key":"`+planted+`","label":"primary"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if keys.calls != 1 || keys.setSubject != "auth0|new" || keys.setProvider != "deepseek" ||
		keys.setLabel != "primary" || keys.setRaw != planted {
		t.Fatalf("store call = %+v", keys)
	}
	if strings.Contains(rec.Body.String(), planted) || strings.Contains(logBuf.String(), planted) {
		t.Fatal("the raw key appeared in the response or log")
	}
}

func TestInviteRejectsInvalidKeyBeforeCreatingUser(t *testing.T) {
	const bad = "not-a-deepseek-key-canary"
	var logBuf strings.Builder
	log := slog.New(slog.NewJSONHandler(&logBuf, nil))
	w := &fakeWriter{ticket: "t"}
	keys := &fakeKeys{}
	srv := writeServerWithKeys(t, w, keys, log)

	rec := do(t, srv, http.MethodPost, "/v1/admin/users",
		`{"email":"new@example.test","role":"reader","key":"`+bad+`"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if w.createdEmail != "" || keys.calls != 0 {
		t.Fatal("a provider or the key store was called for an invalid key")
	}
	if strings.Contains(rec.Body.String(), bad) || strings.Contains(logBuf.String(), bad) {
		t.Fatal("the rejected key appeared in the response or log")
	}
}

func TestSetKeyReturnsMetadataOnly(t *testing.T) {
	const planted = "sk-test-planted-replace-key-0002"
	var logBuf strings.Builder
	log := slog.New(slog.NewJSONHandler(&logBuf, nil))
	keys := &fakeKeys{}
	srv := writeServerWithKeys(t, &fakeWriter{}, keys, log)

	rec := do(t, srv, http.MethodPut, "/v1/admin/users/auth0|other/key",
		`{"key":"`+planted+`","label":"rotated"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Provider string `json:"provider"`
		Label    string `json:"label"`
		Last4    string `json:"last4"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body: %v %s", err, rec.Body.String())
	}
	if body.Provider != "deepseek" || body.Label != "rotated" || body.Last4 != planted[len(planted)-4:] {
		t.Fatalf("body = %+v", body)
	}
	if keys.setSubject != "auth0|other" || keys.setRaw != planted {
		t.Fatalf("store call = %+v", keys)
	}
	if strings.Contains(rec.Body.String(), planted) || strings.Contains(logBuf.String(), planted) {
		t.Fatal("the raw key appeared in the response or log")
	}
}

func TestSetKeyRejectsInvalidKeyAndRequiresAdmin(t *testing.T) {
	const bad = "pk-canary-not-a-key"
	keys := &fakeKeys{}
	srv := writeServerWithKeys(t, &fakeWriter{}, keys, slog.New(slog.DiscardHandler))

	rec := do(t, srv, http.MethodPut, "/v1/admin/users/auth0|other/key", `{"key":"`+bad+`"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid key status = %d, want 400", rec.Code)
	}
	if keys.calls != 0 {
		t.Fatal("the store was called for an invalid key")
	}

	chatSrv := server.New(server.Options{
		Handler: slog.DiscardHandler, Auth: authtest.Token("chat", auth.ChatUse),
	})
	write := admin.WriteDeps{Writer: &fakeWriter{}, Keys: keys, Log: slog.New(slog.DiscardHandler)}
	server.Mount(chatSrv, server.Deps{Admin: &server.AdminDeps{Write: &write}})
	req := httptest.NewRequest(http.MethodPut, "/v1/admin/users/auth0|other/key",
		strings.NewReader(`{"key":"sk-test-planted-requires-admin-0003"}`))
	req.Header.Set("Authorization", "Bearer chat")
	rec2 := httptest.NewRecorder()
	chatSrv.Handler().ServeHTTP(rec2, req)
	if rec2.Code != http.StatusForbidden {
		t.Fatalf("non-admin status = %d, want 403", rec2.Code)
	}
}
