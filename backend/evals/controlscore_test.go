package evals_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// TestScoreCodeDimensions_costsNothingAndValidatesMechanics pins the property that
// makes the fourth rubric affordable: citation mechanics is counted, not judged, so a
// label for it needs no model call and no money.
//
// Before this, the dimension could only be scored as a side effect of a paid run, and
// no control targeted it, so it read `14/14 pass, saturated` on every stored label.
func TestScoreCodeDimensions_costsNothingAndValidatesMechanics(t *testing.T) {
	a := neutralAnswer()
	set := evals.ControlSet{
		Questions: []evals.Question{neutralQuestion()},
		Originals: []evals.Answer{a},
	}
	// Five controls, because ValidationMinControls refuses a smaller set: one caught
	// control cannot tell "catches most" from "caught one by luck".
	for i := 0; i < evals.ValidationMinControls; i++ {
		broken, err := evals.CloneAnswer(a)
		if err != nil {
			t.Fatalf("clone: %v", err)
		}
		// One marker opening a sentence, which the count must catch.
		broken.Text = "[1] shows the movement in the accounts here. " +
			"A second sentence long enough to be prose [1]."
		set.Items = append(set.Items, evals.Control{
			ID: "q-neutral/lead_with_marker" + itoa(i), QuestionID: "q-neutral",
			Transform: evals.TransformLeadWithMarker, Kind: evals.ControlByConstruction,
			Targets: []evals.Dimension{evals.DimCitationMechanics},
			Answer:  &broken,
		})
	}
	got, err := evals.ScoreCodeDimensions(set, "code")
	if err != nil {
		t.Fatalf("ScoreCodeDimensions: %v", err)
	}
	if got.CostUSD != 0 {
		t.Fatalf("cost = %v, want zero: the count reads the text", got.CostUSD)
	}
	if got.Reps != evals.CodeScoredReps {
		t.Fatalf("reps = %d, want %d", got.Reps, evals.CodeScoredReps)
	}
	var found *evals.DimensionValidation
	for i := range got.Validation {
		if got.Validation[i].Dimension == evals.DimCitationMechanics {
			found = &got.Validation[i]
		}
	}
	if found == nil {
		t.Fatal("citation mechanics was not scored")
	}
	if !found.Validated() {
		t.Fatalf("citation mechanics is %q, want validated", found.Status)
	}
	// The controls must be detected: a code-scored sensitivity that misses its own
	// control would be the can't-fail defect again.
	if s := found.Sensitivity[0]; s.Controls != evals.ValidationMinControls || s.Detected != s.Controls {
		t.Fatalf("sensitivity = %+v, want every control detected", s)
	}
}
