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
		if err := Validate(plan, svc.MethodNames); err != nil {
			t.Fatalf("stored plan is invalid: %v", err)
		}
	}
}
