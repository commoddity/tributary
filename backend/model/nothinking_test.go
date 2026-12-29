package model

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNoThinkingReachesAnOpenAICompatibleProvider(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"x","object":"chat.completion","created":1,"model":"m",
			"choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],
			"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`))
	}))
	t.Cleanup(srv.Close)

	backend := NewGenkitBackend(t.Context(), "test", srv.URL, "key")
	if _, err := backend.Generate(t.Context(), "m", GenerateRequest{
		Messages: []Message{{Role: "user", Content: "q"}}, AllowShort: true, NoThinking: true,
	}); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if body["reasoning_effort"] != "none" {
		t.Fatalf("reasoning_effort = %v, want none: a provider that ignores it thinks anyway and can spend the whole output budget on reasoning", body["reasoning_effort"])
	}
}
