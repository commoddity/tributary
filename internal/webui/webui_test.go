package webui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/internal/auth"
	"github.com/commoddity/tributary/internal/logx"
	"github.com/commoddity/tributary/internal/server"
)

func TestEmbed_distIncludesAstroBundles(t *testing.T) {
	entries, err := tree.ReadDir("dist/_astro")
	if err != nil {
		t.Fatalf("read dist/_astro: %v (run make web-build)", err)
	}
	if len(entries) == 0 {
		t.Fatal("dist/_astro is empty — run make web-build before go test")
	}
}

func TestRegister_servesAstroBundle(t *testing.T) {
	entries, err := tree.ReadDir("dist/_astro")
	if err != nil {
		t.Fatalf("read dist/_astro: %v", err)
	}
	var bundle string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".js") {
			bundle = "_astro/" + e.Name()
			break
		}
	}
	if bundle == "" {
		t.Fatal("no .js in dist/_astro — run make web-build")
	}
	s := server.New(server.Options{
		Listen: "127.0.0.1:0", ShutdownTimeout: time.Second,
		Handler: logx.NewHandler(io.Discard, 0),
		Auth:    auth.NewDevToken("tok"),
	})
	Register(s)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/"+bundle, nil)
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /%s status=%d", bundle, rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "javascript") {
		t.Fatalf("content-type=%q", ct)
	}
}

func TestRegisterOffHint_html(t *testing.T) {
	s := server.New(server.Options{
		Listen: "127.0.0.1:0", ShutdownTimeout: time.Second,
		Handler: logx.NewHandler(io.Discard, 0),
		Auth:    auth.NewDevToken("tok"),
	})
	RegisterOffHint(s)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept", "text/html")
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "serve_web_ui") {
		t.Fatalf("body=%q", rec.Body.String())
	}
}

// Run make web-build before go test ./internal/webui so go:embed sees a current build.
func TestRegister_readerSpaFallback(t *testing.T) {
	s := server.New(server.Options{
		Listen: "127.0.0.1:0", ShutdownTimeout: time.Second,
		Handler: logx.NewHandler(io.Discard, 0),
		Auth:    auth.NewDevToken("tok"),
	})
	Register(s)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/read/7", nil)
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "reader-app") {
		t.Fatalf("body=%q", rec.Body.String())
	}
}

func TestRegister_spaFallback(t *testing.T) {
	s := server.New(server.Options{
		Listen: "127.0.0.1:0", ShutdownTimeout: time.Second,
		Handler: logx.NewHandler(io.Discard, 0),
		Auth:    auth.NewDevToken("tok"),
	})
	Register(s)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/conversations/", nil)
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	ctype := rec.Header().Get("Content-Type")
	if !strings.Contains(ctype, "text/html") {
		t.Fatalf("content-type=%q", ctype)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "<main") {
		t.Fatalf("body missing main landmark")
	}
}

func TestRegister_contentSecurityPolicy(t *testing.T) {
	s := server.New(server.Options{
		Listen: "127.0.0.1:0", ShutdownTimeout: time.Second,
		Handler: logx.NewHandler(io.Discard, 0),
		Auth:    auth.NewDevToken("tok"),
	})
	Register(s)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	csp := rec.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "frame-src") {
		t.Fatalf("csp=%q", csp)
	}
	if !strings.Contains(csp, "https://www.youtube-nocookie.com") {
		t.Fatalf("csp=%q", csp)
	}
}

func TestRegister_servesIndex(t *testing.T) {
	s := server.New(server.Options{
		Listen: "127.0.0.1:0", ShutdownTimeout: time.Second,
		Handler: logx.NewHandler(io.Discard, 0),
		Auth:    auth.NewDevToken("tok"),
	})
	Register(s)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Tributary") {
		t.Fatalf("body=%q", rec.Body.String())
	}
}

func TestRegister_doesNotShadowAPI(t *testing.T) {
	s := server.New(server.Options{
		Listen: "127.0.0.1:0", ShutdownTimeout: time.Second,
		Handler: logx.NewHandler(io.Discard, 0),
		Auth:    auth.NewDevToken("tok"),
	})
	Register(s)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/whoami", nil)
	req.Header.Set("Authorization", "Bearer tok")
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"subject"`) {
		t.Fatalf("body=%q", rec.Body.String())
	}
}

func TestDisabled_rootNotFound(t *testing.T) {
	s := server.New(server.Options{
		Listen: "127.0.0.1:0", ShutdownTimeout: time.Second,
		Handler: logx.NewHandler(io.Discard, 0),
		Auth:    auth.NewDevToken("tok"),
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status=%d", rec.Code)
	}
}
