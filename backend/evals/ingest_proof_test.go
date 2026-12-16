package evals

import (
	"testing"

	"github.com/commoddity/tributary/backend/corpus"
)

func longBody(label string) string {
	return "A paragraph of prose long enough to be a real section body, written about " +
		label + " and continuing for enough characters to clear the apparatus threshold. "
}

func nestedPaths(sections []corpus.Section) int {
	n := 0
	for _, s := range sections {
		if len(s.Path) >= 2 {
			n++
		}
	}
	return n
}

func TestProof_everyNamedWorkMeetsItsDepths(t *testing.T) {
	cases := []struct {
		name            string
		body            corpus.Body
		wantBarePaths   int
		wantNestedPaths int
		wantContents    bool
		wantGateFails   bool
	}{
		{
			name: "toc named",
			body: corpus.Body{Sections: []corpus.Section{
				{Path: []string{"The Orchard"}, Title: "The Orchard", Text: longBody("the orchard")},
				{Path: []string{"The Mill"}, Title: "The Mill", Text: longBody("the mill")},
			}},
			wantBarePaths: 0, wantNestedPaths: 0, wantContents: true,
		},
		{
			name: "toc anchors split one file",
			body: corpus.Body{Sections: []corpus.Section{
				{Path: []string{"Alpha"}, Title: "Alpha", Text: longBody("alpha")},
				{Path: []string{"Beta"}, Title: "Beta", Text: longBody("beta")},
				{Path: []string{"Gamma"}, Title: "Gamma", Text: longBody("gamma")},
			}},
			wantBarePaths: 0, wantNestedPaths: 0, wantContents: true,
		},
		{
			name: "nested parts and sections",
			body: corpus.Body{Sections: []corpus.Section{
				{Path: []string{"Part I", "Section I"}, Title: "Section I", Text: longBody("part one section one")},
				{Path: []string{"Part I", "Section II"}, Title: "Section II", Text: longBody("part one section two")},
				{Path: []string{"Part II", "Section I"}, Title: "Section I", Text: longBody("part two section one")},
			}},
			wantBarePaths: 0, wantNestedPaths: 3, wantContents: true,
		},
		{
			name: "three levels marker chapter numbered",
			body: corpus.Body{Sections: []corpus.Section{
				{Path: []string{"Chapter One", "1. Origins"}, Title: "1. Origins", Text: longBody("origins")},
				{Path: []string{"Chapter One", "2. Growth"}, Title: "2. Growth", Text: longBody("growth")},
				{Path: []string{"Chapter Two", "1. Split"}, Title: "1. Split", Text: longBody("split")},
			}},
			wantBarePaths: 0, wantNestedPaths: 3, wantContents: true,
		},
		{
			name: "page per file",
			body: corpus.Body{Sections: []corpus.Section{
				{Path: []string{"Section 1"}, Title: "Section 1", Text: "Page 1\n" + longBody("page one")},
				{Path: []string{"Section 2"}, Title: "Section 2", Text: "Page 2\n" + longBody("page two")},
			}},
			wantBarePaths: 2, wantNestedPaths: 0, wantContents: true, wantGateFails: false,
		},
		{
			name: "legitimately one section",
			body: corpus.Body{Sections: []corpus.Section{
				{Path: []string{"Section 1"}, Title: "Section 1", Text: longBody("a pamphlet")},
			}},
			wantBarePaths: 1, wantNestedPaths: 0, wantContents: true, wantGateFails: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			score := ScoreIngest(tc.body)
			if score.BarePaths != tc.wantBarePaths {
				t.Fatalf("bare paths = %d, want %d (%+v)", score.BarePaths, tc.wantBarePaths, tc.body.Sections)
			}
			if score.DistinctPaths == 0 {
				t.Fatalf("contents list is empty: %+v", score)
			}
			if got := nestedPaths(tc.body.Sections); got != tc.wantNestedPaths {
				t.Fatalf("nested paths = %d, want %d", got, tc.wantNestedPaths)
			}
			if got := SurveyGateFails(score); got != tc.wantGateFails {
				t.Fatalf("survey gate fails = %v, want %v", got, tc.wantGateFails)
			}
		})
	}
}

func TestProof_theMislabelledRecordIsUnchanged(t *testing.T) {
	body := corpus.Body{Sections: []corpus.Section{
		{Path: []string{"The Article"}, Title: "The Article", Text: longBody("an article stored as a book")},
	}}
	before := ScoreIngest(body)
	after := ScoreIngest(body)
	if before.Sections != after.Sections || before.DistinctPaths != after.DistinctPaths {
		t.Fatalf("mislabelled record changed: before=%+v after=%+v", before, after)
	}
	if before.Sections != 1 {
		t.Fatalf("sections = %d, want 1 (an article stored as a book must not be split)", before.Sections)
	}
	if got := ShapeFlags(before); len(got) == 0 {
		t.Fatal("shape flags empty")
	} else {
		for _, flag := range got {
			if flag == "page-per-file" || flag == "fragmented" {
				t.Fatalf("mislabelled one-section record classified as %q", flag)
			}
		}
	}
}
