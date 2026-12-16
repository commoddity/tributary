package clarify

import (
	"strings"
	"testing"
)

// TestRepairVagueSubjects is the regression for the most frequent citation-form
// failure across every measured run: the answer closing with "the passages do not
// establish…" instead of naming the works it checked.
func TestRepairVagueSubjects(t *testing.T) {
	passages := []Passage{
		{Number: 1, Title: "Capital - Volume III", Authors: []string{"Karl Marx"}},
		{Number: 2, Title: "Accumulation of Capital", Authors: []string{"Rosa Luxemburg"}},
		{Number: 3, Title: "The State and Revolution", Authors: []string{"V.I. Lenin"}},
	}
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "the closing limitation is rewritten",
			in:   "Marx sets out the distinction [1].\n\nThe passages do not establish that any observed rise measures socialisation.",
			want: "*Capital - Volume III* do not establish",
		},
		{
			name: "a plain subject is rewritten",
			in:   "Marx sets out the distinction [1].\n\nThe corpus supports the first reading.",
			want: "*Capital - Volume III*",
		},
		{
			name: "a heading is rewritten too",
			in:   "Marx sets out the distinction [1].\n\n## What the passages show",
			want: "## What *Capital - Volume III* show",
		},
		{
			name: "an answer citing nothing is left alone",
			in:   "The passages are absent here.",
			want: "The passages are absent here.",
		},
		{
			name: "three cited works still substitute cleanly",
			in:   "Marx sets out the distinction [1], and Luxemburg extends it [2], and Lenin restates it [3].\n\nThe passages do not settle the point.",
			want: "*Capital - Volume III*, *Accumulation of Capital* and *The State and Revolution* do not settle the point.",
		},
		{
			name: "an honest reference to what was checked is left alone",
			in:   "Marx sets out the distinction [1].\n\nNo year can be extracted from the texts I have checked.",
			want: "No year can be extracted from the texts I have checked.",
		},
		{
			name: "a mid-sentence reference is left alone",
			in:   "Marx sets out the distinction [1].\n\nThe chapter is the passage that does periodise the work.",
			want: "The chapter is the passage that does periodise the work.",
		},
		{
			name: "a sentence after a full stop is rewritten",
			in:   "Marx sets out the distinction [1]. The passages do not establish it.",
			want: "*Capital - Volume III* do not establish it.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := repairVagueSubjects(tt.in, passages)
			if !strings.Contains(got, tt.want) {
				t.Fatalf("got %q, want it to contain %q", got, tt.want)
			}
		})
	}
}

// TestRepairLeadingMarkers covers the other mechanical fault: a sentence that
// opens with a marker instead of following a named claim.
func TestRepairLeadingMarkers(t *testing.T) {
	tests := []struct {
		name        string
		in          string
		want        string
		wantNoBare  bool
		wantFixedAt int
	}{
		{
			name:        "a later sentence is joined to the previous one",
			in:          "Marx sets out the distinction.\n\n[2] shows the same movement in capital's accounts.",
			want:        "Marx sets out the distinction, and [2] shows",
			wantNoBare:  true,
			wantFixedAt: 1,
		},
		{
			name:        "an opening sentence moves the marker inside",
			in:          "[2] shows the same movement in capital's accounts.",
			wantNoBare:  true,
			wantFixedAt: 1,
		},
		{
			name:        "a clean answer is untouched",
			in:          "Karl Marx argues the rate falls [1].",
			want:        "Karl Marx argues the rate falls [1].",
			wantNoBare:  true,
			wantFixedAt: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, n := repairLeadingMarkers(tt.in)
			if tt.want != "" && !strings.Contains(got, tt.want) {
				t.Fatalf("got %q, want it to contain %q", got, tt.want)
			}
			if tt.wantNoBare {
				for _, issue := range AttributionIssues(got) {
					if issue.Reason == ReasonLeader {
						t.Fatalf("marker still leads a sentence: %q", got)
					}
				}
			}
			if n != tt.wantFixedAt {
				t.Fatalf("fixed = %d, want %d (got %q)", n, tt.wantFixedAt, got)
			}
		})
	}
}

// TestRepairCitationForm_doesNotInvent checks the repair never adds a name or
// title the corpus did not record. A repair that fabricates provenance would be
// worse than the fault it fixes.
func TestRepairCitationForm_doesNotInvent(t *testing.T) {
	passages := []Passage{{Number: 1, Title: "", Authors: nil}}
	got, _ := RepairCitationForm("The passages are unclear [1].", passages)
	if strings.Contains(got, "*") {
		t.Fatalf("invented a title: %q", got)
	}
}
