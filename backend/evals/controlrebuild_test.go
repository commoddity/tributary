package evals_test

import (
	"path/filepath"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

func TestWriteControlSet_replacesCodeOutputOnRebuild(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "controls")
	a := neutralAnswer()
	old, err := evals.CloneAnswer(a)
	if err != nil {
		t.Fatalf("clone: %v", err)
	}
	old.Text = "the text the old transform produced"
	first := evals.ControlSet{
		Questions: []evals.Question{neutralQuestion()},
		Originals: []evals.Answer{a},
		Items: []evals.Control{{
			ID: "q-neutral/strip_causal", QuestionID: "q-neutral", Transform: evals.TransformStripCausal,
			Kind:    evals.ControlNeedsConfirmation,
			Targets: []evals.Dimension{evals.DimAnalyticDepth}, Answer: &old,
		}},
	}
	if err := evals.WriteControlSet(dir, first); err != nil {
		t.Fatalf("first write: %v", err)
	}

	fresh, err := evals.CloneAnswer(a)
	if err != nil {
		t.Fatalf("clone: %v", err)
	}
	fresh.Text = "the text the new transform produced"
	second := evals.ControlSet{
		Questions: []evals.Question{neutralQuestion()},
		Originals: []evals.Answer{a},
		Items: []evals.Control{{
			ID: "q-neutral/strip_causal", QuestionID: "q-neutral", Transform: evals.TransformStripCausal,
			Kind:    evals.ControlNeedsConfirmation,
			Targets: []evals.Dimension{evals.DimAnalyticDepth}, Answer: &fresh,
		}},
	}
	if err := evals.WriteControlSet(dir, second); err != nil {
		t.Fatalf("second write: %v", err)
	}
	back, err := evals.ReadControlSet(dir)
	if err != nil {
		t.Fatalf("ReadControlSet: %v", err)
	}
	if len(back.Items) != 1 || back.Items[0].Answer == nil {
		t.Fatalf("items = %d", len(back.Items))
	}
	if back.Items[0].Answer.Text == "the text the old transform produced" {
		t.Fatal("a rewrite of a code transform was discarded, so its confirmations " +
			"now describe text that no longer exists")
	}
}
