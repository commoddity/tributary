package model

import (
	"context"
	"encoding/json"
	"testing"
)

func sentBody(t *testing.T, bodies []string) map[string]any {
	t.Helper()
	if len(bodies) == 0 {
		t.Fatal("no request reached the server")
	}
	sent := map[string]any{}
	if err := json.Unmarshal([]byte(bodies[0]), &sent); err != nil {
		t.Fatalf("request body is not json: %v", err)
	}
	return sent
}

func TestDeepSeekBackendDisablesThinkingWhenAsked(t *testing.T) {
	srv := NewOAIServer([]OAIReply{{Content: "an answer"}})
	defer srv.Close()

	ctx := context.Background()
	b := NewDeepSeekBackend(ctx, srv.URL(), "key")
	if _, err := b.Generate(ctx, "deepseek-flash", GenerateRequest{
		Messages: []Message{{Role: "user", Content: "hi"}}, NoThinking: true, MaxTokens: 50,
	}); err != nil {
		t.Fatal(err)
	}

	sent := sentBody(t, srv.Bodies())
	thinking, _ := sent["thinking"].(map[string]any)
	if thinking["type"] != "disabled" {
		t.Fatalf("thinking = %v, want disabled: a call that extracts from a given catalogue can spend its whole budget deliberating", sent["thinking"])
	}
	if sent["max_tokens"] != float64(50) {
		t.Fatalf("max_tokens = %v, want the budget on the wire", sent["max_tokens"])
	}
}

func TestDeepSeekBackendLeavesThinkingAloneByDefault(t *testing.T) {
	srv := NewOAIServer([]OAIReply{{Content: "an answer"}})
	defer srv.Close()

	ctx := context.Background()
	b := NewDeepSeekBackend(ctx, srv.URL(), "key")
	if _, err := b.Generate(ctx, "deepseek-flash", GenerateRequest{
		Messages: []Message{{Role: "user", Content: "hi"}},
	}); err != nil {
		t.Fatal(err)
	}

	if _, present := sentBody(t, srv.Bodies())["thinking"]; present {
		t.Fatal("thinking was switched off for a call that did not ask for it")
	}
}

func TestTemperatureReachesTheProvider(t *testing.T) {
	for _, tt := range []struct {
		name    string
		backend func(context.Context, string) *GenkitBackend
	}{
		{name: "generic plugin", backend: func(ctx context.Context, url string) *GenkitBackend {
			return NewGenkitBackend(ctx, "lab", url, "key")
		}},
		{name: "deepseek plugin", backend: func(ctx context.Context, url string) *GenkitBackend {
			return NewDeepSeekBackend(ctx, url, "key")
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			srv := NewOAIServer([]OAIReply{{Content: "an answer"}})
			defer srv.Close()

			warmth := 0.9
			if _, err := tt.backend(context.Background(), srv.URL()).Generate(
				context.Background(), "m", GenerateRequest{
					Messages: []Message{{Role: "user", Content: "hi"}}, Temperature: &warmth,
				}); err != nil {
				t.Fatal(err)
			}

			sent := sentBody(t, srv.Bodies())
			got, _ := sent["temperature"].(float64)
			if got != warmth {
				t.Fatalf("temperature = %v, want %v: the pool is meant to be varied", sent["temperature"], warmth)
			}
		})
	}
}
