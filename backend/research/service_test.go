package research

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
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

func TestStartCancelsAnInvalidPlanSoWorkersCannotClaimIt(t *testing.T) {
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
	if view.State != string(Cancelled) {
		t.Fatalf("state %s, want cancelled so no worker claims the abandoned job", view.State)
	}
	mem.mu.Lock()
	defer mem.mu.Unlock()
	for id, job := range mem.jobs {
		if job.State != string(Cancelled) {
			t.Fatalf("job %s state = %q, want cancelled", id, job.State)
		}
	}
}

func TestStartRefusesWhenTheSubjectHasNoKey(t *testing.T) {
	mem := newMem()
	mdl := &scriptModel{err: model.ErrSubjectKeyMissing}
	svc := &Service{
		Engine:      engine(mem, nil),
		Model:       mdl,
		Loader:      prompts.Loader{},
		MethodNames: []string{"literature-review"},
	}
	view, err := svc.Start(context.Background(), "owner", nil, false, "How did the term change?", "literature-review")
	if !errors.Is(err, model.ErrSubjectKeyMissing) {
		t.Fatalf("err = %v, want ErrSubjectKeyMissing", err)
	}
	if view.State != "" {
		t.Fatalf("view %+v, want no view", view)
	}
	if mdl.calls != 1 {
		t.Fatalf("planner called %d times, want 1 (no retry on a missing key)", mdl.calls)
	}
	mem.mu.Lock()
	defer mem.mu.Unlock()
	if len(mem.jobs) == 0 {
		t.Fatal("expected the job row to exist for the cancel check")
	}
	for id, job := range mem.jobs {
		if job.State != string(Cancelled) {
			t.Fatalf("job %s state = %q, want cancelled after a keyless start", id, job.State)
		}
	}
}
