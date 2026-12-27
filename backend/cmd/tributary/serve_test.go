package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/server"
)

const defaultMCPInstructions = "Search the corpus, then fetch a document by its id to read a page. Call expand with a chunk_id to read the surrounding section. Cite the title and the url returned by the tool. Verbatim text follows the server display policy and may be shorter than the stored passage."

func TestServe_rootIsNotTheWebApp(t *testing.T) {
	cfg := config.Config{HTTPListen: "127.0.0.1:8080"}
	handler := logx.NewHandler(discard{}, cfg.LogLevel)
	srv, err := buildServer(cfg, handler, nil, nil, authtest.DevToken("canary-token"))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept", "text/html")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("code=%d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("Content-Type = %q", ct)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v: %q", err, rec.Body.String())
	}
	if body["error"] != "not_found" || body["message"] != "not found" {
		t.Fatalf("body = %#v", body)
	}
	if strings.Contains(rec.Body.String(), "<main") {
		t.Fatalf("body=%q", rec.Body.String())
	}
	if got := rec.Header().Get("Content-Security-Policy"); got != "" {
		t.Fatalf("csp=%q", got)
	}
}

func TestServeIngest(t *testing.T) {
	cfg := config.Config{
		HTTPListen: "127.0.0.1:8080", MaxDocuments: 100, MaxRequestBytes: 25000000,
		MaxDocumentBytes: 10_000_000, MaxTokens: 400, AcceptWrites: true,
	}
	handler := logx.NewHandler(discard{}, cfg.LogLevel)
	srv, err := buildServer(cfg, handler, nil, []server.ReadyCheck{server.NotConfigured("db")}, authtest.DevToken("canary-token"))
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
	srv, err = buildServer(cfg, handler, nil, []server.ReadyCheck{server.NotConfigured("db")}, authtest.Token("canary-token", auth.IngestWrite))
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
	cfg := config.Config{HTTPListen: "127.0.0.1:8080", SearchKeep: 12}
	handler := logx.NewHandler(discard{}, cfg.LogLevel)
	srv, err := buildServer(cfg, handler, nil, []server.ReadyCheck{server.NotConfigured("db")}, authtest.DevToken("canary-token"))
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

func TestServeMCPNilStore(t *testing.T) {
	cfg := config.Config{
		HTTPListen: "127.0.0.1:8080", SearchKeep: 12, AcceptMCP: true,
		MCPName: "tributary", MCPInstructions: defaultMCPInstructions,
	}
	handler := logx.NewHandler(discard{}, cfg.LogLevel)
	srv, err := buildServer(cfg, handler, nil, []server.ReadyCheck{server.NotConfigured("db")}, authtest.DevToken("dev-token"))
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	req, err := http.NewRequest(http.MethodPost, ts.URL+"/mcp", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	res, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusUnauthorized || strings.TrimSpace(string(b)) != `{"error":"unauthorized","message":"missing or invalid token"}` {
		t.Fatalf("status=%d body=%s", res.StatusCode, b)
	}
	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "test", Version: "v0.0.0"}, nil)
	cs, err := client.Connect(t.Context(), &sdkmcp.StreamableClientTransport{
		Endpoint:   ts.URL + "/mcp",
		HTTPClient: &http.Client{Transport: bearerRoundTripper{base: ts.Client().Transport, token: "dev-token"}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	out, err := cs.CallTool(t.Context(), &sdkmcp.CallToolParams{Name: "search", Arguments: map[string]any{"query": "pigeons"}})
	if err != nil {
		t.Fatal(err)
	}
	if !out.IsError {
		t.Fatal("want tool error")
	}
	text, ok := out.Content[0].(*sdkmcp.TextContent)
	if !ok || text.Text != "search is not configured" {
		t.Fatalf("content %#v", out.Content)
	}
}

type bearerRoundTripper struct {
	base  http.RoundTripper
	token string
}

func (b bearerRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.token)
	return b.base.RoundTrip(r)
}

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }
