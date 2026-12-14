//go:build integration

package store

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPlanSpendReachesTheLedger(t *testing.T) {
	st := testStore
	ctx := context.Background()
	restore := allowUsage(t, st)
	defer restore()
	owner := "plan-spend-" + uuid.NewString()

	job, err := st.CreateResearchJob(ctx, owner, "q", "literature-review", uuid.Nil, nil, 0.10, time.Now())
	if err != nil {
		t.Fatal(err)
	}

	if err := st.RecordPlanSpend(ctx, owner, job.ID, []UsageRecord{
		{Provider: "p", Model: "m", CostUSD: 0.25},
		{Provider: "p", Model: "m", CostUSD: 0.05},
	}); err != nil {
		t.Fatal(err)
	}

	var rows int
	var total float64
	if err := st.pool.QueryRow(ctx,
		"select count(*), coalesce(sum(cost_usd), 0) from usage_events where job_id = $1",
		job.ID.String()).Scan(&rows, &total); err != nil {
		t.Fatal(err)
	}
	if rows != 2 {
		t.Fatalf("usage rows = %d, want one per model call the edit made", rows)
	}
	if total != 0.30 {
		t.Fatalf("cost = %v, want $0.30 summed into the ledger the cap reads", total)
	}

	var kind, subject string
	if err := st.pool.QueryRow(ctx,
		"select kind, subject from usage_events where job_id = $1 limit 1",
		job.ID.String()).Scan(&kind, &subject); err != nil {
		t.Fatal(err)
	}
	if kind != "research" || subject != owner {
		t.Fatalf("kind = %q subject = %q, want a research row owned by the caller", kind, subject)
	}
}
