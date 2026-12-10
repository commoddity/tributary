package evals_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
)

// TestJudgeAnswerWith_countsCitationMechanics is the regression for a dimension
// that could not fail.
//
// Mechanics is counted from the prose rather than asked of the judge, and the only
// place that ran the count was Run, which generates an answer. Every answer that
// arrives already written — every control, every research report, which is the
// primary arm — went through JudgeAnswerWith with an empty Attribution map, so both
// counts were zero and the dimension passed. Measured on label `baseline`: 307 of 312
// results passed citation mechanics and none failed, including the controls built to
// move a citation to the wrong work.
func TestJudgeAnswerWith_countsCitationMechanics(t *testing.T) {
	r := controlJudgeRunner(t, model.FakeStep{
		Text: neutralJudgeReply(t), Provider: "fake", Model: "m",
	})
	got := r.JudgeAnswerWith(t.Context(), neutralQuestion(), evals.Answer{
		QuestionID: "q-neutral",
		// A marker opens a sentence, and "the passages" stands in for a named work.
		Text: "[1] shows the movement in the accounts here. " +
			"The passages establish that the change was slow.",
		Passages: []evals.Passage{{Number: 1, Title: "A", Text: "A passage."}},
	}, evals.JudgeOptions{ReadingDimensions: []evals.Dimension{evals.DimFaithfulness}})
	if got.Err != "" {
		t.Fatalf("answer error: %s", got.Err)
	}
	verdict, ok := mechanicsVerdict(got.Judgement)
	if !ok {
		t.Fatalf("no citation-mechanics verdict: %+v", got.Judgement.Verdicts)
	}
	if verdict.Pass {
		t.Fatalf("a marker-led sentence and a vague subject passed citation mechanics: %s", verdict.Note)
	}
	if got.Attribution == nil {
		t.Fatal("the counts behind the verdict were not recorded")
	}
}

// mechanicsVerdict finds the counted dimension in one judgement.
func mechanicsVerdict(j evals.Judgement) (evals.Verdict, bool) {
	for _, v := range j.Verdicts {
		if v.Dimension == evals.DimCitationMechanics {
			return v, true
		}
	}
	return evals.Verdict{}, false
}
