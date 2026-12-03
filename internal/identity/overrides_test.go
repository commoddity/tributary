package identity

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// overrideServer serves users with app_metadata for the override cache tests.
func overrideServer(t *testing.T, meta map[string]any, calls *int64) *Management {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/oauth/token", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"access_token":"t","expires_in":3600}`))
	})
	mux.HandleFunc("/api/v2/users/", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(calls, 1)
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"user_id":"auth0|u","app_metadata":` + mustJSON(t, map[string]any{"tributary": meta}) + `}`))
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	ts := httptest.NewTLSServer(mux)
	t.Cleanup(ts.Close)
	mg, err := NewManagement(ManagementSettings{
		Issuer: ts.URL, ClientID: "c", ClientSecret: "s",
		Client: ts.Client(), Log: slog.New(slog.DiscardHandler),
	})
	if err != nil {
		t.Fatal(err)
	}
	return mg
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestOverridesReadsMetadata(t *testing.T) {
	var calls int64
	mg := overrideServer(t, map[string]any{"daily_quick": 7, "daily_research": 2}, &calls)
	o := NewOverrides(OverridesSettings{
		Provider: mg, Defaults: Limits{DailyQuick: 20, DailyResearch: 1},
		TTL: time.Minute, Now: time.Now, Log: slog.New(slog.DiscardHandler),
	})

	got, err := o.For(t.Context(), "auth0|u")
	if err != nil {
		t.Fatal(err)
	}
	if got.DailyQuick != 7 || got.DailyResearch != 2 {
		t.Fatalf("limits = %+v, want 7/2", got)
	}
}

func TestOverridesFallsBackToDefaults(t *testing.T) {
	var calls int64
	mg := overrideServer(t, map[string]any{}, &calls)
	o := NewOverrides(OverridesSettings{
		Provider: mg, Defaults: Limits{DailyQuick: 20, DailyResearch: 1},
		TTL: time.Minute, Now: time.Now, Log: slog.New(slog.DiscardHandler),
	})
	got, err := o.For(t.Context(), "auth0|u")
	if err != nil {
		t.Fatal(err)
	}
	if got.DailyQuick != 20 || got.DailyResearch != 1 {
		t.Fatalf("limits = %+v, want the defaults", got)
	}
}

func TestOverridesCache(t *testing.T) {
	var calls int64
	mg := overrideServer(t, map[string]any{"daily_quick": 7}, &calls)
	now := time.Now()
	var mu sync.Mutex
	o := NewOverrides(OverridesSettings{
		Provider: mg, Defaults: Limits{DailyQuick: 20},
		TTL: time.Minute,
		Now: func() time.Time { mu.Lock(); defer mu.Unlock(); return now },
		Log: slog.New(slog.DiscardHandler),
	})

	for range 3 {
		if _, err := o.For(t.Context(), "auth0|u"); err != nil {
			t.Fatal(err)
		}
	}
	if got := atomic.LoadInt64(&calls); got != 1 {
		t.Fatalf("provider calls = %d, want 1 (cached)", got)
	}

	mu.Lock()
	now = now.Add(2 * time.Minute)
	mu.Unlock()
	if _, err := o.For(t.Context(), "auth0|u"); err != nil {
		t.Fatal(err)
	}
	if got := atomic.LoadInt64(&calls); got != 2 {
		t.Fatalf("provider calls = %d, want 2 after the ttl", got)
	}
}

func TestOverridesInvalidate(t *testing.T) {
	var calls int64
	mg := overrideServer(t, map[string]any{"daily_quick": 7}, &calls)
	o := NewOverrides(OverridesSettings{
		Provider: mg, Defaults: Limits{DailyQuick: 20},
		TTL: time.Hour, Now: time.Now, Log: slog.New(slog.DiscardHandler),
	})
	if _, err := o.For(t.Context(), "auth0|u"); err != nil {
		t.Fatal(err)
	}
	o.Invalidate("auth0|u")
	if _, err := o.For(t.Context(), "auth0|u"); err != nil {
		t.Fatal(err)
	}
	if got := atomic.LoadInt64(&calls); got != 2 {
		t.Fatalf("provider calls = %d, want 2 after Invalidate", got)
	}
}

// failingProvider stands in for a Management API outage.
type failingProvider struct{}

func (failingProvider) User(ctx context.Context, id string) (User, error) {
	return User{}, errors.New("management down")
}

func TestOverridesProviderErrorUsesDefaults(t *testing.T) {
	o := NewOverrides(OverridesSettings{
		Provider: failingProvider{}, Defaults: Limits{DailyQuick: 20, DailyResearch: 1},
		TTL: time.Minute, Now: time.Now, Log: slog.New(slog.DiscardHandler),
	})
	got, err := o.For(t.Context(), "auth0|u")
	if err != nil {
		t.Fatalf("a provider outage must not fail the limiter, got %v", err)
	}
	if got.DailyQuick != 20 || got.DailyResearch != 1 {
		t.Fatalf("limits = %+v, want the defaults", got)
	}
}
