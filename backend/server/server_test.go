package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/router"
	"github.com/commoddity/tributary/backend/server"
)

const token = "canary-token"

var requestID = regexp.MustCompile(`^[0-9a-f]{32}$`)

func newTestServer(t *testing.T, buf *bytes.Buffer) *server.Server {
	t.Helper()
	s := server.New(server.Options{
		Listen:          "127.0.0.1:0",
		ShutdownTimeout: 2 * time.Second,
		Handler:         logx.NewHandler(buf, slog.LevelDebug),
		Auth:            authtest.DevToken(token),
		Ready:           []server.ReadyCheck{server.NotConfigured("db")},
	})
	router.MountShell(s)
	return s
}

func TestRouteTable(t *testing.T) {
	var logs bytes.Buffer
	s := newTestServer(t, &logs)
	routes := s.Routes()

	want := map[string]server.Route{
		"GET /healthz":   {Pattern: "GET /healthz", Public: true},
		"GET /readyz":    {Pattern: "GET /readyz", Public: true},
		"GET /v1/whoami": {Pattern: "GET /v1/whoami", Permission: auth.ChatUse},
	}
	got := make(map[string]server.Route, len(routes))
	for _, r := range routes {
		got[r.Pattern] = r
	}
	if len(got) != len(want) {
		t.Fatalf("routes = %v, want %d entries", got, len(want))
	}
	for pattern, w := range want {
		g, ok := got[pattern]
		if !ok {
			t.Fatalf("route %s is not registered; routes %v", pattern, got)
		}
		if g.Public != w.Public || g.Permission != w.Permission {
			t.Fatalf("route %s = %+v, want %+v", pattern, g, w)
		}
	}

	// Routes returns a copy: mutating it must not change the server.
	routes[0].Pattern = "GET /tampered"
	if s.Routes()[0].Pattern == "GET /tampered" {
		t.Fatal("Routes returned the server's own slice")
	}

	if patterns := s.Patterns(); !contains(patterns, "GET /healthz") || !contains(patterns, "GET /v1/whoami") {
		t.Fatalf("Patterns = %v", patterns)
	}
}

func TestHandleInvalidPermission(t *testing.T) {
	tests := []struct {
		name string
		perm auth.Permission
	}{
		{name: "empty", perm: ""},
		{name: "unknown", perm: "chat:write"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			s := newTestServer(t, &logs)
			defer func() {
				if recover() == nil {
					t.Fatalf("Handle accepted the permission %q", tt.perm)
				}
			}()
			s.Handle("GET /fixture", tt.perm, http.NotFoundHandler())
		})
	}
}

func TestMountShellWithoutAuthenticator(t *testing.T) {
	// Whoami is protected, so mounting the shell with no authenticator panics
	// rather than serving that route openly.
	defer func() {
		if recover() == nil {
			t.Fatal("MountShell accepted a nil authenticator")
		}
	}()
	router.MountShell(server.New(server.Options{Handler: slog.DiscardHandler}))
}

func TestWhoamiForbidden(t *testing.T) {
	var logs bytes.Buffer
	s := server.New(server.Options{
		Handler: logx.NewHandler(&logs, slog.LevelInfo),
		Auth:    authtest.Token(token),
	})
	router.MountShell(s)
	req := httptest.NewRequest(http.MethodGet, "/v1/whoami", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body %q", rec.Code, rec.Body.String())
	}
	if body := strings.TrimSpace(rec.Body.String()); body != `{"error":"forbidden","message":"token lacks the required permission"}` {
		t.Fatalf("body = %s", body)
	}
}

func contains(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

func TestRoutes(t *testing.T) {
	tests := []struct {
		name      string
		method    string
		path      string
		header    string
		status    int
		route     string
		want      map[string]any
		wantAllow bool
	}{
		{name: "healthz", method: http.MethodGet, path: "/healthz", status: 200, route: "GET /healthz", want: map[string]any{"status": "ok"}},
		{name: "healthz head", method: http.MethodHead, path: "/healthz", status: 200, route: "GET /healthz"},
		{
			name: "readyz", method: http.MethodGet, path: "/readyz", status: 503, route: "GET /readyz",
			want: map[string]any{"checks": []any{map[string]any{"name": "db", "status": "not_configured"}}},
		},
		{name: "whoami no token", method: http.MethodGet, path: "/v1/whoami", status: 401, route: "GET /v1/whoami", want: map[string]any{"error": "unauthorized", "message": "missing or invalid token"}},
		{name: "whoami wrong token", method: http.MethodGet, path: "/v1/whoami", header: "Bearer wrong", status: 401, route: "GET /v1/whoami", want: map[string]any{"error": "unauthorized", "message": "missing or invalid token"}},
		{name: "whoami", method: http.MethodGet, path: "/v1/whoami", header: "Bearer " + token, status: 200, route: "GET /v1/whoami", want: map[string]any{"subject": "dev", "name": "Development"}},
		{name: "missing", method: http.MethodGet, path: "/missing", status: 404, want: map[string]any{"error": "not_found", "message": "not found"}},
		{name: "post healthz", method: http.MethodPost, path: "/healthz", status: 405, want: map[string]any{"error": "method_not_allowed", "message": "method not allowed"}, wantAllow: true},
		{name: "post whoami", method: http.MethodPost, path: "/v1/whoami", header: "Bearer " + token, status: 405, want: map[string]any{"error": "method_not_allowed", "message": "method not allowed"}, wantAllow: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			s := newTestServer(t, &logs)
			req := httptest.NewRequest(tt.method, tt.path, nil)
			req.Header.Set("X-Request-Id", "inbound-id")
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			rec := httptest.NewRecorder()
			s.Handler().ServeHTTP(rec, req)

			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %q", rec.Code, tt.status, rec.Body.String())
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Fatalf("Content-Type = %q", ct)
			}
			id := rec.Header().Get("X-Request-Id")
			if !requestID.MatchString(id) {
				t.Fatalf("X-Request-Id = %q, want 32 hex characters", id)
			}
			if tt.wantAllow && !strings.Contains(rec.Header().Get("Allow"), "GET") {
				t.Fatalf("Allow = %q, want GET", rec.Header().Get("Allow"))
			}
			if tt.want != nil {
				var body map[string]any
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("body is not JSON: %v: %q", err, rec.Body.String())
				}
				if !jsonEqual(t, body, tt.want) {
					t.Fatalf("body = %v, want %v", body, tt.want)
				}
			}

			if strings.Contains(logs.String(), token) {
				t.Fatalf("log leaks the token: %q", logs.String())
			}
			lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
			// A protected route logs one auth line and one access line. A
			// public route, or a request the mux rejects with 405 before the
			// handler runs, logs the access line only.
			var authLines, accessLines int
			var access map[string]any
			for _, raw := range lines {
				var entry map[string]any
				if err := json.Unmarshal([]byte(raw), &entry); err != nil {
					t.Fatalf("log line is not JSON: %v", err)
				}
				switch entry["component"] {
				case "auth":
					authLines++
				case "http":
					accessLines++
					access = entry
				}
			}
			wantAuth := 0
			if tt.route != "" && tt.route != "GET /healthz" && tt.route != "GET /readyz" &&
				tt.status != http.StatusMethodNotAllowed {
				wantAuth = 1
			}
			if authLines != wantAuth {
				t.Fatalf("got %d auth log lines, want %d: %q", authLines, wantAuth, logs.String())
			}
			if accessLines != 1 || access == nil {
				t.Fatalf("got %d access log lines, want 1: %q", accessLines, logs.String())
			}
			line := access
			outcome := "success"
			if tt.status >= 500 {
				outcome = "error"
			}
			want := map[string]any{
				"component":  "http",
				"msg":        "request",
				"request_id": id,
				"method":     tt.method,
				"route":      tt.route,
				"status":     float64(tt.status),
				"outcome":    outcome,
			}
			for k, v := range want {
				if line[k] != v {
					t.Fatalf("log %s = %v, want %v; line %q", k, line[k], v, lines[len(lines)-1])
				}
			}
			if _, ok := line["duration_ms"].(float64); !ok {
				t.Fatalf("log duration_ms missing: %q", lines[len(lines)-1])
			}
		})
	}
}

func jsonEqual(t *testing.T, a, b any) bool {
	t.Helper()
	ja, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	jb, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.Equal(ja, jb)
}

func TestReadyz(t *testing.T) {
	tests := []struct {
		name   string
		checks []server.ReadyCheck
		status int
		body   string
	}{
		{name: "empty", checks: nil, status: 200, body: `{"checks":[]}`},
		{name: "ok", checks: []server.ReadyCheck{fixed{"db", "ok"}}, status: 200, body: `{"checks":[{"name":"db","status":"ok"}]}`},
		{name: "one down", checks: []server.ReadyCheck{fixed{"db", "ok"}, server.NotConfigured("other")}, status: 503, body: `{"checks":[{"name":"db","status":"ok"},{"name":"other","status":"not_configured"}]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			s := server.New(server.Options{Handler: logx.NewHandler(&logs, slog.LevelInfo), Auth: authtest.DevToken(token), Ready: tt.checks})
			router.MountShell(s)
			rec := httptest.NewRecorder()
			s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.body {
				t.Fatalf("body = %s, want %s", got, tt.body)
			}
		})
	}
}

type fixed struct{ name, status string }

func (f fixed) Name() string                    { return f.name }
func (f fixed) Status(_ context.Context) string { return f.status }

func TestPanicReturnsInternal(t *testing.T) {
	var logs bytes.Buffer
	s := newTestServer(t, &logs)
	s.Handle("GET /boom", auth.ChatUse, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("canary-panic")
	}))
	req := httptest.NewRequest(http.MethodGet, "/boom", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v", err)
	}
	if body["error"] != "internal" || body["message"] != "internal error" {
		t.Fatalf("body = %v", body)
	}
	if !strings.Contains(logs.String(), `"error_class":"panic"`) {
		t.Fatalf("log has no panic error_class: %q", logs.String())
	}
	if strings.Contains(logs.String(), "canary-panic") {
		t.Fatalf("log leaks the panic value: %q", logs.String())
	}
}

func TestShutdownDrainsInFlight(t *testing.T) {
	var logs bytes.Buffer
	s := newTestServer(t, &logs)
	started, release := make(chan struct{}), make(chan struct{})
	s.Handle("GET /hold", auth.ChatUse, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		w.WriteHeader(http.StatusOK)
	}))

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	served := make(chan error, 1)
	go func() { served <- s.ServeListener(ctx, ln) }()

	type result struct {
		status int
		err    error
	}
	got := make(chan result, 1)
	go func() {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+ln.Addr().String()+"/hold", nil)
		if err != nil {
			got <- result{err: err}
			return
		}
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			got <- result{err: err}
			return
		}
		_ = resp.Body.Close()
		got <- result{status: resp.StatusCode}
	}()

	<-started
	cancel()
	time.Sleep(50 * time.Millisecond)
	close(release)

	r := <-got
	if r.err != nil || r.status != http.StatusOK {
		t.Fatalf("in-flight request: status %d, err %v; want 200", r.status, r.err)
	}
	if err := <-served; err != nil {
		t.Fatalf("ServeListener = %v, want nil", err)
	}
}
