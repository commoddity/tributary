// A provider's configured headers reach the request, so a router that selects
// behaviour by header can be pinned from config.
package model_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/commoddity/tributary/backend/model"
)

func TestConfiguredHeadersReachTheProvider(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("X-OU-Strategy")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"1","object":"chat.completion","created":1,"model":"m",
			"choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],
			"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`))
	}))
	t.Cleanup(srv.Close)

	backend := model.NewGenkitBackendWithHeaders(context.Background(), "openuncensored", srv.URL,
		"key", map[string]string{"X-OU-Strategy": "cheapest"})

	if _, err := backend.Generate(context.Background(), "m", model.GenerateRequest{
		Messages: []model.Message{{Role: "user", Content: "hi"}},
	}); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if got != "cheapest" {
		t.Fatalf("X-OU-Strategy = %q, want the configured value to reach the provider", got)
	}
}
