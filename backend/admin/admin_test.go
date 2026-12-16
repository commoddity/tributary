package admin_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/admin"
	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/identity"
	"github.com/commoddity/tributary/backend/server"
)

// fakeDirectory serves a fixed user list and role set.
type fakeDirectory struct {
	users   []identity.User
	roles   []identity.Role
	members map[string][]string
	err     error
	calls   int
}

func (f *fakeDirectory) ListUsers(_ context.Context) ([]identity.User, error) {
	f.calls++
	return f.users, f.err
}

func (f *fakeDirectory) ListRoles(_ context.Context) ([]identity.Role, error) {
	return f.roles, f.err
}

func (f *fakeDirectory) RoleMembers(_ context.Context, _ []string) (map[string][]string, error) {
	return f.members, f.err
}

// fakeUsage serves the ledger figures the admin screen shows.
type fakeUsage struct {
	counts  map[string]int
	spendBy map[string]float64
	outBy   map[string]float64
	cap     float64
	daily   int
}

func (f *fakeUsage) DailyCountsBySubject(_ context.Context, _ time.Time) (map[string]int, error) {
	return f.counts, nil
}

func (f *fakeUsage) MonthlySpend(_ context.Context, _ time.Time, subject string) (float64, error) {
	return f.spendBy[subject], nil
}

func (f *fakeUsage) OutstandingReservations(_ context.Context, _ time.Time, subject string) (float64, error) {
	return f.outBy[subject], nil
}

func (f *fakeUsage) MonthlySpendBySubject(_ context.Context, _ time.Time) (map[string]float64, error) {
	return f.spendBy, nil
}

func (f *fakeUsage) OutstandingReservationsBySubject(_ context.Context, _ time.Time) (map[string]float64, error) {
	return f.outBy, nil
}

func (f *fakeUsage) Settings(_ context.Context) (admin.UsageSettings, error) {
	return admin.UsageSettings{DailyQuick: f.daily, MonthlyCapUSD: f.cap}, nil
}

func newServer(t *testing.T, dir admin.UserDirectory, usage admin.UsageReader) *server.Server {
	t.Helper()
	srv := server.New(server.Options{
		Handler: slog.DiscardHandler, Auth: authtest.Token("admin-token", auth.AdminManage),
	})
	read := admin.Deps{Directory: dir, Usage: usage}
	server.Mount(srv, server.Deps{Admin: &server.AdminDeps{Read: &read}})
	return srv
}

func get(t *testing.T, srv *server.Server, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func TestAdminUsersList(t *testing.T) {
	dir := &fakeDirectory{
		users: []identity.User{
			{ID: "auth0|a", Email: "a@example.test", Limits: identity.Limits{DailyQuick: 3}},
			{ID: "auth0|b", Email: "b@example.test"},
		},
		roles:   []identity.Role{{ID: "rol_1", Name: "reader"}},
		members: map[string][]string{"rol_1": {"auth0|a"}},
	}
	usage := &fakeUsage{counts: map[string]int{"auth0|a": 2}, spendBy: map[string]float64{"auth0|a": 1.25}, cap: 20, daily: 20}
	srv := newServer(t, dir, usage)

	rec := get(t, srv, "/v1/admin/users", "admin-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Users []struct {
			ID         string  `json:"id"`
			Role       string  `json:"role"`
			DailyUsed  int     `json:"daily_quick_used"`
			DailyLimit int     `json:"daily_quick_limit"`
			SpendUSD   float64 `json:"spend_usd"`
		} `json:"users"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v: %q", err, rec.Body.String())
	}
	if len(body.Users) != 2 {
		t.Fatalf("users = %d, want 2", len(body.Users))
	}
	if body.Users[0].DailyUsed != 2 {
		t.Fatalf("used = %d, want 2", body.Users[0].DailyUsed)
	}
	if body.Users[0].DailyLimit != 3 {
		t.Fatalf("limit = %d, want the override 3", body.Users[0].DailyLimit)
	}
	if body.Users[1].DailyLimit != 20 {
		t.Fatalf("limit = %d, want the default 20", body.Users[1].DailyLimit)
	}
	if body.Users[0].Role != "reader" {
		t.Fatalf("role = %q, want reader", body.Users[0].Role)
	}
	if body.Users[1].Role != "" {
		t.Fatalf("role = %q, want empty for a user with no role", body.Users[1].Role)
	}
	if body.Users[0].SpendUSD != 1.25 || body.Users[1].SpendUSD != 0 {
		t.Fatalf("spend = %v and %v, want 1.25 and 0", body.Users[0].SpendUSD, body.Users[1].SpendUSD)
	}
}

func TestAdminRequiresPermission(t *testing.T) {
	dir := &fakeDirectory{}
	usage := &fakeUsage{}
	srv := server.New(server.Options{
		Handler: slog.DiscardHandler, Auth: authtest.Token("chat-only", auth.ChatUse),
	})
	read := admin.Deps{Directory: dir, Usage: usage}
	server.Mount(srv, server.Deps{Admin: &server.AdminDeps{Read: &read}})

	if rec := get(t, srv, "/v1/admin/users", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("no token = %d, want 401", rec.Code)
	}
	if rec := get(t, srv, "/v1/admin/users", "chat-only"); rec.Code != http.StatusForbidden {
		t.Fatalf("wrong permission = %d, want 403", rec.Code)
	}
	if dir.calls != 0 {
		t.Fatal("the directory was called for a denied request")
	}
}

func TestAdminSettings(t *testing.T) {
	usage := &fakeUsage{cap: 15.5, daily: 30}
	srv := newServer(t, &fakeDirectory{}, usage)

	rec := get(t, srv, "/v1/admin/settings", "admin-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["monthly_cap_usd"] != 15.5 {
		t.Fatalf("cap = %v, want 15.5", body["monthly_cap_usd"])
	}
	if body["daily_quick"] != float64(30) {
		t.Fatalf("daily_quick = %v, want 30", body["daily_quick"])
	}
}

func TestAdminSpend(t *testing.T) {
	usage := &fakeUsage{
		spendBy: map[string]float64{"auth0|a": 3.0, "auth0|b": 0.25},
		outBy:   map[string]float64{"auth0|a": 0.5, "auth0|b": 0},
		cap:     20,
	}
	srv := newServer(t, &fakeDirectory{}, usage)

	rec := get(t, srv, "/v1/admin/spend", "admin-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var body struct {
		SpendUSD       float64 `json:"spend_usd"`
		OutstandingUSD float64 `json:"outstanding_usd"`
		CapUSD         float64 `json:"cap_usd"`
		Subjects       map[string]struct {
			SpendUSD       float64 `json:"spend_usd"`
			OutstandingUSD float64 `json:"outstanding_usd"`
		} `json:"subjects"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.SpendUSD != 3.25 || body.OutstandingUSD != 0.5 || body.CapUSD != 20 {
		t.Fatalf("body = %+v", body)
	}
	if body.Subjects["auth0|a"].SpendUSD != 3 || body.Subjects["auth0|a"].OutstandingUSD != 0.5 {
		t.Fatalf("subject a = %+v", body.Subjects["auth0|a"])
	}
	if body.Subjects["auth0|b"].SpendUSD != 0.25 {
		t.Fatalf("subject b = %+v", body.Subjects["auth0|b"])
	}
}

func TestAdminDirectoryError(t *testing.T) {
	srv := newServer(t, &fakeDirectory{err: errors.New("management down")}, &fakeUsage{})
	rec := get(t, srv, "/v1/admin/users", "admin-token")
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502 for a provider outage", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["error"] != "identity_unavailable" {
		t.Fatalf("body = %v", body)
	}
}

type fakeKeyReader struct {
	metas map[string]store.ProviderKeyMeta
	got   []string
}

func (f *fakeKeyReader) ListProviderKeyMeta(_ context.Context, subjects []string) (map[string]store.ProviderKeyMeta, error) {
	f.got = subjects
	out := map[string]store.ProviderKeyMeta{}
	for _, s := range subjects {
		if m, ok := f.metas[s]; ok {
			out[s] = m
		}
	}
	return out, nil
}

func newServerWithKeys(t *testing.T, dir admin.UserDirectory, usage admin.UsageReader, keys admin.ProviderKeyReader) *server.Server {
	t.Helper()
	srv := server.New(server.Options{
		Handler: slog.DiscardHandler, Auth: authtest.Token("admin-token", auth.AdminManage),
	})
	read := admin.Deps{Directory: dir, Usage: usage, Keys: keys}
	server.Mount(srv, server.Deps{Admin: &server.AdminDeps{Read: &read}})
	return srv
}

func TestAdminUsersKeyMetadata(t *testing.T) {
	dir := &fakeDirectory{
		users: []identity.User{
			{ID: "auth0|a", Email: "a@example.test"},
			{ID: "auth0|b", Email: "b@example.test"},
		},
	}
	usage := &fakeUsage{daily: 20}
	keys := &fakeKeyReader{metas: map[string]store.ProviderKeyMeta{
		"auth0|a": {Provider: "deepseek", Label: "primary", Last4: "abcd"},
	}}
	srv := newServerWithKeys(t, dir, usage, keys)

	rec := get(t, srv, "/v1/admin/users", "admin-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Users []struct {
			ID  string `json:"id"`
			Key *struct {
				Provider string `json:"provider"`
				Label    string `json:"label"`
				Last4    string `json:"last4"`
			} `json:"key"`
		} `json:"users"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body: %v %s", err, rec.Body.String())
	}
	if len(body.Users) != 2 {
		t.Fatalf("users = %d, want 2", len(body.Users))
	}
	if body.Users[0].Key == nil || body.Users[0].Key.Last4 != "abcd" || body.Users[0].Key.Label != "primary" {
		t.Fatalf("user a key = %+v", body.Users[0].Key)
	}
	if body.Users[1].Key != nil {
		t.Fatalf("user b key = %+v, want nil", body.Users[1].Key)
	}
	if strings.Contains(rec.Body.String(), "key_hash") || strings.Contains(rec.Body.String(), "ciphertext") {
		t.Fatal("response leaked key hash or ciphertext")
	}
}
