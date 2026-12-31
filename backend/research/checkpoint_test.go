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

func TestPostHarvestCheckpointTransitions(t *testing.T) {
	caps := DefaultReviewCaps()
	if err := AllowedWithCheckpoint("literature-review", Harvesting, AwaitingReview, 0, false, caps, store.CheckpointPostHarvest); err != nil {
		t.Fatalf("harvest to post-harvest review refused: %v", err)
	}
	if err := AllowedWithCheckpoint("literature-review", Harvesting, AwaitingReview, 0, false, caps, ""); err == nil {
		t.Fatal("harvest to review allowed without the checkpoint marker")
	}
	if err := AllowedWithCheckpoint("literature-review", AwaitingReview, Writing, 0, false, caps, store.CheckpointPostHarvest); err != nil {
		t.Fatalf("post-harvest review to writing refused: %v", err)
	}
	if err := AllowedWithCheckpoint("literature-review", AwaitingReview, Writing, 0, false, caps, ""); err == nil {
		t.Fatal("plan approval jumped straight to writing")
	}
	if err := AllowedWithCheckpoint("literature-review", AwaitingReview, Harvesting, 0, false, caps, store.CheckpointPostHarvest); err == nil {
		t.Fatal("post-harvest review re-entered harvest")
	}
}

func TestPostHarvestCheckpointPausesHarvestBeforeWriting(t *testing.T) {
	retriever := &fakeRetriever{hits: []search.Hit{
		{ChunkIDs: []int64{7}, DocumentID: 1, Title: "River Notes", Passage: "The river rises in spring and falls in autumn."},
	}}
	mem := newEvidenceMem()
	raw, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	svc := &Service{
		PostHarvestCheckpoint: true,
		Harvest: HarvestDeps{
			Retriever: retriever,
			Model: &scriptModel{texts: []string{
				`[7]`,
				`[{"chunk_id":7,"quote":"rises in spring","note":"the seasonal claim"}]`,
			}},
			Loader: prompts.Loader{},
			Store:  mem,
			Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
		},
	}
	job := store.ResearchJob{ID: uuidMust(t), Question: "q", Method: "literature-review", Plan: raw}
	step, err := svc.harvestStep(context.Background(), job)
	if err != nil {
		t.Fatalf("harvestStep: %v", err)
	}
	if step.Next != AwaitingReview || step.Checkpoint != store.CheckpointPostHarvest {
		t.Fatalf("step Next=%s Checkpoint=%q, want awaiting_review/post_harvest", step.Next, step.Checkpoint)
	}
	paused := job
	paused.Checkpoint = store.CheckpointPostHarvest
	coverage := svc.coverageFor(context.Background(), paused)
	if coverage == nil {
		t.Fatal("no coverage built at the post-harvest pause")
	}
	if coverage.Evidence != 1 {
		t.Fatalf("coverage evidence = %d, want 1", coverage.Evidence)
	}
	if len(coverage.SubQuestions) != 3 {
		t.Fatalf("coverage sub-questions = %d, want 3", len(coverage.SubQuestions))
	}
	first := coverage.SubQuestions[0]
	if !first.Answered || first.Evidence != 1 {
		t.Fatalf("first sub-question coverage %+v", first)
	}
	if len(first.Quotes) == 0 || first.Quotes[0] != "rises in spring" {
		t.Fatalf("kept quote missing: %+v", first.Quotes)
	}
	if len(first.Notes) == 0 || first.Notes[0] != "the seasonal claim" {
		t.Fatalf("harvest note missing: %+v", first.Notes)
	}
	if first.Titles[0] != "River Notes" {
		t.Fatalf("passage title missing: %+v", first.Titles)
	}
	unanswered := 0
	for _, sub := range coverage.SubQuestions[1:] {
		if sub.Unanswered && !sub.Answered {
			unanswered++
		}
	}
	if unanswered != 2 {
		t.Fatalf("unanswered sub-questions = %d, want 2", unanswered)
	}
}

func TestPostHarvestCheckpointOffWritesImmediately(t *testing.T) {
	retriever := &fakeRetriever{hits: []search.Hit{
		{ChunkIDs: []int64{7}, DocumentID: 1, Title: "River Notes", Passage: "The river rises in spring."},
	}}
	svc := &Service{
		Harvest: HarvestDeps{
			Retriever: retriever,
			Model:     &scriptModel{texts: []string{`[7]`, `[{"chunk_id":7,"quote":"rises in spring","note":"n"}]`}},
			Loader:    prompts.Loader{},
			Store:     newEvidenceMem(),
			Config:    HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
		},
	}
	raw, _ := json.Marshal(samplePlan())
	step, err := svc.harvestStep(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q", Method: "literature-review", Plan: raw})
	if err != nil {
		t.Fatalf("harvestStep: %v", err)
	}
	if step.Next != Writing || step.Checkpoint != "" {
		t.Fatalf("step Next=%s Checkpoint=%q, want writing with no checkpoint", step.Next, step.Checkpoint)
	}
}

func TestPostHarvestCheckpointSkipsFollowUpAndSimpleRetrieval(t *testing.T) {
	svc := &Service{PostHarvestCheckpoint: true}
	if svc.postHarvestPauses(store.ResearchJob{Method: "literature-review", FollowUpOf: uuid.New()}) {
		t.Fatal("a follow-up entered the post-harvest checkpoint")
	}
	if svc.postHarvestPauses(store.ResearchJob{Method: simpleRetrievalMethod}) {
		t.Fatal("simple retrieval entered the post-harvest checkpoint")
	}
	if !svc.postHarvestPauses(store.ResearchJob{Method: "literature-review"}) {
		t.Fatal("a first-question literature review skipped the post-harvest checkpoint")
	}
}

func TestEnginePostHarvestPauseAndApproveWrites(t *testing.T) {
	mem := newMem()
	eng := engine(mem, nil)
	eng.Steps = map[State]Step{
		Planning: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: AwaitingReview}, nil
		},
		Harvesting: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: AwaitingReview, Checkpoint: store.CheckpointPostHarvest, EvidenceDelta: 1}, nil
		},
		Writing: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: Reviewing}, nil
		},
	}
	job := mustCreate(t, eng, "q")
	mustRun(t, eng, "w")
	if err := eng.Approve(context.Background(), job.ID, "reader"); err != nil {
		t.Fatal(err)
	}
	mustRun(t, eng, "w")
	mustState(t, mem, job.ID, AwaitingReview)
	if mem.jobs[job.ID].Checkpoint != store.CheckpointPostHarvest {
		t.Fatalf("checkpoint = %q, want post_harvest", mem.jobs[job.ID].Checkpoint)
	}
	if err := eng.Approve(context.Background(), job.ID, "reader"); err != nil {
		t.Fatal(err)
	}
	if mem.jobs[job.ID].State != string(Writing) {
		t.Fatalf("approving the post-harvest pause went to %s, want writing", mem.jobs[job.ID].State)
	}
	if mem.jobs[job.ID].Checkpoint != "" {
		t.Fatalf("checkpoint not cleared after post-harvest approval: %q", mem.jobs[job.ID].Checkpoint)
	}
	mustRun(t, eng, "w")
	mustState(t, mem, job.ID, Reviewing)
}
