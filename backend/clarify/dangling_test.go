package clarify

import (
	"regexp"
	"strings"
	"testing"
)

// TestNoDanglingMarkersAfterRenumber is the defect a 40-question eval found.
func TestNoDanglingMarkersAfterRenumber(t *testing.T) {
	passages := []Passage{
		{Number: 1, Text: "the first passage says something quotable"},
		{Number: 2, Text: "the second passage says something else"},
		{Number: 3, Text: "the third passage is never verified"},
	}
	ok := []VerifiedCitation{{PassageN: 1}, {PassageN: 2}}
	draft := "A claim [1]. Another claim [3]. A third claim [2]."

	got, dense := denseCitations(draft, passages, ok)

	markers := regexp.MustCompile(`\[\d+\]`).FindAllString(got, -1)
	for _, m := range markers {
		if m == "[3]" {
			t.Fatalf("an unverified marker survived: %q", got)
		}
	}
	if !strings.Contains(got, "[1]") || !strings.Contains(got, "[2]") {
		t.Fatalf("verified markers were lost: %q", got)
	}
	if len(dense) != 2 {
		t.Fatalf("dense map = %v, want the two verified slots", dense)
	}
}

// TestDenseCitations_keepsVerifiedOnly records that the map never invents a number
// for an unverified slot.
func TestDenseCitations_keepsVerifiedOnly(t *testing.T) {
	passages := []Passage{{Number: 1}, {Number: 2}}
	ok := []VerifiedCitation{{PassageN: 2}}
	_, dense := denseCitations("Claim [1] and [2].", passages, ok)
	if _, exists := dense[1]; exists {
		t.Fatalf("slot 1 was numbered though it was never verified: %v", dense)
	}
	if dense[2] != 1 {
		t.Fatalf("slot 2 = %d, want 1: the first verified citation is [1]", dense[2])
	}
}
