package report

import (
	"strings"
	"testing"
)

func comparisonWithEvidence(light, heavy int) Report {
	r := Report{
		Question: "How do they compare?",
		Method:   "compare-sources",
		Scope:    &Scope{Method: "compare-sources", Works: []string{"A Short Piece", "A Full Book"}},
	}
	for _, work := range []struct {
		id    string
		count int
	}{{"A Short Piece", light}, {"A Full Book", heavy}} {
		section := Section{ID: work.id, Kind: "work", Title: work.id}
		for range work.count {
			section.Blocks = append(section.Blocks, Block{Text: "A claim [1].", Footnotes: []int{1}})
		}
		r.Sections = append(r.Sections, section)
	}
	return r
}

func TestAComparisonSaysWhenOneSideIsMuchLighter(t *testing.T) {
	r := comparisonWithEvidence(2, 30)
	line := r.ScopeLine()
	if !strings.Contains(line, "one side rests on a short piece beside a full-length one") {
		t.Fatalf("a tenfold difference was not stated: %q", line)
	}
	if !strings.HasSuffix(line, ".") || strings.Count(line, ". ") != 0 {
		t.Fatalf("the clause broke the line into sentences: %q", line)
	}
}

func TestAComparisonOfComparableWorksSaysNothingAboutWeight(t *testing.T) {
	r := comparisonWithEvidence(12, 30)
	if line := r.ScopeLine(); strings.Contains(line, "short piece") {
		t.Fatalf("a threefold difference was called a weight problem: %q", line)
	}
}

func TestASurveyNeverCarriesTheWeightClause(t *testing.T) {
	r := comparisonWithEvidence(1, 40)
	r.Scope.Method = "literature-review"
	if line := r.ScopeLine(); strings.Contains(line, "short piece") {
		t.Fatalf("a survey carried a comparison's clause: %q", line)
	}
}

func TestAColumnWithNoCitationsIsNotCalledLighter(t *testing.T) {
	r := comparisonWithEvidence(0, 40)
	if line := r.ScopeLine(); strings.Contains(line, "short piece") {
		t.Fatalf("an unsourced column was described as a short piece: %q", line)
	}
}

func TestTheWeightClauseReachesEveryExport(t *testing.T) {
	r := comparisonWithEvidence(2, 30)
	if !strings.Contains(r.Markdown(), "short piece") {
		t.Fatal("the Markdown export lost the weight clause")
	}
	if !strings.Contains(r.PrintHTML(), "short piece") {
		t.Fatal("the print page lost the weight clause")
	}
	if !strings.Contains(r.reportXHTML(), "short piece") {
		t.Fatal("the EPUB lost the weight clause")
	}
}
