package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/server"
	"github.com/commoddity/tributary/backend/usage"
)

type usageFakeStore struct {
	settings         store.UsageSettings
	settingsErr      error
	dailyQuick       int
	dailyErr         error
	jobsSince        int
	jobsSinceErr     error
	jobsAll          int
	jobsAllErr       error
	lastSubject      string
	lastSince        time.Time
	lastAllSubject   string
	lastSinceSubject string
}

func (f *usageFakeStore) Settings(context.Context) (store.UsageSettings, error) {
	return f.settings, f.settingsErr
}

func (f *usageFakeStore) DailyQuickRequests(_ context.Context, subject string, dayStart time.Time) (int, error) {
	f.lastSubject = subject
	f.lastSince = dayStart
	return f.dailyQuick, f.dailyErr
}

func (f *usageFakeStore) CountOwnedResearchJobsSince(_ context.Context, subject string, since time.Time) (int, error) {
	f.lastSinceSubject = subject
	f.lastSince = since
	return f.jobsSince, f.jobsSinceErr
}

func (f *usageFakeStore) CountOwnedResearchJobs(_ context.Context, subject string) (int, error) {
	f.lastAllSubject = subject
	return f.jobsAll, f.jobsAllErr
}

type usageFakeOverrides struct {
	limits usage.Limits
	err    error
}

func (o usageFakeOverrides) For(context.Context, string) (usage.Limits, error) {
	return o.limits, o.err
}

func serveUsage(t *testing.T, d api.UsageDeps) *server.Server {
	t.Helper()
	srv := server.New(server.Options{
		Auth:    authtest.DevToken("dev-token"),
		Handler: slog.NewJSONHandler(io.Discard, nil),
	})
	server.Mount(srv, server.Deps{Usage: &d})
	return srv
}

func getUsageMe(t *testing.T, srv *server.Server, withToken bool) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/v1/usage/me", nil)
	if withToken {
		req.Header.Set("Authorization", "Bearer dev-token")
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func TestUsageMe_returnsDailyLimitsAndCounts(t *testing.T) {
	fixed := time.Date(2026, 12, 21, 15, 30, 0, 0, time.UTC)
	st := &usageFakeStore{
		settings:   store.UsageSettings{DailyQuick: 5, DailyResearch: 2},
		dailyQuick: 2,
		jobsSince:  1,
		jobsAll:    4,
	}
	srv := serveUsage(t, api.UsageDeps{
		Store:     st,
		Overrides: usageFakeOverrides{limits: usage.Limits{DailyQuick: 5, DailyResearch: 3}},
		Now:       func() time.Time { return fixed },
	})

	rec := getUsageMe(t, srv, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["daily_quick_limit"] != float64(5) || body["daily_research_limit"] != float64(3) {
		t.Fatalf("limits = %v, want overrides 5/3", body)
	}
	if body["daily_quick_used"] != float64(2) || body["daily_research_used"] != float64(1) {
		t.Fatalf("used = %v, want 2/1", body)
	}
	if body["research_plans_today"] != float64(1) || body["research_plans_all_time"] != float64(4) {
		t.Fatalf("plans = %v, want 1/4", body)
	}
	for _, forbidden := range []string{"spend_usd", "monthly_cap_usd", "outstanding_usd"} {
		if _, ok := body[forbidden]; ok {
			t.Fatalf("ordinary user payload exposed %q: %v", forbidden, body)
		}
	}
	if st.lastSubject != "dev" {
		t.Fatalf("daily count subject = %q, want dev", st.lastSubject)
	}
	wantDay := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	if !st.lastSince.Equal(wantDay) {
		t.Fatalf("since = %v, want %v", st.lastSince, wantDay)
	}
	if st.lastSinceSubject != "dev" || st.lastAllSubject != "dev" {
		t.Fatalf("research subjects = %q / %q, want dev", st.lastSinceSubject, st.lastAllSubject)
	}
}

func TestUsageMe_fallsBackToInstanceSettingsWhenOverridesFail(t *testing.T) {
	st := &usageFakeStore{
		settings: store.UsageSettings{DailyQuick: 7, DailyResearch: 2},
	}
	srv := serveUsage(t, api.UsageDeps{
		Store:     st,
		Overrides: usageFakeOverrides{err: errors.New("management api down")},
		Now:       func() time.Time { return time.Date(2026, 12, 21, 1, 0, 0, 0, time.UTC) },
	})

	rec := getUsageMe(t, srv, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body.String())
	}
	var body struct {
		DailyQuickLimit    int `json:"daily_quick_limit"`
		DailyResearchLimit int `json:"daily_research_limit"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.DailyQuickLimit != 7 || body.DailyResearchLimit != 2 {
		t.Fatalf("limits = %+v, want settings fallback 7/2", body)
	}
}

func TestUsageMe_requiresAuthentication(t *testing.T) {
	srv := serveUsage(t, api.UsageDeps{
		Store:     &usageFakeStore{},
		Overrides: usageFakeOverrides{limits: usage.Limits{DailyQuick: 5, DailyResearch: 2}},
	})
	rec := getUsageMe(t, srv, false)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401; body %s", rec.Code, rec.Body.String())
	}
}

func TestUsageMe_storeFailureIsServiceUnavailable(t *testing.T) {
	st := &usageFakeStore{
		settings: store.UsageSettings{DailyQuick: 5, DailyResearch: 2},
		dailyErr: errors.New("db down"),
	}
	srv := serveUsage(t, api.UsageDeps{
		Store:     st,
		Overrides: usageFakeOverrides{limits: usage.Limits{DailyQuick: 5, DailyResearch: 2}},
	})
	rec := getUsageMe(t, srv, true)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503; body %s", rec.Code, rec.Body.String())
	}
}

func TestUsageHandlerUsesChatUsePermission(t *testing.T) {
	srv := serveUsage(t, api.UsageDeps{
		Store:     &usageFakeStore{},
		Overrides: usageFakeOverrides{},
	})
	for _, route := range srv.Routes() {
		if route.Pattern == "GET /v1/usage/me" {
			if route.Permission != auth.ChatUse {
				t.Fatalf("permission = %q, want %q", route.Permission, auth.ChatUse)
			}
			return
		}
	}
	t.Fatal("GET /v1/usage/me is not registered")
}
