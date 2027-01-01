package evals_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

func dialecticalJudgement() evals.Judgement {
	return evals.Judgement{Verdicts: []evals.Verdict{
		{Dimension: evals.DimDialecticalStructure, Pass: true, Level: 3, Note: "relations present"},
	}}
}

func TestApplyStackingCheck_failsSourceStackedReport(t *testing.T) {
	j := dialecticalJudgement()
	a := evals.Answer{
		Text: "Work A says the reform was gradual [1]. Work B says the reform was sudden [2].",
		Passages: []evals.Passage{
			{Number: 1, DocumentID: 10}, {Number: 2, DocumentID: 20},
		},
	}
	evals.ApplyStackingCheck(&j, a)
	if j.Verdicts[0].Pass || j.Verdicts[0].Level != 1 {
		t.Fatalf("stacked report passed: pass=%v level=%d", j.Verdicts[0].Pass, j.Verdicts[0].Level)
	}
}

func TestApplyStackingCheck_keepsCrossWorkReport(t *testing.T) {
	j := dialecticalJudgement()
	a := evals.Answer{
		Text: "Work A and Work B disagree about the reform [1][2].",
		Passages: []evals.Passage{
			{Number: 1, DocumentID: 10}, {Number: 2, DocumentID: 20},
		},
	}
	evals.ApplyStackingCheck(&j, a)
	if !j.Verdicts[0].Pass {
		t.Fatal("a cross-work report was failed")
	}
}

func TestApplyStackingCheck_headingBoundaryDoesNotJoinMarkers(t *testing.T) {
	j := dialecticalJudgement()
	a := evals.Answer{
		Text: "Section one closes with a claim [1].\n\n## Section two\n\nSection two opens with a claim [2].",
		Passages: []evals.Passage{
			{Number: 1, DocumentID: 10}, {Number: 2, DocumentID: 20},
		},
	}
	evals.ApplyStackingCheck(&j, a)
	if j.Verdicts[0].Pass {
		t.Fatal("a heading join between two single-marker sections cleared the stacking check")
	}
}

func TestApplyStackingCheck_singlePassageIsExempt(t *testing.T) {
	j := dialecticalJudgement()
	a := evals.Answer{
		Text: "Work A says the reform was gradual [1].",
		Passages: []evals.Passage{
			{Number: 1, DocumentID: 10},
		},
	}
	evals.ApplyStackingCheck(&j, a)
	if !j.Verdicts[0].Pass {
		t.Fatal("a single-passage report should not be checked for cross-work relations")
	}
}
