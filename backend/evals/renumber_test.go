package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// TestRenumberedPassages_matchTheAnswer is the defect this file exists for.
//
// An answer's markers are renumbered to 1..N in reading order, while the passages
// were supplied under the model's own slot numbers. A judge reading the answer's "[1]"
// beside slot-numbered passages attributes every claim to the wrong source, and
// reports a faithfulness failure that is really a numbering mismatch. Measured on a
// 40-question run: 22 of 27 faithfulness failures were potentially this artefact.
func TestRenumberedPassages_matchTheAnswer(t *testing.T) {
	passages := []evals.Passage{
		{Number: 1, Title: "Unused", Text: "a"},
		{Number: 2, Title: "Cited first", Text: "b"},
		{Number: 3, Title: "Unused too", Text: "c"},
		{Number: 4, Title: "Cited second", Text: "d"},
		{Number: 5, Title: "Unused again", Text: "e"},
	}
	renumbered := evals.RenumberPassages(passages, map[int]int{2: 1, 4: 2})

	if len(renumbered) != 2 {
		t.Fatalf("kept %d passages, want only the 2 the answer cites: %+v", len(renumbered), renumbered)
	}
	if renumbered[0].Number != 1 || renumbered[0].Title != "Cited first" {
		t.Errorf("passage 1 = %+v, want the first cited passage", renumbered[0])
	}
	if renumbered[1].Number != 2 || renumbered[1].Title != "Cited second" {
		t.Errorf("passage 2 = %+v, want the second cited passage", renumbered[1])
	}
}

// TestRenumberedPassages_noMapKeepsSlots checks the fallback.
func TestRenumberedPassages_noMapKeepsSlots(t *testing.T) {
	passages := []evals.Passage{{Number: 1, Title: "A"}, {Number: 2, Title: "B"}}
	got := evals.RenumberPassages(passages, nil)
	if len(got) != 2 || got[0].Number != 1 || got[1].Number != 2 {
		t.Fatalf("got %+v, want the passages unchanged", got)
	}
}

// TestRenumberedPassages_sortedByMarker checks the order the judge reads.
func TestRenumberedPassages_sortedByMarker(t *testing.T) {
	passages := []evals.Passage{
		{Number: 1, Title: "First slot"},
		{Number: 2, Title: "Second slot"},
		{Number: 3, Title: "Third slot"},
	}
	got := evals.RenumberPassages(passages, map[int]int{3: 1, 1: 2})
	if len(got) != 2 {
		t.Fatalf("got %d passages, want 2", len(got))
	}
	var titles []string
	for _, p := range got {
		titles = append(titles, p.Title)
	}
	if !strings.HasPrefix(titles[0], "Third") || !strings.HasPrefix(titles[1], "First") {
		t.Fatalf("order = %v, want the third slot then the first", titles)
	}
}
