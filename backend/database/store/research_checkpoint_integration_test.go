//go:build integration

package store

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestFinishingAStepPersistsTheCheckpoint(t *testing.T) {
	ctx := context.Background()
	st := testStore
	owner := "checkpoint-" + uuid.NewString()

	job, err := st.CreateResearchJob(ctx, owner, "q", "literature-review", uuid.Nil, nil, 0.50, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := st.ClaimResearchJobByID(ctx, job.ID, "w", time.Minute); err != nil || !ok {
		t.Fatalf("claim: ok=%v err=%v", ok, err)
	}
	if err := st.FinishResearchJob(ctx, "w", job.ID, "planning", ResearchFinish{
		Next: "awaiting_review", Actor: "w", Checkpoint: CheckpointPostHarvest,
	}); err != nil {
		t.Fatalf("finish: %v", err)
	}

	got, err := st.GetResearchJob(ctx, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Checkpoint != CheckpointPostHarvest {
		t.Fatalf("checkpoint = %q, want %q: the step wrote the pause but the column stayed empty",
			got.Checkpoint, CheckpointPostHarvest)
	}
}
