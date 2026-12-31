package reading_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/reading"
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
	long := strings.Repeat("word ", 4000)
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

func TestSelectWholeReadsAChapterWithItsNeighbours(t *testing.T) {
	book := func(chapters ...string) contract.Document {
		doc := contract.Document{Kind: contract.KindBook}
		at := 0
		for i, text := range chapters {
			doc.Sections = append(doc.Sections, contract.Section{
				Path: []string{"Chapter " + strconv.Itoa(i+1)}, Text: text, StartChar: at, EndChar: at + len(text),
			})
			at += len(text)
		}
		return doc
	}
	chunkIn := func(doc contract.Document, index int) chunk.Chunk {
		sec := doc.Sections[index]
		return chunk.Chunk{
			SectionIndex: &index, StartChar: &sec.StartChar, EndChar: &sec.EndChar, Text: sec.Text,
		}
	}

	t.Run("a middle chapter carries the one before and the one after", func(t *testing.T) {
		doc := book("first.", "second.", "third.")
		text, _, truncated, err := reading.SelectWhole(doc, chunkIn(doc, 1), 0, nil, 100_000)
		if err != nil {
			t.Fatalf("SelectWhole: %v", err)
		}
		if truncated {
			t.Fatal("a window that fits must not be marked truncated")
		}
		for _, want := range []string{"first.", "second.", "third."} {
			if !strings.Contains(text, want) {
				t.Fatalf("text = %q, want it to contain %q", text, want)
			}
		}
		if strings.Index(text, "first.") > strings.Index(text, "second.") {
			t.Fatal("the window must read in document order")
		}
	})

	t.Run("the first chapter stops at the second", func(t *testing.T) {
		doc := book("first.", "second.", "third.")
		text, _, _, err := reading.SelectWhole(doc, chunkIn(doc, 0), 0, nil, 100_000)
		if err != nil {
			t.Fatalf("SelectWhole: %v", err)
		}
		if !strings.Contains(text, "second.") {
			t.Fatalf("text = %q, want the following chapter", text)
		}
		if strings.Contains(text, "third.") {
			t.Fatalf("text = %q, want the window clamped at the book's start", text)
		}
	})

	t.Run("the last chapter stops at the one before it", func(t *testing.T) {
		doc := book("first.", "second.", "third.")
		text, _, _, err := reading.SelectWhole(doc, chunkIn(doc, 2), 0, nil, 100_000)
		if err != nil {
			t.Fatalf("SelectWhole: %v", err)
		}
		if !strings.Contains(text, "second.") {
			t.Fatalf("text = %q, want the preceding chapter", text)
		}
		if strings.Contains(text, "first.") {
			t.Fatalf("text = %q, want the window clamped at the book's end", text)
		}
	})

	t.Run("an article is still read whole and not windowed", func(t *testing.T) {
		doc := contract.Document{
			Kind: contract.KindArticle,
			Sections: []contract.Section{
				{Path: []string{"One"}, Text: "alpha.", StartChar: 0, EndChar: 6},
				{Path: []string{"Two"}, Text: "bravo.", StartChar: 6, EndChar: 12},
			},
		}
		text, _, _, err := reading.SelectWhole(doc, chunkIn(doc, 0), 0, nil, 100_000)
		if err != nil {
			t.Fatalf("SelectWhole: %v", err)
		}
		if !strings.Contains(text, "alpha.") || !strings.Contains(text, "bravo.") {
			t.Fatalf("text = %q, want the whole article", text)
		}
	})
}
