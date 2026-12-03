package auth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/commoddity/tributary/internal/auth"
	"github.com/commoddity/tributary/internal/logx"
)

const canary = "canary-token-7f3a"

type fakeAuthenticator struct {
	ids   map[string]auth.Identity
	calls int
}

func (f *fakeAuthenticator) Authenticate(_ context.Context, token string) (auth.Identity, error) {
	f.calls++
	switch token {
	case "down":
		return auth.Identity{}, auth.ErrUnavailable
	case "expired":
		return auth.Identity{}, &auth.TokenError{Reason: "expired"}
	}
	id, ok := f.ids[token]
	if !ok {
		return auth.Identity{}, auth.ErrInvalidToken
	}
	return id, nil
}

func TestRequire(t *testing.T) {
	chatter := auth.Identity{Subject: "user-1", Permissions: []auth.Permission{auth.ChatUse}}
	reader := auth.Identity{Subject: "client-1@clients", Permissions: []auth.Permission{auth.MCPRead}}
	const (
		unauthorized = `{"error":"unauthorized","message":"missing or invalid token"}`
		forbidden    = `{"error":"forbidden","message":"token lacks the required permission"}`
		unavailable  = `{"error":"auth_unavailable","message":"token validation is unavailable"}`
	)
	tests := []struct {
		name        string
		header      string
		setHeader   bool
		wantStatus  int
		wantBody    string
		wantBearer  bool
		wantOutcome string
		wantReason  string
		wantCalls   int
	}{
		{name: "no header", wantStatus: 401, wantBody: unauthorized, wantBearer: true, wantOutcome: "invalid_token", wantReason: "missing"},
		{name: "basic", header: "Basic x", setHeader: true, wantStatus: 401, wantBody: unauthorized, wantBearer: true, wantOutcome: "invalid_token", wantReason: "malformed"},
		{name: "scheme only", header: "Bearer", setHeader: true, wantStatus: 401, wantBody: unauthorized, wantBearer: true, wantOutcome: "invalid_token", wantReason: "malformed"},
		{name: "scheme and space", header: "Bearer ", setHeader: true, wantStatus: 401, wantBody: unauthorized, wantBearer: true, wantOutcome: "invalid_token", wantReason: "malformed"},
		{name: "two words", header: "Bearer a b", setHeader: true, wantStatus: 401, wantBody: unauthorized, wantBearer: true, wantOutcome: "invalid_token", wantReason: "malformed"},
		{name: "too long", header: "Bearer " + strings.Repeat("a", 8193), setHeader: true, wantStatus: 401, wantBody: unauthorized, wantBearer: true, wantOutcome: "invalid_token", wantReason: "malformed"},
		{name: "unknown token", header: "Bearer " + canary, setHeader: true, wantStatus: 401, wantBody: unauthorized, wantBearer: true, wantOutcome: "invalid_token", wantReason: "invalid", wantCalls: 1},
		{name: "token error reason", header: "Bearer expired", setHeader: true, wantStatus: 401, wantBody: unauthorized, wantBearer: true, wantOutcome: "invalid_token", wantReason: "expired", wantCalls: 1},
		{name: "unavailable", header: "Bearer down", setHeader: true, wantStatus: 503, wantBody: unavailable, wantOutcome: "unavailable", wantCalls: 1},
		{name: "lacks permission", header: "Bearer reader", setHeader: true, wantStatus: 403, wantBody: forbidden, wantOutcome: "forbidden", wantCalls: 1},
		{name: "ok", header: "Bearer chatter", setHeader: true, wantStatus: 204, wantOutcome: "ok", wantCalls: 1},
		{name: "lowercase scheme", header: "bearer chatter", setHeader: true, wantStatus: 204, wantOutcome: "ok", wantCalls: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeAuthenticator{ids: map[string]auth.Identity{"chatter": chatter, "reader": reader}}
			var logs bytes.Buffer
			log := logx.WithComponent(logx.NewHandler(&logs, slog.LevelInfo), "auth")
			var (
				called bool
				got    auth.Identity
				gotOK  bool
			)
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				got, gotOK = auth.IdentityFromContext(r.Context())
				w.WriteHeader(http.StatusNoContent)
			})
			req := httptest.NewRequest(http.MethodGet, "/x", nil)
			if tt.setHeader {
				req.Header.Set("Authorization", tt.header)
			}
			rec := httptest.NewRecorder()
			auth.Require(fake, auth.ChatUse, "GET /x", log, next).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if fake.calls != tt.wantCalls {
				t.Fatalf("authenticator calls = %d, want %d", fake.calls, tt.wantCalls)
			}
			if tt.wantStatus == http.StatusNoContent {
				if !called || !gotOK {
					t.Fatalf("next called = %v, identity ok = %v", called, gotOK)
				}
				if got.Subject != chatter.Subject || !slices.Equal(got.Permissions, chatter.Permissions) {
					t.Fatalf("identity = %+v, want %+v", got, chatter)
				}
			} else {
				if called {
					t.Fatal("next was called for a rejected request")
				}
				if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
					t.Fatalf("Content-Type = %q", ct)
				}
				if body := strings.TrimSpace(rec.Body.String()); body != tt.wantBody {
					t.Fatalf("body = %s, want %s", body, tt.wantBody)
				}
			}
			bearer := rec.Header().Get("WWW-Authenticate")
			if tt.wantBearer && bearer != "Bearer" {
				t.Fatalf("WWW-Authenticate = %q, want Bearer", bearer)
			}
			if !tt.wantBearer && bearer != "" {
				t.Fatalf("WWW-Authenticate = %q, want none", bearer)
			}

			assertAuthLog(t, logs.String(), tt.wantOutcome, tt.wantReason)
		})
	}
}

func assertAuthLog(t *testing.T, raw, outcome, reason string) {
	t.Helper()
	if strings.Contains(raw, canary) || strings.Contains(raw, "Bearer") {
		t.Fatalf("log leaks the token: %s", raw)
	}
	lines := strings.Split(strings.TrimSpace(raw), "\n")
	if len(lines) != 1 {
		t.Fatalf("log lines = %d, want 1: %s", len(lines), raw)
	}
	var line map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &line); err != nil {
		t.Fatalf("log line is not JSON: %v", err)
	}
	if line["component"] != "auth" || line["msg"] != "auth" || line["route"] != "GET /x" {
		t.Fatalf("log line = %v", line)
	}
	if line["outcome"] != outcome {
		t.Fatalf("outcome = %v, want %s", line["outcome"], outcome)
	}
	switch outcome {
	case "ok", "forbidden":
		if line["subject"] == nil || line["permission"] != "chat:use" {
			t.Fatalf("log line lacks subject or permission: %v", line)
		}
	case "invalid_token":
		if line["reason"] != reason {
			t.Fatalf("reason = %v, want %s", line["reason"], reason)
		}
	case "unavailable":
		if line["level"] != "WARN" || line["operation"] != "authenticate" || line["error_class"] != "unavailable" {
			t.Fatalf("unavailable log line = %v", line)
		}
	}
}

func TestTokenError(t *testing.T) {
	err := error(&auth.TokenError{Reason: "expired"})
	if !errors.Is(err, auth.ErrInvalidToken) {
		t.Fatal("TokenError is not ErrInvalidToken")
	}
	if errors.Is(err, auth.ErrUnavailable) {
		t.Fatal("TokenError is ErrUnavailable")
	}
	if err.Error() != "invalid token: expired" {
		t.Fatalf("Error() = %q", err.Error())
	}
}

func TestPermission(t *testing.T) {
	for _, p := range []auth.Permission{auth.AdminManage, auth.ChatUse, auth.IngestWrite, auth.MCPRead, auth.ResearchRun} {
		if !p.Valid() {
			t.Fatalf("%q is not valid", p)
		}
	}
	for _, p := range []auth.Permission{"", "chat:write"} {
		if p.Valid() {
			t.Fatalf("%q is valid", p)
		}
	}
	if len(auth.All) != 5 || !slices.IsSorted(auth.All) {
		t.Fatalf("All = %v, want five sorted permissions", auth.All)
	}
	id := auth.Identity{Permissions: []auth.Permission{auth.ChatUse}}
	if !id.Has(auth.ChatUse) || id.Has(auth.MCPRead) {
		t.Fatalf("Has wrong for %v", id.Permissions)
	}

	defer func() {
		if recover() == nil {
			t.Fatal("Require accepted an invalid permission")
		}
	}()
	auth.Require(&fakeAuthenticator{}, "chat:write", "GET /x", slog.New(slog.DiscardHandler), http.NotFoundHandler())
}
