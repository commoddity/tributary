//go:build integration

package store

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/model"
)

func TestMonthPricingFoldsKindMethodProviderAndRouteReason(t *testing.T) {
	st := testStore
	ctx := context.Background()
	restore := allowUsage(t, st)
	defer restore()
	owner := "pricing-fold-" + uuid.NewString()
	since := time.Now().UTC().Add(-time.Hour)

	job, err := st.CreateResearchJob(ctx, owner, "q", "literature-review", uuid.Nil, nil, 0.50, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := st.ClaimResearchJobByID(ctx, job.ID, "w", time.Minute); err != nil || !ok {
		t.Fatalf("claim: ok=%v err=%v", ok, err)
	}
	if err := st.FinishResearchJob(ctx, "w", job.ID, "planning", ResearchFinish{
		Next: "awaiting_review", SpendUSD: 0.09, SpendDelta: 0.09, Actor: "w",
		Calls: []UsageRecord{
			{
				Provider: "deepseek", Model: "flash",
				Usage:   model.Usage{InputTokens: 1000, CachedInputTokens: 400, OutputTokens: 200},
				CostUSD: 0.03,
			},
			{
				Provider: "openuncensored", Model: "glm-5.3-flash-uncensored",
				Usage:       model.Usage{InputTokens: 2000, OutputTokens: 400, ReasoningTokens: 100},
				CostUSD:     0.06,
				RouteReason: model.RefusalReason,
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.Settle(ctx, SettleRequest{
		Subject: owner, Kind: "utility", RequestID: uuid.New(),
		Records: []UsageRecord{{
			Provider: "deepseek", Model: "flash",
			Usage:   model.Usage{InputTokens: 100, OutputTokens: 20},
			CostUSD: 0.001,
		}},
	}); err != nil {
		t.Fatal(err)
	}

	users, err := st.MonthPricing(ctx, since)
	if err != nil {
		t.Fatalf("MonthPricing: %v", err)
	}
	var got UserPricing
	for _, u := range users {
		if u.Subject == owner {
			got = u
		}
	}
	if got.Subject == "" {
		t.Fatalf("the subject is missing from the month's pricing: %+v", users)
	}
	if diff := got.SpendUSD - 0.091; diff > 1e-9 || diff < -1e-9 {
		t.Fatalf("spend = %.6f, want 0.091", got.SpendUSD)
	}
	if got.ByKind["research"] != 0.09 || got.ByKind["utility"] != 0.001 {
		t.Fatalf("by kind = %+v, want research 0.09 and utility 0.001", got.ByKind)
	}
	if got.ByMethod["literature-review"] != 0.09 {
		t.Fatalf("by method = %+v, want the job's method to hold the research calls", got.ByMethod)
	}
	if got.ByMethod[""] != 0.001 {
		t.Fatalf("by method = %+v, want only the jobless utility row under an empty method", got.ByMethod)
	}
	if got.ByProvider["deepseek/flash"] != 0.031 {
		t.Fatalf("by provider = %+v, want deepseek/flash at 0.031", got.ByProvider)
	}
	if got.ByProvider["openuncensored/glm-5.3-flash-uncensored"] != 0.06 {
		t.Fatalf("by provider = %+v, want the uncensored hop counted", got.ByProvider)
	}
	if got.RouteReasons["refusal"] != 1 || len(got.RouteReasons) != 1 {
		t.Fatalf("route reasons = %+v, want one refusal and nothing else", got.RouteReasons)
	}
	if got.InputTokens != 3100 || got.CachedInputTokens != 400 || got.OutputTokens != 620 || got.ReasoningTokens != 100 {
		t.Fatalf("token split = in %d cached %d out %d reasoning %d",
			got.InputTokens, got.CachedInputTokens, got.OutputTokens, got.ReasoningTokens)
	}
}

func TestMonthPricingKeepsAUtilityRowWithNoJob(t *testing.T) {
	st := testStore
	ctx := context.Background()
	restore := allowUsage(t, st)
	defer restore()
	owner := "pricing-nojob-" + uuid.NewString()
	since := time.Now().UTC().Add(-time.Hour)

	if err := st.Settle(ctx, SettleRequest{
		Subject: owner, Kind: "utility", RequestID: uuid.New(),
		Records: []UsageRecord{{
			Provider: "deepseek", Model: "flash",
			Usage:   model.Usage{InputTokens: 50, OutputTokens: 10},
			CostUSD: 0.0005,
		}},
	}); err != nil {
		t.Fatal(err)
	}

	users, err := st.MonthPricing(ctx, since)
	if err != nil {
		t.Fatal(err)
	}
	var got UserPricing
	for _, u := range users {
		if u.Subject == owner {
			got = u
		}
	}
	if got.SpendUSD != 0.0005 {
		t.Fatalf("spend = %v, want the jobless utility row kept", got.SpendUSD)
	}
	if got.ByMethod[""] != 0.0005 {
		t.Fatalf("by method = %+v, want the jobless row under an empty method", got.ByMethod)
	}
}

func TestMonthJobsForSubjectOmitsTheQuestion(t *testing.T) {
	st := testStore
	ctx := context.Background()
	restore := allowUsage(t, st)
	defer restore()
	owner := "pricing-jobs-" + uuid.NewString()
	since := time.Now().UTC().Add(-time.Hour)

	job, err := st.CreateResearchJob(ctx, owner, "a question the admin view must not show", "compare-sources", uuid.Nil, nil, 0.10, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetResearchFallbackPinned(ctx, job.ID, true, model.TriggerReason); err != nil {
		t.Fatal(err)
	}

	jobs, err := st.MonthJobsForSubject(ctx, owner, since)
	if err != nil {
		t.Fatalf("MonthJobsForSubject: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("jobs = %d, want the one job", len(jobs))
	}
	got := jobs[0]
	if got.ID != job.ID.String() || got.Method != "compare-sources" {
		t.Fatalf("job = %+v, want the job's id and method", got)
	}
	if !got.FallbackPinned || got.FallbackReason != model.TriggerReason {
		t.Fatalf("job = %+v, want the pin and its reason", got)
	}
}
