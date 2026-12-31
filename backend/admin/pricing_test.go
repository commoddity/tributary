package admin_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/admin"
	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/identity"
	"github.com/commoddity/tributary/backend/server"
)

type fakePricing struct {
	users   []store.UserPricing
	jobs    map[string][]store.JobPricing
	calls   int
	jobCall string
	err     error
}

func (f *fakePricing) MonthPricing(_ context.Context, _ time.Time) ([]store.UserPricing, error) {
	f.calls++
	return f.users, f.err
}

func (f *fakePricing) MonthJobsForSubject(_ context.Context, subject string, _ time.Time) ([]store.JobPricing, error) {
	f.jobCall = subject
	return f.jobs[subject], f.err
}

func newPricingServer(t *testing.T, dir admin.UserDirectory, pricing admin.PricingReader) *server.Server {
	t.Helper()
	srv := server.New(server.Options{
		Handler: slog.DiscardHandler, Auth: authtest.Token("admin-token", auth.AdminManage),
	})
	read := admin.Deps{Directory: dir, Usage: &fakeUsage{}, Pricing: pricing}
	server.Mount(srv, server.Deps{Admin: &server.AdminDeps{Read: &read}})
	return srv
}

func pricingFixture() (*fakeDirectory, *fakePricing) {
	dir := &fakeDirectory{
		users: []identity.User{
			{ID: "auth0|a", Email: "a@example.test"},
			{ID: "auth0|b", Email: "b@example.test"},
		},
	}
	pricing := &fakePricing{
		users: []store.UserPricing{
			{
				Subject: "auth0|a", SpendUSD: 1.5, InputTokens: 4000, CachedInputTokens: 1000,
				OutputTokens: 800, ReasoningTokens: 200,
				ByKind:       map[string]float64{"research": 1.4, "utility": 0.1},
				ByMethod:     map[string]float64{"literature-review": 1.4},
				ByProvider:   map[string]float64{"deepseek/flash": 1.1, "openuncensored/glm-5.3-flash-uncensored": 0.4},
				RouteReasons: map[string]int{"refusal": 2, "trigger": 1},
			},
			{Subject: "auth0|b", SpendUSD: 0.25, InputTokens: 10, OutputTokens: 5,
				ByKind: map[string]float64{"quick": 0.25}, ByMethod: map[string]float64{},
				ByProvider: map[string]float64{"deepseek/flash": 0.25}, RouteReasons: map[string]int{}},
			{Subject: "auth0|gone", SpendUSD: 0.5, ByKind: map[string]float64{"utility": 0.5},
				ByMethod: map[string]float64{}, ByProvider: map[string]float64{"deepseek/flash": 0.5},
				RouteReasons: map[string]int{}},
		},
		jobs: map[string][]store.JobPricing{
			"auth0|a": {{
				ID: "11111111-1111-1111-1111-111111111111", Method: "literature-review",
				SpendUSD: 1.4, State: "done", FallbackPinned: true, FallbackReason: "refusal",
				CreatedAt: time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC),
			}},
		},
	}
	return dir, pricing
}

type pricingBody struct {
	Users []struct {
		Subject           string             `json:"subject"`
		Email             string             `json:"email"`
		SpendUSD          float64            `json:"spend_usd"`
		OutstandingUSD    float64            `json:"outstanding_usd"`
		InputTokens       int                `json:"input_tokens"`
		CachedInputTokens int                `json:"cached_input_tokens"`
		OutputTokens      int                `json:"output_tokens"`
		ReasoningTokens   int                `json:"reasoning_tokens"`
		ByKind            map[string]float64 `json:"by_kind"`
		ByMethod          map[string]float64 `json:"by_method"`
		ByProvider        map[string]float64 `json:"by_provider"`
		RouteReasons      map[string]int     `json:"route_reasons"`
	} `json:"users"`
}

func TestAdminPricingLabelsEachUserByEmail(t *testing.T) {
	dir, pricing := pricingFixture()
	srv := newPricingServer(t, dir, pricing)

	rec := get(t, srv, "/v1/admin/pricing", "admin-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	var body pricingBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v: %q", err, rec.Body.String())
	}
	if len(body.Users) != 3 {
		t.Fatalf("users = %d, want the ledger's three subjects including one the directory lost", len(body.Users))
	}
	bySubject := map[string]int{}
	for i, u := range body.Users {
		bySubject[u.Subject] = i
	}
	a := body.Users[bySubject["auth0|a"]]
	if a.Email != "a@example.test" {
		t.Fatalf("email = %q, want the address rather than the id", a.Email)
	}
	if a.SpendUSD != 1.5 || a.ByKind["research"] != 1.4 || a.ByMethod["literature-review"] != 1.4 {
		t.Fatalf("user a = %+v, want the kind and method split", a)
	}
	if a.RouteReasons["refusal"] != 2 || a.RouteReasons["trigger"] != 1 {
		t.Fatalf("route reasons = %+v, want both counts", a.RouteReasons)
	}
	if a.InputTokens != 4000 || a.CachedInputTokens != 1000 || a.OutputTokens != 800 || a.ReasoningTokens != 200 {
		t.Fatalf("token split = %+v", a)
	}
	gone := body.Users[bySubject["auth0|gone"]]
	if gone.Email != "" || gone.SpendUSD != 0.5 {
		t.Fatalf("unknown subject = %+v, want it listed with an empty email rather than dropped", gone)
	}
	if _, ok := body.Users[bySubject["auth0|b"]].RouteReasons["refusal"]; ok {
		t.Fatal("a user with no rerouted call has a route reason")
	}
}

func TestAdminPricingRefusesANonAdmin(t *testing.T) {
	dir, pricing := pricingFixture()
	srv := server.New(server.Options{
		Handler: slog.DiscardHandler, Auth: authtest.Token("chat-only", auth.ChatUse),
	})
	read := admin.Deps{Directory: dir, Usage: &fakeUsage{}, Pricing: pricing}
	server.Mount(srv, server.Deps{Admin: &server.AdminDeps{Read: &read}})

	if rec := get(t, srv, "/v1/admin/pricing", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("no token = %d, want 401", rec.Code)
	}
	if rec := get(t, srv, "/v1/admin/pricing", "chat-only"); rec.Code != http.StatusForbidden {
		t.Fatalf("wrong permission = %d, want 403", rec.Code)
	}
	if pricing.calls != 0 {
		t.Fatal("the ledger was read for a denied request")
	}
}

func TestAdminUserPricingListsThatUsersJobs(t *testing.T) {
	dir, pricing := pricingFixture()
	srv := newPricingServer(t, dir, pricing)

	rec := get(t, srv, "/v1/admin/users/auth0|a/pricing", "admin-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Email string `json:"email"`
		Jobs  []struct {
			ID             string  `json:"id"`
			Method         string  `json:"method"`
			SpendUSD       float64 `json:"spend_usd"`
			FallbackPinned bool    `json:"fallback_pinned"`
		} `json:"jobs"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v", err)
	}
	if body.Email != "a@example.test" {
		t.Fatalf("email = %q", body.Email)
	}
	if len(body.Jobs) != 1 || body.Jobs[0].Method != "literature-review" || !body.Jobs[0].FallbackPinned {
		t.Fatalf("jobs = %+v, want the job with its method and pin", body.Jobs)
	}
	if pricing.jobCall != "auth0|a" {
		t.Fatalf("job read subject = %q, want the path's user", pricing.jobCall)
	}
	if bytes := rec.Body.Bytes(); containsKey(bytes, "question") {
		t.Fatalf("the body carries question text: %s", rec.Body.String())
	}
}

func containsKey(body []byte, key string) bool {
	var parsed map[string]any
	if err := json.Unmarshal(body, &parsed); err != nil {
		return false
	}
	if _, ok := parsed[key]; ok {
		return true
	}
	jobs, _ := parsed["jobs"].([]any)
	for _, job := range jobs {
		if m, ok := job.(map[string]any); ok {
			if _, found := m[key]; found {
				return true
			}
		}
	}
	return false
}
