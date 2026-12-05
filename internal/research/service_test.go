package research

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/commoddity/tributary/internal/prompts"
	"github.com/commoddity/tributary/internal/search"
)

func TestStartStoresAValidPlan(t *testing.T) {
	raw, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	mem := newMem()
	svc := &Service{
		Engine:      engine(mem, nil),
		Model:       &scriptModel{texts: []string{string(raw)}},
		Loader:      prompts.Loader{},
		MethodNames: []string{"literature-review"},
		Facets:      search.Facets{Topics: []search.FacetTopic{{Name: "Rivers"}}},
	}
	view, err := svc.Start(context.Background(), "owner", nil, false, "How did the term change?", "")
	if err != nil {
		t.Fatal(err)
	}
	if view.State != string(AwaitingReview) || view.Method != "literature-review" {
		t.Fatalf("view %+v", view)
	}
	var plan Plan
	if err := json.Unmarshal(view.Plan, &plan); err != nil {
		t.Fatal(err)
	}
	if err := Validate(plan, svc.MethodNames); err != nil {
		t.Fatal(err)
	}
	again, err := svc.Get(context.Background(), "other", view.ID)
	if !errors.Is(err, ErrNotFound) || again.ID == view.ID {
		t.Fatalf("other user got %+v %v", again, err)
	}
}

func TestStartKeepsAnInvalidPlanInPlanning(t *testing.T) {
	mem := newMem()
	svc := &Service{
		Engine:      engine(mem, nil),
		Model:       &scriptModel{texts: []string{"{}", "{}"}},
		Loader:      prompts.Loader{},
		MethodNames: []string{"literature-review"},
	}
	view, err := svc.Start(context.Background(), "owner", nil, false, "How did the term change?", "literature-review")
	if !errors.Is(err, ErrPlanInvalid) {
		t.Fatalf("err = %v", err)
	}
	if view.State != string(Planning) {
		t.Fatalf("state %s", view.State)
	}
}
