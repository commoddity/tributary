package evals_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

func hygieneJudgement() evals.Judgement {
	q := evals.Question{
		Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch,
	}
	j := evals.Judgement{}
	for _, d := range evals.ApplicableDimensions(q) {
		j.Verdicts = append(j.Verdicts, evals.Verdict{Dimension: d, Pass: true, Note: "looks fine"})
	}
	return j
}

func TestApplyCitationHygiene_failsUncitedAnswer(t *testing.T) {
	j := hygieneJudgement()
	evals.ApplyCitationHygiene(&j, "A fluent answer with no markers at all.")
	got := map[evals.Dimension]bool{}
	for _, v := range j.Verdicts {
		got[v.Dimension] = v.Pass
	}
	if got[evals.DimFaithfulness] {
		t.Fatal("faithfulness passed with no citation in the answer")
	}
	if got[evals.DimCitationPrecision] {
		t.Fatal("citation_precision passed with no citation in the answer")
	}
}

func TestApplyCitationHygiene_keepsCitedAnswer(t *testing.T) {
	j := hygieneJudgement()
	evals.ApplyCitationHygiene(&j, "A fluent answer that cites [1] properly.")
	for _, v := range j.Verdicts {
		if !v.Pass {
			t.Fatalf("%s was downgraded on a cited answer", v.Dimension)
		}
	}
}
