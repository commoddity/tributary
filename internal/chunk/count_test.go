package chunk_test

import (
	"testing"

	"github.com/weaviate/tiktoken-go"

	"github.com/commoddity/tributary/internal/chunk"
)

func TestCount(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		positive bool
	}{
		{name: "empty", text: "", positive: false},
		{name: "word", text: "hello", positive: true},
		{name: "repeated word", text: "hello hello", positive: true},
		{name: "special marker", text: "say <|endoftext|> now", positive: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := chunk.Count(tt.text)
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if (got > 0) != tt.positive {
				t.Fatalf("Count(%q) = %d, want positive %v", tt.text, got, tt.positive)
			}
			again, err := chunk.Count(tt.text)
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if again != got {
				t.Fatalf("Count(%q) = %d then %d", tt.text, got, again)
			}
		})
	}
}

func TestCountUsesCL100KOrdinary(t *testing.T) {
	enc, err := tiktoken.GetEncoding("cl100k_base")
	if err != nil {
		t.Fatal(err)
	}
	text := "say <|endoftext|> now"
	got, err := chunk.Count(text)
	if err != nil {
		t.Fatal(err)
	}
	ordinary := len(enc.EncodeOrdinary(text))
	special := len(enc.Encode(text, []string{"<|endoftext|>"}, nil))
	if ordinary == special {
		t.Fatal("fixture does not distinguish ordinary encoding from special-token encoding")
	}
	if got != ordinary {
		t.Fatalf("Count = %d, want cl100k EncodeOrdinary %d (special-token encoding %d)", got, ordinary, special)
	}
}

func TestChunkerVersion(t *testing.T) {
	if chunk.Version != "v1" {
		t.Fatalf("Version = %q, want v1", chunk.Version)
	}
}
