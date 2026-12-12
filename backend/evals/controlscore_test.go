package evals_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

func TestScoreCodeDimensions_costsNothingAndValidatesMechanics(t *testing.T) {
	a := neutralAnswer()
	set := evals.ControlSet{
		Questions: []evals.Question{neutralQuestion()},
		Originals: []evals.Answer{a},
	}
	for i := 0; i < evals.ValidationMinControls; i++ {
		broken, err := evals.CloneAnswer(a)
		if err != nil {
			t.Fatalf("clone: %v", err)
		}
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
	if s := found.Sensitivity[0]; s.Controls != evals.ValidationMinControls || s.Detected != s.Controls {
		t.Fatalf("sensitivity = %+v, want every control detected", s)
	}
}
