// Package server is the HTTP shell: routing, health and readiness, request ids,
// access logs, JSON errors, panic recovery and graceful shutdown.
package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/logx"
)

// ReadyCheck is one named readiness probe. Status "ok" means ready.
type ReadyCheck interface {
	Name() string
	Status(ctx context.Context) string
}

type notConfigured string

// NotConfigured returns a check that always reports "not_configured".
func NotConfigured(name string) ReadyCheck { return notConfigured(name) }

func (n notConfigured) Name() string                  { return string(n) }
func (n notConfigured) Status(context.Context) string { return "not_configured" }

// Options configure a Server.
type Options struct {
	Listen          string
	ShutdownTimeout time.Duration
	Handler         slog.Handler
	Auth            auth.Authenticator
	Ready           []ReadyCheck
	// SessionBearer wraps every route. It exists so the browser's session cookie
	// can be turned into the bearer token auth.Require already understands, which
	// keeps 40-odd route registrations unchanged. Nil means bearer only.
	SessionBearer func(http.Handler) http.Handler
}

// Route is one registered route and the permission it requires.
type Route struct {
	Pattern    string
	Permission auth.Permission
	Public     bool
}

// Method returns the HTTP method of the route pattern.
func (r Route) Method() string {
	method, _, _ := strings.Cut(r.Pattern, " ")
	return method
}

// Path returns the path of the route pattern.
func (r Route) Path() string {
	_, path, _ := strings.Cut(r.Pattern, " ")
	return path
}

// Server routes requests and owns the listener lifecycle.
type Server struct {
	opts    Options
	mux     *http.ServeMux
	log     *slog.Logger
	httpLog *slog.Logger
	authLog *slog.Logger
	routes  []Route
	// background runs while the listener is up. Workers install themselves here
	// so they start and stop with the server.
	background []func(ctx context.Context)
}

// SetBackground installs a function that runs for the life of the listener.
// Several may be installed; they run concurrently.
func (s *Server) SetBackground(run func(ctx context.Context)) {
	s.background = append(s.background, run)
}

// New returns a Server with the health, readiness and whoami routes registered.
func New(opts Options) *Server {
	s := &Server{
		opts:    opts,
		mux:     http.NewServeMux(),
		log:     logx.WithComponent(opts.Handler, "server"),
		httpLog: logx.WithComponent(opts.Handler, "http"),
		authLog: logx.WithComponent(opts.Handler, "auth"),
	}
	return s
}

// HealthHandler is the public liveness probe.
func HealthHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
}

// ReadyHandler is the public readiness probe.
func (s *Server) ReadyHandler() http.Handler {
	return http.HandlerFunc(s.readyz)
}

// WhoamiHandler reports the authenticated caller.
func WhoamiHandler() http.Handler {
	return http.HandlerFunc(whoami)
}

// Handler returns the root handler, including middleware and JSON errors.
func (s *Server) Handler() http.Handler { return s }

// Root is the handler a listener serves: the session bridge, then the shell.
//
// The bridge runs outside the shell so a request carrying only a cookie is
// indistinguishable from one carrying a bearer token by the time any route sees
// it, and so the access log still records one request.
func (s *Server) Root() http.Handler {
	if s.opts.SessionBearer == nil {
		return s
	}
	return s.opts.SessionBearer(s)
}

// Handle registers h behind the auth middleware, which requires perm.
// It panics when perm is not in the closed set, or when Options.Auth is nil.
func (s *Server) Handle(pattern string, perm auth.Permission, h http.Handler) {
	if s.opts.Auth == nil {
		panic("server: Handle requires Options.Auth")
	}
	s.mux.Handle(pattern, auth.Require(s.opts.Auth, perm, pattern, s.authLog, h))
	s.routes = append(s.routes, Route{Pattern: pattern, Permission: perm})
}

// HandlePublic registers h without authentication. Only health and readiness
// probes use it, and the comment at the call site says why they are open.
func (s *Server) HandlePublic(pattern string, h http.Handler) {
	s.mux.Handle(pattern, h)
	s.routes = append(s.routes, Route{Pattern: pattern, Public: true})
}

// Routes returns a copy of the registered routes.
func (s *Server) Routes() []Route {
	return append([]Route{}, s.routes...)
}

// Patterns returns a copy of the registered method and path pairs.
func (s *Server) Patterns() []string {
	patterns := make([]string, 0, len(s.routes))
	for _, r := range s.routes {
		patterns = append(patterns, r.Pattern)
	}
	return patterns
}

// Run listens on Options.Listen and serves until ctx is done.
func (s *Server) Run(ctx context.Context) error {
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", s.opts.Listen)
	if err != nil {
		s.log.Error("listen", "outcome", "error", "operation", "listen", "error_class", fmt.Sprintf("%T", err), "error", err.Error())
		return fmt.Errorf("server: listen: %w", err)
	}
	return s.ServeListener(ctx, ln)
}

// ServeListener serves on ln until ctx is done, then drains in-flight requests
// for up to Options.ShutdownTimeout.
func (s *Server) ServeListener(ctx context.Context, ln net.Listener) error {
	srv := &http.Server{Handler: s.Root(), ReadHeaderTimeout: 5 * time.Second}
	s.log.Info("listen", "outcome", "success", "addr", ln.Addr().String())
	if len(s.background) > 0 {
		for _, run := range s.background {
			go run(ctx)
		}
	}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()

	select {
	case err := <-served:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		s.log.Error("serve", "outcome", "error", "operation", "serve", "error_class", fmt.Sprintf("%T", err), "error", err.Error())
		return fmt.Errorf("server: serve: %w", err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.opts.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		s.log.Error("shutdown", "outcome", "error", "operation", "shutdown", "error_class", fmt.Sprintf("%T", err), "error", err.Error())
		return fmt.Errorf("server: shutdown: %w", err)
	}
	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		s.log.Error("serve", "outcome", "error", "operation", "serve", "error_class", fmt.Sprintf("%T", err), "error", err.Error())
		return fmt.Errorf("server: serve: %w", err)
	}
	s.log.Info("shutdown", "outcome", "success")
	return nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id, err := newRequestID()
	if err != nil {
		s.httpLog.Error("request", "outcome", "error", "operation", "request_id", "error_class", fmt.Sprintf("%T", err))
		writeError(w, http.StatusInternalServerError)
		return
	}
	w.Header().Set("X-Request-Id", id)
	sw := &statusWriter{ResponseWriter: w}
	h, route := s.mux.Handler(r)

	defer func() {
		outcome, level := "success", slog.LevelInfo
		if sw.status >= 500 {
			outcome, level = "error", slog.LevelError
		}
		s.httpLog.Log(r.Context(), level, "request",
			"request_id", id,
			"method", r.Method,
			"route", route,
			"status", sw.status,
			"duration_ms", time.Since(start).Milliseconds(),
			"outcome", outcome,
		)
	}()
	defer func() {
		if recover() == nil {
			return
		}
		s.httpLog.Error("panic", "outcome", "error", "operation", "serve", "error_class", "panic", "request_id", id)
		if sw.status == 0 {
			writeError(sw, http.StatusInternalServerError)
		} else {
			sw.status = http.StatusInternalServerError
		}
	}()

	if route != "" {
		s.mux.ServeHTTP(sw, r)
		if sw.status == 0 {
			sw.status = http.StatusOK
		}
		return
	}
	rec := &recorder{header: http.Header{}}
	h.ServeHTTP(rec, r)
	if rec.status == http.StatusMethodNotAllowed {
		w.Header().Set("Allow", rec.header.Get("Allow"))
		writeError(sw, http.StatusMethodNotAllowed)
		return
	}
	writeError(sw, http.StatusNotFound)
}

type checkStatus struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	checks := make([]checkStatus, 0, len(s.opts.Ready))
	status := http.StatusOK
	for _, c := range s.opts.Ready {
		st := c.Status(r.Context())
		if st != "ok" {
			status = http.StatusServiceUnavailable
		}
		checks = append(checks, checkStatus{Name: c.Name(), Status: st})
	}
	writeJSON(w, status, map[string][]checkStatus{"checks": checks})
}

func whoami(w http.ResponseWriter, r *http.Request) {
	id, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"subject": id.Subject, "name": id.Name})
}

func newRequestID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func writeError(w http.ResponseWriter, status int) {
	code, message := "internal", "internal error"
	switch status {
	case http.StatusUnauthorized:
		code, message = "unauthorized", "missing or invalid token"
	case http.StatusNotFound:
		code, message = "not_found", "not found"
	case http.StatusMethodNotAllowed:
		code, message = "method_not_allowed", "method not allowed"
	}
	writeJSON(w, status, map[string]string{"error": code, "message": message})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// statusWriter records the status code for the access log.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// recorder captures the mux's own 404 or 405 so the shell can answer in JSON.
type recorder struct {
	header http.Header
	status int
}

func (r *recorder) Header() http.Header { return r.header }

func (r *recorder) WriteHeader(code int) {
	if r.status == 0 {
		r.status = code
	}
}

func (r *recorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return len(b), nil
}
