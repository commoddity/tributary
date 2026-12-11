package research

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

// TestTheScopeSwitchReachesTheDraftedPlan is the wiring between the reader's switch and
// the search the harvest runs.
//
// The switch travels on the job, because the plan is drafted here in a worker and a
// follow-up has no checkpoint where it could otherwise be set. If planStep dropped it,
// the card would promise a closed set while the harvest searched the whole corpus —
// which is exactly the class of disagreement this feature was fixing.
func TestTheScopeSwitchReachesTheDraftedPlan(t *testing.T) {
	for _, focusOnly := range []bool{true, false} {
		raw, err := json.Marshal(samplePlan())
		if err != nil {
			t.Fatal(err)
		}
		svc := &Service{
			Engine:      engine(newMem(), nil),
			Model:       &scriptModel{texts: []string{string(raw)}},
			Loader:      prompts.Loader{},
			MethodNames: []string{"literature-review"},
			Facets:      search.Facets{},
		}
		job := store.ResearchJob{
			ID: uuid.New(), Owner: "owner", Question: "q", State: string(Planning),
			Method: "literature-review", FocusOnly: focusOnly,
		}
		result, err := svc.planStep(context.Background(), job)
		if err != nil {
			t.Fatalf("planStep: %v", err)
		}
		var plan Plan
		if err := json.Unmarshal(result.Plan, &plan); err != nil {
			t.Fatal(err)
		}
		if plan.FocusOnly != focusOnly {
			t.Fatalf("stored plan focus_only = %v, want %v", plan.FocusOnly, focusOnly)
		}
		// The plan the harvest will read has to be a plan the validator accepts, or the
		// switch would fail as "invalid plan" rather than doing what it says.
		if err := Validate(plan, svc.MethodNames); err != nil {
			t.Fatalf("stored plan is invalid: %v", err)
		}
	}
}
