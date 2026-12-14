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

func TestTemperatureReachesTheProvider(t *testing.T) {
	srv := NewOAIServer([]OAIReply{{Content: "an answer"}})
	defer srv.Close()

	ctx := context.Background()
	b := NewGenkitBackend(ctx, "lab", srv.URL(), "key")
	warmth := 0.9
	if _, err := b.Generate(ctx, "m", GenerateRequest{
		Messages: []Message{{Role: "user", Content: "hi"}}, Temperature: &warmth,
	}); err != nil {
		t.Fatal(err)
	}

	sent := sentBody(t, srv.Bodies())
	got, _ := sent["temperature"].(float64)
	if got != warmth {
		t.Fatalf("temperature = %v, want %v: the pool is meant to be varied", sent["temperature"], warmth)
	}
}
