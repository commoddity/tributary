package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// sourcingAnswer builds an answer whose citation dimensions all fail together, which is what
// a single source-identity error looks like: the model cites one work for a claim another
// work makes, and five separate dimensions each notice.
func sourcingAnswer(id string, failing ...evals.Dimension) evals.Answer {
	verdicts := make([]evals.Verdict, 0, len(failing))
	for _, d := range failing {
		verdicts = append(verdicts, evals.Verdict{Dimension: d, Pass: false, Note: "one source-identity error"})
	}
	return evals.Answer{QuestionID: id, Judgement: evals.Judgement{Verdicts: verdicts}}
}

// TestReport_groupsCorrelatedSourcingFailures checks that one cause counted five times reads as
// one cause.
//
// Measured on five overnight repeats: the failing runs all showed faithfulness,
// citation_precision, attribution_correctness, provenance_completeness and section_fidelity
// failing together, from one error — a passage from one work cited for a claim about another.
// Reporting five rows implies five defects and sends a reader to five places.
func TestReport_groupsCorrelatedSourcingFailures(t *testing.T) {
	r := evals.Report{
		Set: "research-rubric", StartedAt: "2026-12-09T00:00:00Z",
		Comparison: &evals.Comparison{Baselines: []evals.BaselineResult{{
			Baseline: evals.BaselineResearch,
			Answers: []evals.Answer{sourcingAnswer("r04",
				evals.DimFaithfulness, evals.DimCitationPrecision, evals.DimAttributionCorrectness,
				evals.DimProvenanceCompleteness, evals.DimSectionFidelity, evals.DimCitationScholarship,
			)},
		}}},
	}
	r.Finish()
	md := r.Markdown()

	if !strings.Contains(md, "one sourcing failure") && !strings.Contains(md, "Sourcing") {
		t.Fatalf("the report does not group the correlated failures:\n%s", md)
	}
	// The individual verdicts stay; only the summary groups them.
	if !strings.Contains(md, "Faithfulness") {
		t.Errorf("grouping dropped the per-dimension table:\n%s", md)
	}
}

// TestReport_doesNotGroupScatteredFailures is the guard on the grouping: two unrelated
// dimensions failing on different questions are two findings, not one.
func TestReport_doesNotGroupScatteredFailures(t *testing.T) {
	r := evals.Report{
		Set: "research-rubric", StartedAt: "2026-12-09T00:00:00Z",
		Comparison: &evals.Comparison{Baselines: []evals.BaselineResult{{
			Baseline: evals.BaselineResearch,
			Answers: []evals.Answer{
				sourcingAnswer("q1", evals.DimFaithfulness),
				sourcingAnswer("q2", evals.DimCompleteness),
			},
		}}},
	}
	r.Finish()

	if got := r.SourcingCollapse(); got != 0 {
		t.Fatalf("reported %d sourcing collapses for two unrelated failures", got)
	}
}

// TestReport_countsOneCollapsePerAnswer checks the count is answers, not verdicts, so a
// six-dimension failure counts once.
func TestReport_countsOneCollapsePerAnswer(t *testing.T) {
	r := evals.Report{
		Set: "research-rubric", StartedAt: "2026-12-09T00:00:00Z",
		Comparison: &evals.Comparison{Baselines: []evals.BaselineResult{{
			Baseline: evals.BaselineResearch,
			Answers: []evals.Answer{sourcingAnswer("r04",
				evals.DimFaithfulness, evals.DimCitationPrecision, evals.DimAttributionCorrectness,
				evals.DimProvenanceCompleteness, evals.DimSectionFidelity, evals.DimCitationScholarship,
			)},
		}}},
	}
	r.Finish()

	if got := r.SourcingCollapse(); got != 1 {
		t.Fatalf("SourcingCollapse = %d, want 1 for one answer", got)
	}
}
