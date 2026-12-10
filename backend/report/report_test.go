package report

import (
	"strings"
	"testing"
	"time"
)

func sample() Report {
	when := time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)
	return Report{
		Question: "How did the term change?",
		Method:   "literature-review",
		Summary:  "The term narrowed.",
		Sections: []Section{{
			ID: "q1", Title: "Early use",
			// The marker is inside the paragraph, after the claim it supports.
			Blocks: []Block{{Text: "It named a relation [1].", Footnotes: []int{1}}},
		}},
		Synthesis:      []Block{{Text: "The later sense depends on the earlier one [1] [2].", Footnotes: []int{1, 2}}},
		Contradictions: []Contradiction{{ClaimA: "It rose.", EvidenceA: 1, ClaimB: "It fell.", EvidenceB: 2, Note: "Both passages survive."}},
		OpenQuestions:  []string{"Which edition is authoritative?"},
		Sources: []Source{
			{ChunkID: 11, DocumentID: 7, Title: "River Notes", Authors: []string{"A. Writer"}, SourceName: "Example Gazette", PublishedAt: &when, SectionPath: []string{"Part I", "Chapter 2"}, DeepLink: "https://example.org/read#a", Quote: "It named a relation."},
			{ChunkID: 12, DocumentID: 8, Title: "Other Notes", SourceName: "Example Gazette", Truncated: true, Quote: "It fell."},
		},
		GeneratedAt: when,
	}
}

func TestMarkdownSourcesAreNumberedInOrder(t *testing.T) {
	md := sample().Markdown()
	// Each marker has exactly one source line, and the lines are numbered from 1
	// so a reader following [1] finds the first entry.
	for _, n := range []string{"1", "2"} {
		if c := strings.Count(md, "["+n+"]"); c < 1 {
			t.Fatalf("footnote %s has no marker in the prose:\n%s", n, md)
		}
		if c := strings.Count(md, "\n"+n+". "); c != 1 {
			t.Fatalf("footnote %s has %d source lines, want 1:\n%s", n, c, md)
		}
	}
	if !strings.Contains(md, "«River Notes»") || !strings.Contains(md, "Part I › Chapter 2") {
		t.Fatalf("source line lacks provenance:\n%s", md)
	}
	if !strings.Contains(md, "section supplied in part") {
		t.Fatal("a truncated section was not marked")
	}
	if !strings.Contains(md, "## Contradictions") || !strings.Contains(md, "## Open questions") {
		t.Fatalf("missing sections:\n%s", md)
	}
}

// TestMarkdownKeepsTheMarkerAfterItsClaim is the report bug a reader reported:
// every number in a paragraph was collected at the end of it, so "…in the
// contemporary sense. [1] [3] [4] [6]" was the only citation shape the page had.
// The prose now carries its own markers and nothing appends to it.
func TestMarkdownKeepsTheMarkerAfterItsClaim(t *testing.T) {
	r := sample()
	r.Sections[0].Blocks = []Block{
		{Text: "The first claim [1]. The second claim [2].", Footnotes: []int{1, 2}},
	}
	md := r.Markdown()
	if !strings.Contains(md, "The first claim [1]. The second claim [2].") {
		t.Fatalf("the markers moved:\n%s", md)
	}
	// Nothing may be appended after the closing full stop.
	if strings.Contains(md, "The second claim [2]. [") {
		t.Fatalf("a cluster was appended after the paragraph:\n%s", md)
	}
}

func TestMarkdownMarksAPartialReport(t *testing.T) {
	r := sample()
	r.Partial = true
	if !strings.Contains(r.Markdown(), "Partial report") {
		t.Fatal("partial report is not marked")
	}
}

// TestContradictionsCiteWithoutOpeningASentence pins the shape the citation check
// requires: a marker closing a claim's full stop reads as a sentence that opens with a
// number, and it also leaves ambiguous whether the citation supports the claim or the
// "Against" clause. The marker belongs before the stop.
func TestContradictionsCiteWithoutOpeningASentence(t *testing.T) {
	md := sample().Markdown()
	if strings.Contains(md, ". [1]") || strings.Contains(md, ". [2]") {
		t.Fatalf("a contradiction marker follows a full stop:\n%s", md)
	}
	if !strings.Contains(md, "It rose [1].") || !strings.Contains(md, "It fell [2].") {
		t.Fatalf("contradiction claims do not carry their own markers:\n%s", md)
	}
}

func TestContradictionsSurviveAClaimThatAlreadyEndsInPunctuation(t *testing.T) {
	r := sample()
	r.Contradictions = []Contradiction{{
		ClaimA: "Did it rise?", EvidenceA: 1,
		ClaimB: "It fell!", EvidenceB: 2,
	}}
	md := r.Markdown()
	if strings.Contains(md, "? [1]") || strings.Contains(md, "! [2]") {
		t.Fatalf("a marker follows terminal punctuation:\n%s", md)
	}
	if !strings.Contains(md, "Did it rise [1].") || !strings.Contains(md, "It fell [2].") {
		t.Fatalf("a claim lost its marker:\n%s", md)
	}
}

func TestFootnoteOfBounds(t *testing.T) {
	r := sample()
	if _, ok := r.FootnoteOf(0); ok {
		t.Fatal("footnote 0 resolved")
	}
	if _, ok := r.FootnoteOf(3); ok {
		t.Fatal("footnote past the end resolved")
	}
	if src, ok := r.FootnoteOf(1); !ok || src.ChunkID != 11 {
		t.Fatalf("footnote 1 = %+v", src)
	}
}
