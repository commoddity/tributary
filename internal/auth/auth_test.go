package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDevToken(t *testing.T) {
	const token = "dev-token-value"
	tests := []struct {
		name       string
		configured string
		header     string
		setHeader  bool
		wantOK     bool
	}{
		{name: "no header", configured: token},
		{name: "empty header", configured: token, setHeader: true},
		{name: "scheme only", configured: token, header: "Bearer", setHeader: true},
		{name: "scheme and space", configured: token, header: "Bearer ", setHeader: true},
		{name: "basic", configured: token, header: "Basic " + token, setHeader: true},
		{name: "extra word", configured: token, header: "Bearer " + token + " extra", setHeader: true},
		{name: "wrong token", configured: token, header: "Bearer wrong", setHeader: true},
		{name: "unset token", configured: "", header: "Bearer " + token, setHeader: true},
		{name: "unset token empty bearer", configured: "", header: "Bearer ", setHeader: true},
		{name: "match", configured: token, header: "Bearer " + token, setHeader: true, wantOK: true},
		{name: "lowercase scheme", configured: token, header: "bearer " + token, setHeader: true, wantOK: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				called bool
				got    Identity
				gotOK  bool
			)
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				got, gotOK = IdentityFromContext(r.Context())
				w.WriteHeader(http.StatusNoContent)
			})
			req := httptest.NewRequest(http.MethodGet, "/v1/whoami", nil)
			if tt.setHeader {
				req.Header.Set("Authorization", tt.header)
			}
			rec := httptest.NewRecorder()
			NewDevToken(tt.configured).Wrap(next).ServeHTTP(rec, req)

			if tt.wantOK {
				if !called || !gotOK {
					t.Fatalf("next called = %v, identity ok = %v; want both true", called, gotOK)
				}
				if want := (Identity{Subject: "dev", Name: "Development"}); got != want {
					t.Fatalf("identity = %+v, want %+v", got, want)
				}
				return
			}
			if called {
				t.Fatal("next was called for a rejected request")
			}
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Fatalf("Content-Type = %q", ct)
			}
			if wa := rec.Header().Get("WWW-Authenticate"); wa != "Bearer" {
				t.Fatalf("WWW-Authenticate = %q", wa)
			}
			if strings.Contains(rec.Body.String(), token) {
				t.Fatalf("body leaks the token: %q", rec.Body.String())
			}
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("body is not JSON: %v", err)
			}
			if body["error"] != "unauthorized" || body["message"] != "missing or invalid token" {
				t.Fatalf("body = %v", body)
			}
		})
	}
}
