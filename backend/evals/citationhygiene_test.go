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

func TestApplyCitationHygiene_failsReusedCitationAcrossDistinctClaims(t *testing.T) {
	j := hygieneJudgement()
	evals.ApplyCitationHygiene(&j, "The river rises in spring [1]. The river falls in autumn [1].")
	got := map[evals.Dimension]evals.Verdict{}
	for _, v := range j.Verdicts {
		got[v.Dimension] = v
	}
	if got[evals.DimCitationPrecision].Pass {
		t.Fatal("citation_precision passed when one citation was reused across distinct claims")
	}
	if !got[evals.DimFaithfulness].Pass {
		t.Fatal("faithfulness was downgraded for citation reuse alone")
	}
}

func TestApplyCitationHygiene_keepsOneClaimCitedTwice(t *testing.T) {
	j := hygieneJudgement()
	evals.ApplyCitationHygiene(&j, "The river rises in spring [1][1].")
	for _, v := range j.Verdicts {
		if !v.Pass {
			t.Fatalf("%s was downgraded for a repeated marker on one claim", v.Dimension)
		}
	}
}

func TestApplyCitationHygiene_keepsTwoCitationsOnTwoClaims(t *testing.T) {
	j := hygieneJudgement()
	evals.ApplyCitationHygiene(&j, "The river rises in spring [1]. The river falls in autumn [2].")
	for _, v := range j.Verdicts {
		if !v.Pass {
			t.Fatalf("%s was downgraded for distinct citations", v.Dimension)
		}
	}
}
