package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/server"
)

// wantRoutes is the binding route to permission map. "public" marks the two
// health routes. Every route must appear here, and nothing else may.
var wantRoutes = map[string]string{
	"GET /healthz":        "public",
	"GET /readyz":         "public",
	"GET /v1/auth/config": "public",
	// The browser's sign-in. Login and callback are public by necessity: no
	// session exists yet. Logout and session grant nothing on their own.
	"GET /v1/auth/login":                      "public",
	"GET /v1/auth/callback":                   "public",
	"GET /v1/auth/logout":                     "public",
	"GET /v1/auth/session":                    "public",
	"GET /v1/whoami":                          string(auth.ChatUse),
	"GET /v1/runtime":                         string(auth.ChatUse),
	"GET /v1/usage/me":                        string(auth.ChatUse),
	"GET /v1/branding/logo":                   "public",
	"GET /v1/branding/favicon":                "public",
	"GET /v1/branding/meta":                   "public",
	"GET /v1/branding/og-image":               "public",
	"GET /robots.txt":                         "public",
	"PUT /v1/admin/branding/logo":             string(auth.AdminManage),
	"DELETE /v1/admin/branding/logo":          string(auth.AdminManage),
	"POST /v1/research/{id}/clarify":          string(auth.ResearchRun),
	"GET /v1/conversations":                   string(auth.ChatUse),
	"GET /v1/conversations/{id}":              string(auth.ChatUse),
	"GET /v1/conversations/{id}/debug.json":   string(auth.AdminManage),
	"PATCH /v1/conversations/{id}":            string(auth.ChatUse),
	"DELETE /v1/conversations/{id}":           string(auth.ChatUse),
	"GET /v1/search":                          string(auth.ChatUse),
	"POST /v1/search":                         string(auth.ChatUse),
	"GET /v1/documents/{id}":                  string(auth.ChatUse),
	"GET /v1/documents/{id}/content":          string(auth.ChatUse),
	"GET /v1/documents":                       string(auth.ChatUse),
	"GET /v1/favourites":                      string(auth.ChatUse),
	"PUT /v1/favourites":                      string(auth.ChatUse),
	"DELETE /v1/favourites/{id}":              string(auth.ChatUse),
	"POST /v1/expand":                         string(auth.ChatUse),
	"GET /v1/facets":                          string(auth.ChatUse),
	"GET /v1/corpus/stats":                    string(auth.ChatUse),
	"POST /v1/research":                       string(auth.ResearchRun),
	"GET /v1/research":                        string(auth.ResearchRun),
	"GET /v1/research/methods":                string(auth.ResearchRun),
	"GET /v1/research/sources":                string(auth.ResearchRun),
	"POST /v1/research/status":                string(auth.ResearchRun),
	"GET /v1/research/suggestions":            string(auth.ResearchRun),
	"GET /v1/research/{id}":                   string(auth.ResearchRun),
	"GET /v1/research/{id}/events":            string(auth.ResearchRun),
	"GET /v1/research/{id}/report":            string(auth.ResearchRun),
	"GET /v1/research/{id}/export.md":         string(auth.ResearchRun),
	"GET /v1/research/{id}/export.html":       string(auth.ResearchRun),
	"GET /v1/research/{id}/export.epub":       string(auth.ResearchRun),
	"POST /v1/research/{id}/compile":          string(auth.ResearchRun),
	"GET /v1/research/{id}/compile.md":        string(auth.ResearchRun),
	"GET /v1/research/{id}/compile.html":      string(auth.ResearchRun),
	"GET /v1/research/{id}/compile.epub":      string(auth.ResearchRun),
	"PATCH /v1/research/{id}/plan":            string(auth.ResearchRun),
	"PATCH /v1/research/{id}/open-questions":  string(auth.ResearchRun),
	"POST /v1/research/{id}/edit":             string(auth.ResearchRun),
	"POST /v1/research/{id}/approve":          string(auth.ResearchRun),
	"POST /v1/research/{id}/cancel":           string(auth.ResearchRun),
	"POST /v1/research/{id}/stop":             string(auth.ResearchRun),
	"POST /v1/research/{id}/clear-checkpoint": string(auth.ResearchRun),
	"PUT /v1/documents":                       string(auth.IngestWrite),
	"DELETE /v1/documents":                    string(auth.IngestWrite),
	"POST /v1/providers/{provider}/reconcile": string(auth.IngestWrite),
	"GET /v1/ingest/runs/{id}":                string(auth.IngestWrite),
	"POST /mcp":                               string(auth.MCPRead),
}

// checkRoutePermissions reports every way the registered routes disagree with
// want: a route that is missing, unlisted, or carrying the wrong permission.
func checkRoutePermissions(routes []server.Route, want map[string]string) error {
	seen := make(map[string]bool, len(routes))
	var problems []string
	for _, r := range routes {
		if seen[r.Pattern] {
			problems = append(problems, "duplicate route "+r.Pattern)
			continue
		}
		seen[r.Pattern] = true
		got, ok := want[r.Pattern]
		if !ok {
			problems = append(problems, "route "+r.Pattern+" is not in the permission map")
			continue
		}
		switch {
		case got == "public":
			if !r.Public {
				problems = append(problems, "route "+r.Pattern+" must be public")
			}
		case r.Public:
			problems = append(problems, "route "+r.Pattern+" is public but requires "+got)
		case !r.Permission.Valid():
			problems = append(problems, "route "+r.Pattern+" declares no valid permission")
		case string(r.Permission) != got:
			problems = append(problems, fmt.Sprintf("route %s requires %s, want %s", r.Pattern, r.Permission, got))
		}
	}
	for pattern := range want {
		if !seen[pattern] {
			problems = append(problems, "route "+pattern+" is missing")
		}
	}
	if len(problems) == 0 {
		return nil
	}
	sort.Strings(problems)
	return errors.New(strings.Join(problems, "; "))
}

func TestCheckRoutePermissions(t *testing.T) {
	want := map[string]string{
		"GET /healthz":    "public",
		"GET /chat":       string(auth.ChatUse),
		"POST /v1/mcp":    "public",
		"POST /documents": string(auth.IngestWrite),
	}
	tests := []struct {
		name    string
		routes  []server.Route
		wantErr string
	}{
		{
			name: "exact match",
			routes: []server.Route{
				{Pattern: "GET /healthz", Public: true},
				{Pattern: "GET /chat", Permission: auth.ChatUse},
				{Pattern: "POST /v1/mcp", Public: true},
				{Pattern: "POST /documents", Permission: auth.IngestWrite},
			},
		},
		{
			name: "route with no permission",
			routes: []server.Route{
				{Pattern: "GET /healthz", Public: true},
				{Pattern: "GET /chat", Permission: auth.ChatUse},
				{Pattern: "POST /v1/mcp", Public: true},
				{Pattern: "POST /documents", Permission: auth.IngestWrite},
				{Pattern: "GET /fixture"},
			},
			wantErr: "GET /fixture is not in the permission map",
		},
		{
			name: "mismatched permission",
			routes: []server.Route{
				{Pattern: "GET /healthz", Public: true},
				{Pattern: "GET /chat", Permission: auth.MCPRead},
				{Pattern: "POST /v1/mcp", Public: true},
				{Pattern: "POST /documents", Permission: auth.IngestWrite},
			},
			wantErr: "GET /chat requires mcp:read, want chat:use",
		},
		{
			name: "public route that is not listed",
			routes: []server.Route{
				{Pattern: "GET /healthz", Public: true},
				{Pattern: "GET /chat", Permission: auth.ChatUse},
				{Pattern: "POST /v1/mcp", Public: true},
				{Pattern: "POST /documents", Permission: auth.IngestWrite},
				{Pattern: "GET /open", Public: true},
			},
			wantErr: "GET /open is not in the permission map",
		},
		{
			name: "missing route",
			routes: []server.Route{
				{Pattern: "GET /healthz", Public: true},
				{Pattern: "GET /chat", Permission: auth.ChatUse},
				{Pattern: "POST /documents", Permission: auth.IngestWrite},
			},
			wantErr: "POST /v1/mcp is missing",
		},
		{
			name: "protected route marked public",
			routes: []server.Route{
				{Pattern: "GET /healthz", Public: true},
				{Pattern: "GET /chat", Public: true},
				{Pattern: "POST /v1/mcp", Public: true},
				{Pattern: "POST /documents", Permission: auth.IngestWrite},
			},
			wantErr: "GET /chat is public but requires chat:use",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkRoutePermissions(tt.routes, want)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("err = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("err = nil, want %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %q, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

// tokenTable is a fake authenticator keyed by token text.
type tokenTable map[string][]auth.Permission

func (tt tokenTable) Authenticate(_ context.Context, token string) (auth.Identity, error) {
	perms, ok := tt[token]
	if !ok {
		return auth.Identity{}, auth.ErrInvalidToken
	}
	return auth.Identity{Subject: "subject-" + token, Permissions: perms}, nil
}

func TestRoutePermissionsRefuseTheWriteSurfaceWhenReadOnly(t *testing.T) {
	authn := tokenTable{"all": auth.All}
	cfg := config.Config{
		HTTPListen:       "127.0.0.1:8080",
		SearchKeep:       12,
		MCPName:          "tributary",
		MCPInstructions:  defaultMCPInstructions,
		MaxDocuments:     1,
		MaxRequestBytes:  1,
		MaxDocumentBytes: 1,
		AcceptWrites:     false,
		AcceptMCP:        false,
		WebAuth: config.WebAuthConfig{
			Issuer:       "https://auth.example.test/",
			ClientID:     "tributary-web",
			ClientSecret: "test-secret",
			Audience:     "https://api.example.test",
			RedirectURI:  "https://app.example.test/v1/auth/callback",
		},
	}
	srv, err := buildServer(cfg, slog.NewJSONHandler(io.Discard, nil), &store.Store{}, nil, authn)
	if err != nil {
		t.Fatalf("buildServer: %v", err)
	}
	want := make(map[string]string, len(wantRoutes))
	for pattern, permission := range wantRoutes {
		if readOnlyRefused[pattern] {
			continue
		}
		want[pattern] = permission
	}
	if err := checkRoutePermissions(srv.Routes(), want); err != nil {
		t.Fatalf("route permissions: %v", err)
	}
	for _, pattern := range []string{"PUT /v1/documents", "DELETE /v1/documents", "POST /mcp"} {
		for _, r := range srv.Routes() {
			if r.Pattern == pattern {
				t.Fatalf("%s is mounted on a read-only instance", pattern)
			}
		}
	}
}

// readOnlyRefused is every route a read-only instance must not mount.
var readOnlyRefused = map[string]bool{
	"PUT /v1/documents":                       true,
	"DELETE /v1/documents":                    true,
	"POST /v1/providers/{provider}/reconcile": true,
	"GET /v1/ingest/runs/{id}":                true,
	"POST /mcp":                               true,
}

func TestRoutePermissions(t *testing.T) {
	authn := tokenTable{"all": auth.All}
	for _, p := range auth.All {
		var without []auth.Permission
		for _, q := range auth.All {
			if q != p {
				without = append(without, q)
			}
		}
		authn["without:"+string(p)] = without
	}

	cfg := config.Config{
		HTTPListen:       "127.0.0.1:8080",
		SearchKeep:       12,
		MCPName:          "tributary",
		MCPInstructions:  defaultMCPInstructions,
		MaxDocuments:     1,
		MaxRequestBytes:  1,
		MaxDocumentBytes: 1,
		AcceptWrites:     true,
		AcceptMCP:        true,
		WebAuth: config.WebAuthConfig{
			Issuer:       "https://auth.example.test/",
			ClientID:     "tributary-web",
			ClientSecret: "test-secret",
			Audience:     "https://api.example.test",
			RedirectURI:  "https://app.example.test/v1/auth/callback",
		},
	}
	srv, err := buildServer(cfg, slog.NewJSONHandler(io.Discard, nil), &store.Store{}, nil, authn)
	if err != nil {
		t.Fatalf("buildServer: %v", err)
	}
	routes := srv.Routes()
	if err := checkRoutePermissions(routes, wantRoutes); err != nil {
		t.Fatalf("route permissions: %v", err)
	}

	for _, r := range routes {
		if r.Public {
			continue
		}
		path := probePath(r.Pattern)

		req := httptest.NewRequest(r.Method(), path, nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s without a token = %d, want 401", r.Pattern, rec.Code)
		}
		if got := rec.Header().Get("WWW-Authenticate"); got != "Bearer" {
			t.Fatalf("%s WWW-Authenticate = %q, want Bearer", r.Pattern, got)
		}

		req = httptest.NewRequest(r.Method(), path, probeBody(r.Pattern))
		req.Header.Set("Authorization", "Bearer without:"+string(r.Permission))
		rec = httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s without %s = %d, want 403", r.Pattern, r.Permission, rec.Code)
		}
		if body := strings.TrimSpace(rec.Body.String()); body != `{"error":"forbidden","message":"token lacks the required permission"}` {
			t.Fatalf("%s body = %s", r.Pattern, body)
		}
	}

	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz without a token = %d, want 200", rec.Code)
	}

	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/auth/config", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/auth/config without a token = %d, want 200", rec.Code)
	}
	var authCfg map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &authCfg); err != nil {
		t.Fatalf("auth config is not JSON: %v", err)
	}
	for _, key := range []string{"issuer", "client_id", "audience", "redirect_uri", "logout_redirect_uri"} {
		if _, ok := authCfg[key]; !ok {
			t.Fatalf("auth config lacks %q: %v", key, authCfg)
		}
	}
}

// probePath turns a route pattern into a concrete path.
func probePath(pattern string) string {
	_, path, _ := strings.Cut(pattern, " ")
	path = strings.ReplaceAll(path, "{id}", "1")
	path = strings.ReplaceAll(path, "{provider}", "p")
	return path
}

func probeBody(pattern string) *strings.Reader {
	method, _, _ := strings.Cut(pattern, " ")
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch:
		return strings.NewReader("{}")
	}
	return strings.NewReader("")
}
