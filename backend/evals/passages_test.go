package evals_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/reading"
)

// TestToPassages_keepsTheDeepLink is the regression for a check that always reported
// zero.
//
// The citation-resolvability table counts how many citations carry "a link a reader can
// follow". ToPassages rebuilt every passage field by field and omitted DeepLink, so the
// count was 0 of 4 on a live run whose passages all had one. A check that cannot report
// anything but zero is the same class of defect as a dimension that always passes: it
// looks like a measurement and carries no information.
func TestToPassages_keepsTheDeepLink(t *testing.T) {
	in := []clarify.Passage{{
		Number:     1,
		Text:       "A passage with enough text to be judged.",
		DocumentID: 42,
		Title:      "A Work",
		Authors:    []string{"An Author"},
		DeepLink:   "/read/42?section=Chapter+1",
		Locator:    reading.Locator{SectionPath: []string{"Chapter 1"}},
	}}
	got := evals.ToPassages(in)
	if len(got) != 1 {
		t.Fatalf("passages = %d, want 1", len(got))
	}
	if got[0].DeepLink == "" {
		t.Fatal("the deep link was dropped, so the citation check can only report zero")
	}
	if got[0].DeepLink != in[0].DeepLink {
		t.Fatalf("deep link = %q, want %q", got[0].DeepLink, in[0].DeepLink)
	}
	// The count the report prints must see it too.
	res := evals.CitationResolvabilityOf(evals.Answer{Passages: got})
	if res.WithLink != 1 {
		t.Fatalf("with_link = %d, want 1", res.WithLink)
	}
	if res.WithSection != 1 {
		t.Fatalf("with_section = %d, want 1", res.WithSection)
	}
}
