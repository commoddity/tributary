package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/commoddity/tributary/internal/config"
	"github.com/commoddity/tributary/internal/logx"
	"github.com/commoddity/tributary/internal/server"
)

func TestServeIngest(t *testing.T) {
	cfg := config.Config{
		HTTPListen: "127.0.0.1:8080", MaxDocuments: 100, MaxRequestBytes: 25000000,
		MaxDocumentBytes: 10_000_000, MaxTokens: 400,
	}
	handler := logx.NewHandler(discard{}, cfg.LogLevel)
	srv, err := buildServer(cfg, handler, nil, []server.ReadyCheck{server.NotConfigured("db")})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()
	req := httptest.NewRequest(http.MethodPut, "/v1/documents", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("code=%d", w.Code)
	}
	cfg.DevToken = "canary-token"
	srv, err = buildServer(cfg, handler, nil, []server.ReadyCheck{server.NotConfigured("db")})
	if err != nil {
		t.Fatal(err)
	}
	req = httptest.NewRequest(http.MethodPut, "/v1/documents", bytes.NewReader([]byte(`{"documents":[]}`)))
	req.Header.Set("Authorization", "Bearer canary-token")
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("nil store code=%d body=%s", w.Code, w.Body.String())
	}
}

func TestServeSearchNilStore(t *testing.T) {
	cfg := config.Config{HTTPListen: "127.0.0.1:8080", DevToken: "canary-token", SearchKeep: 12}
	handler := logx.NewHandler(discard{}, cfg.LogLevel)
	srv, err := buildServer(cfg, handler, nil, []server.ReadyCheck{server.NotConfigured("db")})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.Handler()
	req := httptest.NewRequest(http.MethodGet, "/v1/search?q=hello", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("no token code=%d", w.Code)
	}
	req = httptest.NewRequest(http.MethodGet, "/v1/search?q=hello", nil)
	req.Header.Set("Authorization", "Bearer canary-token")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("nil store code=%d body=%s", w.Code, w.Body.String())
	}
	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["error"] != "not_configured" {
		t.Fatalf("body %#v", body)
	}
}

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }
