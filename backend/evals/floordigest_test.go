package evals_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// TestFloorCheck_callsRewrittenControlsDrift is the regression for a floor that could not
// see its own controls change.
//
// The floor records the judge model and every prompt version. None of those move when a
// transform is rewritten in Go: `strip_causal` moved from a connective rule to a
// structural one and every version still matched, so `floor check` reported the figures
// as met while the defects they measured had been replaced. A comparison across that
// change measures the control as well as the judge.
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
		Label:      "after",
		Judge:      evals.JudgeRecord{Provider: "fake", Model: "m", PromptVersions: map[string]string{"eval_judge.prompt": "v10"}},
		Validation: nil,
		// The same prompts, different control text.
		ControlsDigest: evals.ControlSetDigest(rebuilt),
	})
	if report.Drift == "" {
		t.Fatal("a rewrite underneath unchanged prompt versions was not called drift")
	}
}
