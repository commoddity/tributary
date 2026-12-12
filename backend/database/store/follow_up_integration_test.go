//go:build integration

package store

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

// TestFollowUpOfRoundTrips is the schema claim: a job created as a follow-up reads
// back with its parent, and a first question reads back with none. The column is what
// lets the state machine let a follow-up skip the checkpoint, so a silent NULL would
// send it back through review.
func TestFollowUpOfRoundTrips(t *testing.T) {
	st := testStore
	ctx := context.Background()
	restore := allowUsage(t, st)
	defer restore()
	owner := "follow-up-" + uuid.NewString()
	t.Cleanup(func() {
		_, _ = st.ExecForTest(context.Background(), "DELETE FROM usage_reservations WHERE subject = $1", owner)
		_, _ = st.ExecForTest(context.Background(), "DELETE FROM usage_events WHERE subject = $1", owner)
		_, _ = st.ExecForTest(context.Background(), "DELETE FROM research_jobs WHERE owner_subject = $1", owner)
	})

	parent, err := st.CreateResearchJob(ctx, owner, "the first question", "compare-sources", uuid.Nil, nil, 0.1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if parent.FollowUpOf != uuid.Nil || len(parent.FocusWorks) != 0 {
		t.Fatalf("a first question carried a parent: %+v", parent)
	}

	child, err := st.CreateResearchJob(ctx, owner, "widen this", "compare-sources", parent.ID,
		[]string{"A Work The Reader Pinned"}, 0.1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if child.FollowUpOf != parent.ID {
		t.Fatalf("follow_up_of = %s, want %s", child.FollowUpOf, parent.ID)
	}
	if len(child.FocusWorks) != 1 || child.FocusWorks[0] != "A Work The Reader Pinned" {
		t.Fatalf("focus works = %v", child.FocusWorks)
	}

	// The same values through a fresh read, which is the path a reloaded job takes.
	got, err := st.GetResearchJob(ctx, child.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.FollowUpOf != parent.ID {
		t.Fatalf("reload follow_up_of = %s, want %s", got.FollowUpOf, parent.ID)
	}
	if len(got.FocusWorks) != 1 || got.FocusWorks[0] != "A Work The Reader Pinned" {
		t.Fatalf("reload focus works = %v", got.FocusWorks)
	}

	// And through a claim, which is the path the planner sees.
	if _, ok, err := st.ClaimResearchJobByID(ctx, child.ID, "seed", 30*time.Second); err != nil || !ok {
		t.Fatalf("claim ok=%v err=%v", ok, err)
	}
	claimed, err := st.GetResearchJob(ctx, child.ID)
	if err != nil {
		t.Fatal(err)
	}
	if claimed.FollowUpOf != parent.ID {
		t.Fatalf("claimed follow_up_of = %s, want %s", claimed.FollowUpOf, parent.ID)
	}
}
