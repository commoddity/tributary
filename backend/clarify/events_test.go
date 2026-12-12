package clarify

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/reading"
)

func TestEvent_JSONFields(t *testing.T) {
	when := time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		ev   Event
		want map[string]any
	}{
		{
			name: "status",
			ev:   Event{Type: EventStatus, Phase: StatusSearching},
			want: map[string]any{"type": "status", "phase": "searching"},
		},
		{
			name: "token",
			ev:   Event{Type: EventToken, Text: "hi"},
			want: map[string]any{"type": "token", "text": "hi"},
		},
		{
			name: "citation",
			ev: Event{
				Type: EventCitation, N: 1, ChunkID: 9, DocumentID: 2, Title: "Note",
				Kind: "article", Source: "src", Quote: "exact", DeepLink: "https://example.test/a",
				SourceLink:  "https://example.test/a",
				Authors:     []string{"A. Writer"},
				Locator:     reading.Locator{DocumentID: 2, SectionPath: []string{"intro"}},
				PublishedAt: &when,
			},
			want: map[string]any{
				"type": "citation", "n": float64(1), "chunk_id": float64(9), "document_id": float64(2),
				"title": "Note", "kind": "article", "source": "src", "quote": "exact",
				"deep_link": "https://example.test/a", "source_link": "https://example.test/a",
				"authors": []any{"A. Writer"},
			},
		},
		{
			name: "warning",
			ev:   Event{Type: EventWarning, Message: "provider_fallback"},
			want: map[string]any{"type": "warning", "message": "provider_fallback"},
		},
		{
			name: "done",
			ev: Event{
				Type: EventDone, Model: "m", Provider: "p",
				Usage: model.Usage{InputTokens: 1, OutputTokens: 2},
			},
			want: map[string]any{"type": "done", "model": "m", "provider": "p"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := json.Marshal(tt.ev)
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}
			for k, v := range tt.want {
				if !jsonEqual(got[k], v) {
					t.Fatalf("key %q: got %#v want %#v (full %s)", k, got[k], v, raw)
				}
			}
			if tt.name == "done" {
				u, _ := got["usage"].(map[string]any)
				if u["InputTokens"] != float64(1) || u["OutputTokens"] != float64(2) {
					t.Fatalf("usage=%v", u)
				}
			}
			if tt.name == "citation" {
				if _, ok := got["locator"]; !ok {
					t.Fatalf("missing locator: %s", raw)
				}
			}
		})
	}
}

func jsonEqual(a, b any) bool {
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	return string(ja) == string(jb)
}
