//go:build integration

package store

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

// TestFinishedJobReleasesItsReservation covers a leak that made a real system
// unusable: a job reserved its budget when created and the reservation was only
// deleted on cancel, never on completion. Every finished job therefore held its
// own budget against the monthly cap forever — twenty-five awaiting-review jobs
// and eleven done ones held $23 against a $20 cap, and no later request could be
// created. The spend was also already recorded in usage_events, so the same
// money counted twice.
func TestFinishedJobReleasesItsReservation(t *testing.T) {
	st := testStore
	ctx := context.Background()
	restore := allowUsage(t, st)
	defer restore()
	owner := "usage-release-" + uuid.NewString()

	job, err := st.CreateResearchJob(ctx, owner, "q", "literature-review", uuid.Nil, nil, 0.10, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	// The reservation exists while the job has not finished.
	if n := reservationCount(t, st, job.RequestID); n != 1 {
		t.Fatalf("reservations after create = %d, want 1", n)
	}

	// Claim it, as the engine does before running a step: FinishResearchJob
	// guards on the lease, so finishing an unclaimed job is correctly a no-op.
	if _, ok, err := st.ClaimResearchJobByID(ctx, job.ID, "w", time.Minute); err != nil || !ok {
		t.Fatalf("claim: ok=%v err=%v", ok, err)
	}

	// Finish it with a real spend.
	if err := st.FinishResearchJob(ctx, "w", job.ID, "planning", ResearchFinish{
		Next: "awaiting_review", SpendUSD: 0.04, SpendDelta: 0.04, Actor: "w", Reason: "", Error: "",
	}); err != nil {
		t.Fatal(err)
	}

	// The reservation must be gone, and the spend recorded exactly once.
	if n := reservationCount(t, st, job.RequestID); n != 0 {
		t.Fatalf("reservations after finish = %d, want 0: the job holds headroom it no longer needs", n)
	}
	var events int
	if err := st.pool.QueryRow(ctx,
		"select count(*) from usage_events where kind = 'research' and job_id = $1",
		job.ID).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if events != 1 {
		t.Fatalf("usage events = %d, want the spend recorded once", events)
	}
}

func reservationCount(t *testing.T, st *Store, requestID uuid.UUID) int {
	t.Helper()
	var n int
	if err := st.pool.QueryRow(context.Background(),
		"select count(*) from usage_reservations where request_id = $1", requestID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// allowUsage raises the limits so a test can create a job, and restores them.
func allowUsage(t *testing.T, st *Store) func() {
	t.Helper()
	prev, err := st.Settings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SaveSettings(context.Background(), UsageSettings{
		DailyQuick: prev.DailyQuick, DailyResearch: 1000, MonthlyCapUSD: 50,
	}); err != nil {
		t.Fatal(err)
	}
	return func() { _ = st.SaveSettings(context.Background(), prev) }
}
