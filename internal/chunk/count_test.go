package chunk_test

import (
	"testing"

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
