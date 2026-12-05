package reading_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/internal/chunk"
	"github.com/commoddity/tributary/internal/contract"
	"github.com/commoddity/tributary/internal/reading"
)

func TestBudget_Take(t *testing.T) {
	tests := []struct {
		name    string
		budget  reading.Budget
		sizes   []int
		want    []bool
		tokens  int
		omitted int
	}{
		{
			name:   "all fit",
			budget: reading.Budget{Tokens: 100, MinPassages: 1},
			sizes:  []int{10, 10, 10},
			want:   []bool{true, true, true},
			tokens: 30,
		},
		{
			name:    "the one that does not fit is skipped, not ending the loop",
			budget:  reading.Budget{Tokens: 100, MinPassages: 1},
			sizes:   []int{90, 50, 10},
			want:    []bool{true, false, true},
			tokens:  100,
			omitted: 1,
		},
		{
			name:    "the floor is taken regardless of spend",
			budget:  reading.Budget{Tokens: 10, MinPassages: 3},
			sizes:   []int{100, 100, 100, 1},
			want:    []bool{true, true, true, false},
			tokens:  300,
			omitted: 1,
		},
		{
			name:   "zero tokens is unlimited",
			budget: reading.Budget{},
			sizes:  []int{100000, 100000},
			want:   []bool{true, true},
			tokens: 200000,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var used reading.Used
			used.Budget = tt.budget
			for i, size := range tt.sizes {
				if got := used.Take(size); got != tt.want[i] {
					t.Fatalf("Take(%d) = %v, want %v", size, got, tt.want[i])
				}
			}
			if used.Tokens != tt.tokens {
				t.Fatalf("tokens = %d, want %d", used.Tokens, tt.tokens)
			}
			if used.Omitted() != tt.omitted {
				t.Fatalf("omitted = %d, want %d", used.Omitted(), tt.omitted)
			}
		})
	}
}

// TestSelectWhole is the rule that retires the silent clip. A section that fits
// the remaining allowance comes back whole and untruncated; only a section too
// large for the entire budget falls back to a window, and it says so.
func TestSelectWhole(t *testing.T) {
	long := strings.Repeat("word ", 4000) // well over the 4000-token cap
	short := "A short section."

	t.Run("a section that fits is returned whole", func(t *testing.T) {
		doc := bookDoc(short)
		ch := chunkAt(doc, 0, len(short))
		text, _, truncated, err := reading.SelectWhole(doc, ch, 0, nil, 1000)
		if err != nil {
			t.Fatalf("SelectWhole: %v", err)
		}
		if text != short {
			t.Fatalf("text = %q, want the whole section", text)
		}
		if truncated {
			t.Fatal("a section that fits must not be marked truncated")
		}
	})

	t.Run("a section larger than the whole budget falls back to a window", func(t *testing.T) {
		doc := bookDoc(long)
		ch := chunkAt(doc, 0, 200)
		text, _, truncated, err := reading.SelectWhole(doc, ch, 0, nil, 2000)
		if err != nil {
			t.Fatalf("SelectWhole: %v", err)
		}
		if len(text) >= len(long) {
			t.Fatal("expected a window, got the whole section")
		}
		if !truncated {
			t.Fatal("a window must be marked truncated")
		}
		if n, err := reading.CountTokens(text); err != nil || n > reading.MaxTokens {
			t.Fatalf("window tokens = %d err = %v, want <= %d", n, err, reading.MaxTokens)
		}
	})

	t.Run("no remaining allowance falls back to the capped path", func(t *testing.T) {
		doc := bookDoc(short)
		ch := chunkAt(doc, 0, len(short))
		text, _, _, err := reading.SelectWhole(doc, ch, 0, nil, 0)
		if err != nil {
			t.Fatalf("SelectWhole: %v", err)
		}
		if text != short {
			t.Fatalf("text = %q, want the whole section", text)
		}
	})
}

func bookDoc(text string) contract.Document {
	return contract.Document{
		Kind: contract.KindBook,
		Sections: []contract.Section{{
			Path: []string{"Chapter"}, Text: text, StartChar: 0, EndChar: len(text),
		}},
	}
}

func chunkAt(doc contract.Document, start, end int) chunk.Chunk {
	idx := 0
	return chunk.Chunk{
		SectionIndex: &idx,
		StartChar:    &start,
		EndChar:      &end,
		Text:         doc.Sections[0].Text[start:min(end, len(doc.Sections[0].Text))],
	}
}
