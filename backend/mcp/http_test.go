package mcp_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/mcp"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/server"
)

func TestHTTP(t *testing.T) {
	sc := &script{passage: "pigeons"}
	srv := server.New(server.Options{
		Listen: "127.0.0.1:8080", Auth: authtest.DevToken("dev-token"), Handler: slog.DiscardHandler,
	})
	opts := mcp.Options{
		Retriever: sc, Policy: policy.Settings{FullText: policy.QuotesOnly, QuoteWords: 60},
		Keep: 12, Name: "tributary", Instructions: instructions, Log: slog.New(slog.DiscardHandler),
	}
	server.Mount(srv, server.Deps{MCP: &opts})
	if !contains(srv.Patterns(), "POST /mcp") {
		t.Fatalf("patterns %v", srv.Patterns())
	}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	status, body := postMCP(t, ts, "")
	if status != http.StatusUnauthorized || body != `{"error":"unauthorized","message":"missing or invalid token"}` || sc.called != 0 {
		t.Fatalf("missing token status=%d body=%s called=%d", status, body, sc.called)
	}
	status, body = postMCP(t, ts, "wrong")
	if status != http.StatusUnauthorized || body != `{"error":"unauthorized","message":"missing or invalid token"}` || sc.called != 0 {
		t.Fatalf("wrong token status=%d body=%s called=%d", status, body, sc.called)
	}

	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "test", Version: "v0.0.0"}, nil)
	cs, err := client.Connect(t.Context(), &sdkmcp.StreamableClientTransport{
		Endpoint: ts.URL + "/mcp",
		HTTPClient: &http.Client{Transport: bearer{
			base: ts.Client().Transport, token: "dev-token",
		}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	res := call(t, cs, "search", map[string]any{"query": "pigeons"})
	var hit searchWire
	decode(t, res, &hit)
	if res.IsError || len(hit.Results) != 1 {
		t.Fatalf("search %#v %s", hit, textOf(t, res))
	}

	req, err := http.NewRequest(http.MethodGet, ts.URL+"/mcp", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer dev-token")
	got, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = got.Body.Close() }()
	if got.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET status=%d", got.StatusCode)
	}
}

// TestHTTPForbidden proves POST /mcp requires mcp:read: a valid token carrying
// only chat:use is rejected before any tool runs.
func TestHTTPForbidden(t *testing.T) {
	sc := &script{passage: "pigeons"}
	srv := server.New(server.Options{
		Listen: "127.0.0.1:8080", Handler: slog.DiscardHandler,
		Auth: authtest.Token("chat-only", auth.ChatUse),
	})
	opts := mcp.Options{
		Retriever: sc, Policy: policy.Settings{FullText: policy.QuotesOnly, QuoteWords: 60},
		Keep: 12, Name: "tributary", Instructions: instructions, Log: slog.New(slog.DiscardHandler),
	}
	server.Mount(srv, server.Deps{MCP: &opts})
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	status, body := postMCP(t, ts, "chat-only")
	if status != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body %s", status, body)
	}
	if body != `{"error":"forbidden","message":"token lacks the required permission"}` {
		t.Fatalf("body = %s", body)
	}
	if sc.called != 0 {
		t.Fatalf("a tool ran for a forbidden request: %d calls", sc.called)
	}
}

func postMCP(t *testing.T, ts *httptest.Server, token string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, ts.URL+"/mcp", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, strings.TrimSpace(string(b))
}

type bearer struct {
	base  http.RoundTripper
	token string
}

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.token)
	return b.base.RoundTrip(r)
}
