package chat

import (
	"testing"
	"time"

	"github.com/commoddity/tributary/internal/contract"
	"github.com/commoddity/tributary/internal/reading"
)

// TestFormatPassages_keepsPrimaryAndCommentaryApart is the regression this
// change exists for.
//
// A retrieved set can hold Marx's own chapter and an article summarising it.
// Unlabelled, the two blocks are indistinguishable, and the model then reports
// a secondary author's gloss as the primary text's teaching — the failure the
// reference system names as "silently blending later commentary into the
// primary voice". The label must make the difference readable from the block
// alone, without the model needing either outside knowledge or a corpus lookup.
func TestFormatPassages_keepsPrimaryAndCommentaryApart(t *testing.T) {
	primary := Passage{
		Number: 1, Title: "Capital - Volume III", Text: "The rate of profit does not fall because…",
		Kind: contract.KindBook, Authors: []string{"Karl Marx"},
		SourceName:  "Marxists Internet Archive",
		PublishedAt: time.Date(1894, 10, 1, 0, 0, 0, 0, time.UTC),
		Locator:     reading.Locator{SectionPath: []string{"Chapter 14. Counteracting Influences"}},
	}
	commentary := Passage{
		Number: 2, Title: "The World in Economic Depression", Text: "What Marx calls the technical composition…",
		Kind: contract.KindArticle, Authors: []string{"An Interpreter"},
		SourceName: "A Journal",
		Locator:    reading.Locator{SectionPath: []string{"The Falling Rate of Profit"}},
	}

	got := formatPassages([]Passage{primary, commentary})
	for _, want := range []string{
		"Karl Marx", "book", "Chapter 14. Counteracting Influences",
		"An Interpreter", "article", "A Journal", "The Falling Rate of Profit",
	} {
		if !contains(got, want) {
			t.Fatalf("block lost %q, so the two voices are indistinguishable:\n%s", want, got)
		}
	}
	// The primary work must not be reported as the commentary.
	if contains(got, "Karl Marx · article") {
		t.Fatalf("labelled Marx as an article:\n%s", got)
	}
}

func contains(haystack, needle string) bool {
	return len(haystack) >= len(needle) && (needle == "" || indexOf(haystack, needle) >= 0)
}

func indexOf(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}
