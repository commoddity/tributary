// The router provider sends the strategy it was configured with, and refuses one the
// router would not accept rather than sending it and being silently ignored.
package model_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/model"
)

func strategyServer(t *testing.T) (*httptest.Server, *string) {
	t.Helper()
	got := new(string)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*got = r.Header.Get("X-OU-Strategy")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"1","object":"chat.completion","created":1,"model":"m",
			"choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],
			"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`))
	}))
	t.Cleanup(srv.Close)
	return srv, got
}

func TestOpenUncensoredSendsTheConfiguredStrategy(t *testing.T) {
	srv, got := strategyServer(t)
	provider, err := model.NewOpenUncensored(context.Background(), "openuncensored", config.ProviderConfig{
		Kind: "openuncensored", BaseURL: srv.URL, Routing: "cheapest",
	}, "key")
	if err != nil {
		t.Fatalf("NewOpenUncensored: %v", err)
	}
	if provider.Strategy() != model.StrategyCost {
		t.Fatalf("strategy = %q, want the alias resolved to cost", provider.Strategy())
	}
	if _, err := provider.Generate(context.Background(), "m", model.GenerateRequest{
		Messages: []model.Message{{Role: "user", Content: "hi"}},
	}); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if *got != "cost" {
		t.Fatalf("X-OU-Strategy = %q, want the canonical name the router accepts", *got)
	}
}

func TestOpenUncensoredDefaultsToTheRouterDefault(t *testing.T) {
	srv, got := strategyServer(t)
	provider, err := model.NewOpenUncensored(context.Background(), "openuncensored", config.ProviderConfig{
		Kind: "openuncensored", BaseURL: srv.URL,
	}, "key")
	if err != nil {
		t.Fatalf("NewOpenUncensored: %v", err)
	}
	if provider.Strategy() != model.StrategyDefault {
		t.Fatalf("strategy = %q, want default", provider.Strategy())
	}
	if _, err := provider.Generate(context.Background(), "m", model.GenerateRequest{
		Messages: []model.Message{{Role: "user", Content: "hi"}},
	}); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if *got != "default" {
		t.Fatalf("X-OU-Strategy = %q, want default", *got)
	}
}

func TestOpenUncensoredRefusesAnUnknownStrategy(t *testing.T) {
	_, err := model.NewOpenUncensored(context.Background(), "openuncensored", config.ProviderConfig{
		Kind: "openuncensored", BaseURL: "https://example.test/v1", Routing: "not-a-strategy",
	}, "key")
	if err == nil {
		t.Fatal("an unknown strategy was accepted, so the router would ignore it silently")
	}
	if !strings.Contains(err.Error(), "cheapest") {
		t.Fatalf("error = %v, want it to list the accepted strategies", err)
	}
}
