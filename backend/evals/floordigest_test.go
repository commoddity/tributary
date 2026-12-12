package evals_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

func TestFloorCheck_callsRewrittenControlsDrift(t *testing.T) {
	a := neutralAnswer()
	broken, err := evals.CloneAnswer(a)
	if err != nil {
		t.Fatalf("clone: %v", err)
	}
	older := evals.ControlSet{
		Questions: []evals.Question{neutralQuestion()},
		Originals: []evals.Answer{a},
		Items: []evals.Control{{
			ID: "q-neutral/strip_causal", QuestionID: "q-neutral", Transform: evals.TransformStripCausal,
			Kind: evals.ControlNeedsConfirmation, Answer: &broken,
		}},
	}
	newer, err := evals.CloneAnswer(a)
	if err != nil {
		t.Fatalf("clone: %v", err)
	}
	newer.Text = "a different broken copy"
	rebuilt := evals.ControlSet{
		Questions: []evals.Question{neutralQuestion()},
		Originals: []evals.Answer{a},
		Items: []evals.Control{{
			ID: "q-neutral/strip_causal", QuestionID: "q-neutral", Transform: evals.TransformStripCausal,
			Kind: evals.ControlNeedsConfirmation, Answer: &newer,
		}},
	}
	if evals.ControlSetDigest(older) == evals.ControlSetDigest(rebuilt) {
		t.Fatal("two different control texts produced the same digest")
	}

	floor := evals.Floor{
		Version: 1,
		Instrument: evals.FloorInstrumentRecord{
			JudgeProvider: "fake", JudgeModel: "m",
			PromptVersions: map[string]string{"eval_judge.prompt": "v10"},
			ControlsDigest: evals.ControlSetDigest(older),
		},
	}
	report := floor.Check(evals.FloorCheckRequest{
		Label:          "after",
		Judge:          evals.JudgeRecord{Provider: "fake", Model: "m", PromptVersions: map[string]string{"eval_judge.prompt": "v10"}},
		Validation:     nil,
		ControlsDigest: evals.ControlSetDigest(rebuilt),
	})
	if report.Drift == "" {
		t.Fatal("a rewrite underneath unchanged prompt versions was not called drift")
	}
}
