package admin_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/admin"
	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/balance"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/identity"
	"github.com/commoddity/tributary/backend/server"
)

type fakeBalanceReader struct {
	reading balance.Reading
	err     error
	calls   int
	lastKey string
}

func (f *fakeBalanceReader) Read(_ context.Context, req balance.Request) (balance.Reading, error) {
	f.calls++
	f.lastKey = req.Key
	return f.reading, f.err
}

type fakeBalanceStore struct {
	latest  map[string]store.BalanceSample
	delta   store.BalanceDelta
	records []store.BalanceSample
	err     error
}

func (f *fakeBalanceStore) Record(_ context.Context, s store.BalanceSample) error {
	f.records = append(f.records, s)
	return f.err
}

func (f *fakeBalanceStore) Latest(_ context.Context, _, subject string) (store.BalanceSample, bool, error) {
	s, ok := f.latest[subject]
	return s, ok, f.err
}

func (f *fakeBalanceStore) Delta(_ context.Context, _, _ string, _ time.Time) (store.BalanceDelta, error) {
	return f.delta, f.err
}

func (f *fakeBalanceStore) LatestBySubject(_ context.Context, _ string, _ []string) (map[string]store.BalanceSample, error) {
	return f.latest, f.err
}

type fakeKeyRevealer struct {
	keys map[string]string
	err  error
}

func (f *fakeKeyRevealer) RevealProviderKey(_ context.Context, subject, provider string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	key, ok := f.keys[subject+"|"+provider]
	if !ok {
		return "", store.ErrProviderKeyNotFound
	}
	return key, nil
}

func balanceServer(t *testing.T, d admin.Deps) *server.Server {
	t.Helper()
	srv := server.New(server.Options{
		Handler: slog.DiscardHandler, Auth: authtest.Token("admin-token", auth.AdminManage),
	})
	server.Mount(srv, server.Deps{Admin: &server.AdminDeps{Read: &d}})
	return srv
}

func getJSON(t *testing.T, srv *server.Server, path string, token string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	return rec, body
}

func TestUsersListCarriesOnlyAStoredBalance(t *testing.T) {
	dir := &fakeDirectory{
		users: []identity.User{{ID: "auth0|a", Email: "a@example.test"}, {ID: "auth0|b", Email: "b@example.test"}},
		roles: []identity.Role{},
	}
	reader := &fakeBalanceReader{reading: balance.Reading{RemainingUSD: 99}}
	bs := &fakeBalanceStore{latest: map[string]store.BalanceSample{
		"auth0|a": {Subject: "auth0|a", Provider: "openuncensored", RemainingUSD: 4.25},
	}}
	d := admin.Deps{
		Directory: dir, Usage: &fakeUsage{daily: 5, cap: 10},
		Keys:    &fakeKeyReader{metas: map[string]store.ProviderKeyMeta{"auth0|a": {Provider: "openuncensored"}}},
		Balance: reader, Balances: bs,
		Instance: admin.InstanceBalance{Provider: "openuncensored", Kind: "openuncensored", Key: "sk-instance"},
		Log:      slog.New(slog.DiscardHandler),
	}
	srv := balanceServer(t, d)
	rec, body := getJSON(t, srv, "/v1/admin/users", "admin-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if reader.calls != 0 {
		t.Fatalf("%d live reads during the list: the list must not fan out", reader.calls)
	}
	rows := body["users"].([]any)
	first := rows[0].(map[string]any)
	if first["balance_usd"] != 4.25 {
		t.Fatalf("auth0|a balance_usd = %v, want the stored reading", first["balance_usd"])
	}
	second := rows[1].(map[string]any)
	if _, ok := second["balance_usd"]; ok {
		t.Fatalf("auth0|b has a balance with no stored reading: %v", second)
	}
	if second["balance_note"] != "calls use the instance key" {
		t.Fatalf("auth0|b balance_note = %v", second["balance_note"])
	}
}

func TestUserBalanceRouteReadsLiveAndStores(t *testing.T) {
	dir := &fakeDirectory{users: []identity.User{{ID: "auth0|a", Email: "a@example.test"}}}
	reader := &fakeBalanceReader{reading: balance.Reading{RemainingUSD: 7.5}}
	bs := &fakeBalanceStore{delta: store.BalanceDelta{DropUSD: 1.25, Known: true}}
	d := admin.Deps{
		Directory: dir, Usage: &fakeUsage{daily: 5, cap: 10},
		Keys:    &fakeKeyReader{metas: map[string]store.ProviderKeyMeta{"auth0|a": {Provider: "openuncensored"}}},
		Reveal:  &fakeKeyRevealer{keys: map[string]string{"auth0|a|openuncensored": "sk-user"}},
		Balance: reader, Balances: bs,
		Instance: admin.InstanceBalance{Provider: "openuncensored", Kind: "openuncensored", Key: "sk-instance"},
		Log:      slog.New(slog.DiscardHandler),
	}
	srv := balanceServer(t, d)
	rec, body := getJSON(t, srv, "/v1/admin/users/auth0|a/balance", "admin-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if body["balance_usd"] != 7.5 || body["weekly_drop_usd"] != 1.25 {
		t.Fatalf("body = %v", body)
	}
	if reader.lastKey != "sk-user" {
		t.Fatalf("the read used key %q, want the user's own", reader.lastKey)
	}
	if len(bs.records) != 1 || bs.records[0].Source != "read" {
		t.Fatalf("records = %+v, want one read sample", bs.records)
	}
}

func TestUserBalanceRouteReportsAFailedRead(t *testing.T) {
	d := admin.Deps{
		Directory: &fakeDirectory{users: []identity.User{{ID: "auth0|a"}}},
		Usage:     &fakeUsage{},
		Keys:      &fakeKeyReader{metas: map[string]store.ProviderKeyMeta{"auth0|a": {Provider: "openuncensored"}}},
		Reveal:    &fakeKeyRevealer{keys: map[string]string{"auth0|a|openuncensored": "sk-user"}},
		Balance:   &fakeBalanceReader{err: errors.New("upstream 502")},
		Balances:  &fakeBalanceStore{},
		Instance:  admin.InstanceBalance{Provider: "openuncensored", Kind: "openuncensored", Key: "sk-instance"},
		Log:       slog.New(slog.DiscardHandler),
	}
	srv := balanceServer(t, d)
	rec, body := getJSON(t, srv, "/v1/admin/users/auth0|a/balance", "admin-token")
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502 for a failed read", rec.Code)
	}
	if _, ok := body["balance_usd"]; ok {
		t.Fatalf("a failed read returned a figure: %v", body)
	}
}

func TestInstanceBalanceRoute(t *testing.T) {
	reader := &fakeBalanceReader{reading: balance.Reading{
		RemainingUSD: 113.11, TotalUSD: 113.11, GrantedUSD: 3.11, ToppedUpUSD: 110, Available: true,
	}}
	bs := &fakeBalanceStore{delta: store.BalanceDelta{DropUSD: 0.5, Known: true}}
	d := admin.Deps{
		Usage: &fakeUsage{}, Balance: reader, Balances: bs,
		Instance: admin.InstanceBalance{Provider: "deepseek", Kind: "deepseek", Key: "sk-instance"},
		Log:      slog.New(slog.DiscardHandler),
	}
	srv := balanceServer(t, d)
	rec, body := getJSON(t, srv, "/v1/admin/balance", "admin-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if body["total_usd"] != 113.11 || body["granted_usd"] != 3.11 || body["weekly_drop_usd"] != 0.5 {
		t.Fatalf("body = %v", body)
	}
}

func TestBalanceRoutesRefuseANonAdmin(t *testing.T) {
	d := admin.Deps{
		Usage: &fakeUsage{}, Balance: &fakeBalanceReader{}, Balances: &fakeBalanceStore{},
		Log: slog.New(slog.DiscardHandler),
	}
	srv := server.New(server.Options{
		Handler: slog.DiscardHandler, Auth: authtest.Token("chat", auth.ChatUse),
	})
	server.Mount(srv, server.Deps{Admin: &server.AdminDeps{Read: &d}})
	for _, path := range []string{"/v1/admin/users/auth0|a/balance", "/v1/admin/balance"} {
		rec, _ := getJSON(t, srv, path, "chat")
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s status = %d, want 403", path, rec.Code)
		}
	}
}

func TestUserBalanceWithNoKeyUsesTheInstanceKey(t *testing.T) {
	d := admin.Deps{
		Directory: &fakeDirectory{users: []identity.User{{ID: "auth0|a"}}},
		Usage:     &fakeUsage{}, Keys: &fakeKeyReader{metas: map[string]store.ProviderKeyMeta{}},
		Balance: &fakeBalanceReader{}, Balances: &fakeBalanceStore{},
		Instance: admin.InstanceBalance{Provider: "openuncensored", Kind: "openuncensored", Key: "sk-instance"},
		Log:      slog.New(slog.DiscardHandler),
	}
	srv := balanceServer(t, d)
	rec, body := getJSON(t, srv, "/v1/admin/users/auth0|a/balance", "admin-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if body["note"] != "calls use the instance key" {
		t.Fatalf("note = %v", body["note"])
	}
}
