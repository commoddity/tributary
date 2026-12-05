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
			Blocks: []Block{{Text: "It named a relation.", Footnotes: []int{1}}},
		}},
		Synthesis:      []Block{{Text: "The later sense depends on the earlier one.", Footnotes: []int{1, 2}}},
		Contradictions: []Contradiction{{ClaimA: "It rose.", EvidenceA: 1, ClaimB: "It fell.", EvidenceB: 2, Note: "Both passages survive."}},
		OpenQuestions:  []string{"Which edition is authoritative?"},
		Sources: []Source{
			{ChunkID: 11, Title: "River Notes", Authors: []string{"A. Writer"}, SourceName: "Example Gazette", PublishedAt: &when, SectionPath: []string{"Part I", "Chapter 2"}, DeepLink: "https://example.org/read#a", Quote: "It named a relation."},
			{ChunkID: 12, Title: "Other Notes", SourceName: "Example Gazette", Truncated: true, Quote: "It fell."},
		},
		GeneratedAt: when,
	}
}

func TestMarkdownFootnotesResolveBothWays(t *testing.T) {
	md := sample().Markdown()
	markers := map[string]int{}
	for i := 0; i+3 < len(md); i++ {
		if md[i] == '[' && md[i+1] == '^' {
			j := i + 2
			for j < len(md) && md[j] >= '0' && md[j] <= '9' {
				j++
			}
			if j > i+2 && j < len(md) && md[j] == ']' {
				markers[md[i+2:j]]++
			}
		}
	}
	// Each number has at least one marker and exactly one definition.
	defs := map[string]int{}
	for _, line := range strings.Split(md, "\n") {
		if strings.HasPrefix(line, "[^") {
			if n, _, ok := strings.Cut(strings.TrimPrefix(line, "[^"), "]"); ok {
				defs[n]++
			}
		}
	}
	for _, n := range []string{"1", "2"} {
		if markers[n] < 2 {
			t.Fatalf("footnote %s appears %d times, want a marker and a definition", n, markers[n])
		}
		if defs[n] != 1 {
			t.Fatalf("footnote %s has %d definitions, want 1", n, defs[n])
		}
	}
	if markers["3"] != 0 {
		t.Fatalf("a footnote was invented: %d", markers["3"])
	}
	if !strings.Contains(md, "«River Notes»") || !strings.Contains(md, "Part I › Chapter 2") {
		t.Fatalf("definition lacks provenance:\n%s", md)
	}
	if !strings.Contains(md, "section supplied in part") {
		t.Fatal("a truncated section was not marked")
	}
	if !strings.Contains(md, "## Contradictions") || !strings.Contains(md, "## Open questions") {
		t.Fatalf("missing sections:\n%s", md)
	}
}

func TestMarkdownMarksAPartialReport(t *testing.T) {
	r := sample()
	r.Partial = true
	if !strings.Contains(r.Markdown(), "Partial report") {
		t.Fatal("partial report is not marked")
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
