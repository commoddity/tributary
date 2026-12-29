package balance_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/balance"
)

func serve(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("Authorization = %q, want the key as a bearer token", got)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestReadOpenUncensoredCredits(t *testing.T) {
	srv := serve(t, http.StatusOK, `{"data":{"remaining_usd":12.5,"balance_usd":13.0,"pending_usage_usd":0.5}}`)
	got, err := balance.Read(context.Background(), balance.Request{
		ProviderKind: "openuncensored", BaseURL: srv.URL, Key: "test-key",
	})
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if got.RemainingUSD != 12.5 {
		t.Fatalf("RemainingUSD = %v, want 12.5", got.RemainingUSD)
	}
	if got.TotalUSD != 0 {
		t.Fatalf("TotalUSD = %v: a router reports a remaining figure, not a total", got.TotalUSD)
	}
	if !got.Available {
		t.Fatal("a positive remaining balance is available")
	}
}

func TestReadDeepSeekBalance(t *testing.T) {
	srv := serve(t, http.StatusOK, `{"is_available":true,"balance_infos":[{"currency":"USD","total_balance":"113.11","granted_balance":"3.11","topped_up_balance":"110.00"}]}`)
	got, err := balance.Read(context.Background(), balance.Request{
		ProviderKind: "deepseek", BaseURL: srv.URL, Key: "test-key",
	})
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if got.TotalUSD != 113.11 || got.GrantedUSD != 3.11 || got.ToppedUpUSD != 110.0 {
		t.Fatalf("reading = %+v", got)
	}
	if !got.Available {
		t.Fatal("is_available true means available")
	}
}

func TestReadRefusesAFailedResponse(t *testing.T) {
	for _, tt := range []struct {
		name   string
		status int
		body   string
	}{
		{name: "a server error", status: http.StatusInternalServerError, body: `{}`},
		{name: "a bad key", status: http.StatusUnauthorized, body: `{}`},
		{name: "a malformed body", status: http.StatusOK, body: `{`},
		{name: "an empty body", status: http.StatusOK, body: `{}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			srv := serve(t, tt.status, tt.body)
			got, err := balance.Read(context.Background(), balance.Request{
				ProviderKind: "openuncensored", BaseURL: srv.URL, Key: "test-key",
			})
			if err == nil {
				t.Fatalf("err = nil, reading = %+v: a failed read must be an error, never a zero", got)
			}
		})
	}
}

func TestReadReportsAnUnsupportedProvider(t *testing.T) {
	_, err := balance.Read(context.Background(), balance.Request{
		ProviderKind: "kimi", Key: "test-key",
	})
	if !errors.Is(err, balance.ErrNotSupported) {
		t.Fatalf("err = %v, want ErrNotSupported", err)
	}
}

func TestReadRefusesAMissingKey(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
	}))
	defer srv.Close()
	_, err := balance.Read(context.Background(), balance.Request{
		ProviderKind: "openuncensored", BaseURL: srv.URL, Key: "  ",
	})
	if err == nil {
		t.Fatal("err = nil, want a missing-key error")
	}
	if calls != 0 {
		t.Fatalf("%d requests reached the provider with no key", calls)
	}
}

func TestReadingCarriesTheReadTime(t *testing.T) {
	srv := serve(t, http.StatusOK, `{"data":{"remaining_usd":1}}`)
	before := time.Now().UTC().Add(-time.Second)
	got, err := balance.Read(context.Background(), balance.Request{
		ProviderKind: "openuncensored", BaseURL: srv.URL, Key: "test-key",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.At.Before(before) {
		t.Fatalf("At = %v, want a reading taken now", got.At)
	}
}
