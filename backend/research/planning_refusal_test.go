package research

import (
	"encoding/json"
	"testing"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
)

func TestAPlanningRefusalCompletesWithoutPlanInvalid(t *testing.T) {
	primary := &scriptModel{err: model.ErrRefused}
	good, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	fallback := &scriptModel{texts: []string{string(good)}}
	chain := &model.Chain{
		Chat: []model.Hop{
			{Provider: "deepseek", Model: "flash", Caller: hopModel{inner: primary}},
			{Provider: "openuncensored", Model: "glm-5.3-flash-uncensored", Caller: hopModel{inner: fallback}},
		},
		Utility: []model.Hop{
			{Provider: "deepseek", Model: "flash", Caller: hopModel{inner: primary}},
			{Provider: "openuncensored", Model: "glm-5.3-flash-uncensored", Caller: hopModel{inner: fallback}},
		},
		Refusal: &model.RefusalDetector{},
	}
	mem := newMem()
	svc := &Service{
		Engine:      engine(mem, nil),
		Model:       chain,
		Loader:      prompts.Loader{},
		MethodNames: []string{"literature-review"},
	}

	view, err := svc.Start(t.Context(), "owner", nil, false,
		"How did the term change across the two works?", "literature-review")
	if err != nil {
		t.Fatalf("a planning refusal surfaced as an error: %v", err)
	}
	if view.State != string(AwaitingReview) {
		t.Fatalf("state = %q, want awaiting_review: the refusal must fail over, not end the job", view.State)
	}
	if primary.calls == 0 {
		t.Fatal("the primary was never tried, so the refusal path was not exercised")
	}
	if fallback.calls == 0 {
		t.Fatal("the refusal hop was never called, so nothing failed over")
	}
	job, err := mem.Get(t.Context(), view.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(job.Plan) == 0 {
		t.Fatal("the job holds no plan, so the fallback answer was not stored")
	}
	if !job.FallbackPinned {
		t.Fatal("the job was not pinned to the refusal hop after the refusal")
	}
}
