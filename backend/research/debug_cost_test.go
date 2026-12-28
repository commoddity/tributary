package research

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
)

func jobUsageRows() []store.JobUsage {
	return []store.JobUsage{
		{
			Kind: "research", Provider: "deepseek", Model: "flash",
			Usage:   model.Usage{InputTokens: 1_000_000, CachedInputTokens: 400_000, OutputTokens: 100_000},
			CostUSD: 0.5,
		},
		{
			Kind: "utility", Provider: "deepseek", Model: "flash",
			Usage:   model.Usage{InputTokens: 200_000, OutputTokens: 10_000, ReasoningTokens: 5_000},
			CostUSD: 0.25,
		},
	}
}

func TestABundleCarriesTheJobLedgerSplit(t *testing.T) {
	job := store.ResearchJob{
		ID: uuid.New(), Question: "q", State: "done", Method: "literature-review",
		SpendUSD: 0.75, BudgetUSD: 0.25,
	}
	st := &bundleStore{usage: jobUsageRows()}
	got, err := bundleJob(context.Background(), st, job)
	if err != nil {
		t.Fatalf("bundleJob: %v", err)
	}
	if got.CostBreakdown == nil {
		t.Fatal("cost_breakdown is absent, so a reader cannot tell reasoning from visible output")
	}
	if got.CostBreakdown.TotalUSD != 0.75 {
		t.Fatalf("total = %v, want the ledger sum 0.75", got.CostBreakdown.TotalUSD)
	}
	if got.CostBreakdown.InputTokens != 1_200_000 {
		t.Fatalf("input = %d, want 1,200,000", got.CostBreakdown.InputTokens)
	}
	if got.CostBreakdown.CachedInputTokens != 400_000 {
		t.Fatalf("cached = %d, want 400,000", got.CostBreakdown.CachedInputTokens)
	}
	if got.CostBreakdown.ReasoningTokens != 5_000 {
		t.Fatalf("reasoning = %d, want 5,000", got.CostBreakdown.ReasoningTokens)
	}
	if len(got.CostBreakdown.Calls) != 2 {
		t.Fatalf("calls = %d, want one entry per ledger row", len(got.CostBreakdown.Calls))
	}
}

func TestASimpleRetrievalBundleWithNoTraceStillReportsItsCost(t *testing.T) {
	job := store.ResearchJob{
		ID: uuid.New(), Question: "q", State: "done", Method: simpleRetrievalMethod,
		SpendUSD: 0.5, BudgetUSD: 0.25,
	}
	st := &bundleStore{usage: jobUsageRows()[:1]}
	got, err := bundleJob(context.Background(), st, job)
	if err != nil {
		t.Fatalf("bundleJob: %v", err)
	}
	if len(got.Trace) != 0 {
		t.Fatalf("trace = %d, want none for this fixture", len(got.Trace))
	}
	if got.CostBreakdown == nil || got.CostBreakdown.TotalUSD == 0 {
		t.Fatal("a null-trace job lost its turn cost, which must come from the ledger")
	}
}

func TestAnUnpricedOperatorLineIsAbsentRatherThanZero(t *testing.T) {
	job := store.ResearchJob{ID: uuid.New(), Question: "q", State: "done", Method: "literature-review"}
	st := &bundleStore{usage: jobUsageRows()}
	got, err := bundleJob(context.Background(), st, job)
	if err != nil {
		t.Fatalf("bundleJob: %v", err)
	}
	if got.CostBreakdown.Operator != nil {
		t.Fatalf("operator line = %+v, want absent when nothing is priced outside the cap", got.CostBreakdown.Operator)
	}
}

func TestABundleWithNoLedgerRowsStillReads(t *testing.T) {
	job := store.ResearchJob{
		ID: uuid.New(), Question: "q", State: "done", Method: "literature-review",
		SpendUSD: 0.4,
	}
	got, err := bundleJob(context.Background(), &bundleStore{}, job)
	if err != nil {
		t.Fatalf("bundleJob: %v", err)
	}
	if got.SpendUSD != 0.4 {
		t.Fatalf("spend_usd = %v, want the job row's own figure", got.SpendUSD)
	}
	if got.CostBreakdown == nil || got.CostBreakdown.TotalUSD != 0.4 {
		t.Fatalf("cost_breakdown = %+v, want the job row's figure as the total", got.CostBreakdown)
	}
}
