package evals

import (
	"strings"
	"testing"
)

// TestJudgeAgreement_unanimousIsTotal checks the happy case: a judge that returns the same
// verdict every time reports perfect agreement, so a stable instrument is not made to look noisy.
func TestJudgeAgreement_unanimousIsTotal(t *testing.T) {
	var a JudgeAgreement
	a.AddVerdict(DimFaithfulness, []bool{true, true, true})
	a.AddVerdict(DimCompleteness, []bool{false, false, false})

	if got := a.Agreement(); got != 1 {
		t.Fatalf("Agreement = %.2f, want 1 for unanimous verdicts", got)
	}
	if a.Unstable != 0 {
		t.Fatalf("Unstable = %d, want 0", a.Unstable)
	}
}

// TestJudgeAgreement_splitIsUnstable is the finding the tool exists for: the same text scored
// differently on a re-run means the judge is not measuring at that granularity.
func TestJudgeAgreement_splitIsUnstable(t *testing.T) {
	var a JudgeAgreement
	a.AddVerdict(DimFaithfulness, []bool{true, false, true})
	a.AddVerdict(DimCompleteness, []bool{true, true, true})

	if a.Verdicts != 2 || a.Unstable != 1 {
		t.Fatalf("verdicts=%d unstable=%d, want 2 and 1", a.Verdicts, a.Unstable)
	}
	if got := a.Agreement(); got != 0.5 {
		t.Fatalf("Agreement = %.2f, want 0.5", got)
	}
	// One vote the other way is all it takes; a 2-1 split is as unstable as 1-2.
	if a.PerDimension[DimFaithfulness] >= 1 {
		t.Error("a split dimension reported as perfectly agreed")
	}
}

// TestJudgeAgreement_needsTwoRuns stops a single judgement being read as agreement: one sample
// has no spread, and reporting 100% for it would claim stability nothing measured.
func TestJudgeAgreement_needsTwoRuns(t *testing.T) {
	var a JudgeAgreement
	a.AddVerdict(DimFaithfulness, []bool{true})
	if a.Verdicts != 0 {
		t.Fatalf("a single run counted %d verdicts", a.Verdicts)
	}
}

// TestRenderJudgeAgreement_statesTheBound checks the document says what the number is for,
// because a noise floor nobody applies is a number nobody uses.
func TestRenderJudgeAgreement_statesTheBound(t *testing.T) {
	var a JudgeAgreement
	a.Label = "research-rubric"
	a.Answers, a.Runs = 3, 3
	a.AddVerdict(DimFaithfulness, []bool{true, true, false})
	a.AddVerdict(DimCompleteness, []bool{true, true, true})

	doc := RenderJudgeAgreement(a)
	for _, want := range []string{"noise floor", "67%", "Faithfulness", "larger than"} {
		if !strings.Contains(doc, want) {
			t.Errorf("the document does not state %q:\n%s", want, doc)
		}
	}
}
