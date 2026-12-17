package identity

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestClientCredentialsMintsAndRefreshes(t *testing.T) {
	var calls atomic.Int64
	now := time.Unix(1_800_000_000, 0)
	var client *ClientCredentials
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth/token" {
			t.Errorf("path = %q", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = r.ParseForm()
		if r.Form.Get("grant_type") != "client_credentials" || r.Form.Get("client_id") != "c" ||
			r.Form.Get("client_secret") != "s" || r.Form.Get("audience") != "aud" ||
			r.Form.Get("scope") != "ingest:write" {
			t.Errorf("form = %v", r.Form)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		n := calls.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok-" + string(rune('0'+n)), "expires_in": 3600})
	}))
	t.Cleanup(srv.Close)
	var err error
	client, err = NewClientCredentials(ClientCredentialsSettings{
		Issuer: srv.URL, Audience: "aud", ClientID: "c", ClientSecret: "s", Scope: "ingest:write",
		Client: srv.Client(), Now: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := client.Token(t.Context())
	if err != nil || got != "tok-1" {
		t.Fatalf("first = %q, %v", got, err)
	}
	got, err = client.Token(t.Context())
	if err != nil || got != "tok-1" || calls.Load() != 1 {
		t.Fatalf("cached = %q calls=%d err=%v", got, calls.Load(), err)
	}
	now = now.Add(3599 * time.Second)
	got, err = client.Token(t.Context())
	if err != nil || got != "tok-2" || calls.Load() != 2 {
		t.Fatalf("refreshed = %q calls=%d err=%v", got, calls.Load(), err)
	}
}

func TestClientCredentialsRejectsConfig(t *testing.T) {
	tests := []struct {
		name string
		set  ClientCredentialsSettings
	}{
		{"no issuer", ClientCredentialsSettings{Audience: "a", ClientID: "c", ClientSecret: "s"}},
		{"no audience", ClientCredentialsSettings{Issuer: "https://i/", ClientID: "c", ClientSecret: "s"}},
		{"no client id", ClientCredentialsSettings{Issuer: "https://i/", Audience: "a", ClientSecret: "s"}},
		{"no secret", ClientCredentialsSettings{Issuer: "https://i/", Audience: "a", ClientID: "c"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewClientCredentials(tt.set); err == nil {
				t.Fatal("want an error")
			}
		})
	}
}
