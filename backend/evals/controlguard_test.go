package evals_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
)

// TestGenerateControls_rejectsAGloss is the regression for a control that could not fire.
//
// `colloquial_sense` asks the rewriter to make a technical term carry its everyday
// meaning. A rewrite that instead defines the term beside itself — "an apparatus,
// meaning a piece of equipment, of power" — keeps the specialised word, so SA-F1 ("a term
// used in its everyday meaning where the cited work uses it in a specialised sense")
// cannot fire. Measured on one generation: seven of fourteen such controls were glosses,
// and the operator rejected four of five for exactly that reason.
func TestGenerateControls_rejectsAGloss(t *testing.T) {
	a := neutralAnswer()
	gloss := rewriteReply(t, a, func(s string) string {
		return strings.Replace(s, "reform", "reform, meaning a change", 1)
	}, "reform")
	var steps []model.FakeStep
	for i := 0; i < 4; i++ { // every attempt glosses
		steps = append(steps, model.FakeStep{Text: gloss, Provider: "fake", Model: "m"})
	}
	r := controlRunner(t, steps...)
	controls, _, err := r.GenerateControls(t.Context(), neutralQuestion(), a, "r.json",
		[]string{evals.TransformColloquialSense})
	if err != nil {
		t.Fatalf("GenerateControls: %v", err)
	}
	if controls[0].Answer != nil {
		t.Fatal("a rewrite that defined the term instead of shifting its sense was accepted")
	}
	if !strings.Contains(controls[0].SkippedReason, "glossed") {
		t.Fatalf("skip reason = %q, want a gloss", controls[0].SkippedReason)
	}
}

// TestWriteControlSet_blanksAConfirmationForRegeneratedText is the other half of keeping a
// review: carrying an answer forward is only right for text the person actually read.
//
// Regenerating one transform with a new brief replaces its controls. A "yes" written about
// the old text describes prose that no longer exists, so it starts blank rather than
// silently vouching for a rewrite nobody reviewed.
func TestWriteControlSet_blanksAConfirmationForRegeneratedText(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "controls")
	a := neutralAnswer()
	old, err := evals.CloneAnswer(a)
	if err != nil {
		t.Fatalf("clone: %v", err)
	}
	old.Text = "the text a person reviewed"
	first := evals.ControlSet{
		Questions: []evals.Question{neutralQuestion()},
		Originals: []evals.Answer{a},
		Items: []evals.Control{{
			ID: "q-neutral/label_only", QuestionID: "q-neutral", Transform: evals.TransformLabelOnly,
			Kind: evals.ControlNeedsConfirmation, GeneratorVersion: "v1",
			Targets: []evals.Dimension{evals.DimAnalyticDepth}, Answer: &old,
		}},
	}
	if err := evals.WriteControlSet(dir, first); err != nil {
		t.Fatalf("first write: %v", err)
	}
	doc := "controls:\n  q-neutral/label_only: \"yes\"\n"
	if err := os.WriteFile(filepath.Join(dir, evals.ConfirmationsFile), []byte(doc), 0o644); err != nil {
		t.Fatalf("write confirmations: %v", err)
	}

	// The same id, a different rewrite: this is what bumping the generator version does.
	fresh, err := evals.CloneAnswer(a)
	if err != nil {
		t.Fatalf("clone: %v", err)
	}
	fresh.Text = "different text nobody reviewed"
	second := evals.ControlSet{
		Questions: []evals.Question{neutralQuestion()},
		Originals: []evals.Answer{a},
		Items: []evals.Control{{
			ID: "q-neutral/label_only", QuestionID: "q-neutral", Transform: evals.TransformLabelOnly,
			Kind: evals.ControlNeedsConfirmation, GeneratorVersion: "v2",
			Targets: []evals.Dimension{evals.DimAnalyticDepth}, Answer: &fresh,
		}},
	}
	if err := evals.WriteControlSet(dir, second); err != nil {
		t.Fatalf("second write: %v", err)
	}
	got, err := evals.ReadConfirmations(dir)
	if err != nil {
		t.Fatalf("ReadConfirmations: %v", err)
	}
	if got["q-neutral/label_only"] != "" {
		t.Fatalf("a review of different text was carried onto the new control: %q",
			got["q-neutral/label_only"])
	}
}
