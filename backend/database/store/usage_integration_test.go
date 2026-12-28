//go:build integration

package store

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/model"
)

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
	if n := reservationCount(t, st, job.RequestID); n != 1 {
		t.Fatalf("reservations after create = %d, want 1", n)
	}

	if _, ok, err := st.ClaimResearchJobByID(ctx, job.ID, "w", time.Minute); err != nil || !ok {
		t.Fatalf("claim: ok=%v err=%v", ok, err)
	}

	if err := st.FinishResearchJob(ctx, "w", job.ID, "planning", ResearchFinish{
		Next: "awaiting_review", SpendUSD: 0.04, SpendDelta: 0.04, Actor: "w", Reason: "", Error: "",
	}); err != nil {
		t.Fatal(err)
	}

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

func TestMonthlySpendAndReservationsArePerSubject(t *testing.T) {
	st := testStore
	ctx := context.Background()
	restore := allowUsage(t, st)
	defer restore()
	a := "usage-a-" + uuid.NewString()
	b := "usage-b-" + uuid.NewString()
	t.Cleanup(func() {
		_, _ = st.ExecForTest(ctx, "DELETE FROM usage_reservations WHERE subject = ANY($1)", []string{a, b})
		_, _ = st.ExecForTest(ctx, "DELETE FROM usage_events WHERE subject = ANY($1)", []string{a, b})
	})
	now := time.Now().UTC()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if _, err := st.ExecForTest(ctx,
		`INSERT INTO usage_events (subject, kind, request_id, provider, model, input_tokens, output_tokens, cost_usd)
		 VALUES ($1, 'quick', gen_random_uuid(), 'deepseek', 'deepseek-chat', 10, 10, 0.40)`, a); err != nil {
		t.Fatal(err)
	}

	if err := st.SaveSettings(ctx, UsageSettings{DailyQuick: 20, DailyResearch: 10, MonthlyCapUSD: 0.50}); err != nil {
		t.Fatal(err)
	}
	reqA := ReserveRequest{
		Subject: a, Kind: "quick", RequestID: uuid.New(), DailyLimit: 20,
		MonthlyCapUSD: 0.50, EstimateUSD: 0.20, DayStart: dayStart, MonthStart: monthStart,
	}
	if _, err := st.Reserve(ctx, reqA); err == nil {
		t.Fatal("subject A spent 0.40 of a 0.50 cap, a 0.20 reservation must be refused")
	} else if lim, ok := err.(*ErrLimitReached); !ok || lim.Limit != "cap" {
		t.Fatalf("subject A refusal = %v, want the cap refusal", err)
	}
	reqB := reqA
	reqB.Subject = b
	reqB.RequestID = uuid.New()
	if _, err := st.Reserve(ctx, reqB); err != nil {
		t.Fatalf("subject B has spent nothing and must not see A's spend: %v", err)
	}

	spendA, err := st.MonthlySpend(ctx, monthStart, a)
	if err != nil {
		t.Fatal(err)
	}
	spendB, err := st.MonthlySpend(ctx, monthStart, b)
	if err != nil {
		t.Fatal(err)
	}
	if spendA != 0.40 || spendB != 0 {
		t.Fatalf("spend A = %v B = %v, want 0.40 and 0", spendA, spendB)
	}
	outA, err := st.OutstandingReservations(ctx, monthStart, a)
	if err != nil {
		t.Fatal(err)
	}
	outB, err := st.OutstandingReservations(ctx, monthStart, b)
	if err != nil {
		t.Fatal(err)
	}
	if outA != 0 || outB != 0.20 {
		t.Fatalf("outstanding A = %v B = %v, want 0 and 0.20", outA, outB)
	}
	spendBy, err := st.MonthlySpendBySubject(ctx, monthStart)
	if err != nil {
		t.Fatal(err)
	}
	if spendBy[a] != 0.40 || spendBy[b] != 0 {
		t.Fatalf("spend by subject: A = %v B = %v", spendBy[a], spendBy[b])
	}
}

func TestReserveGuardIsPerSubjectAndConcurrent(t *testing.T) {
	st := testStore
	ctx := context.Background()
	restore := allowUsage(t, st)
	defer restore()
	a := "usage-race-a-" + uuid.NewString()
	b := "usage-race-b-" + uuid.NewString()
	t.Cleanup(func() {
		_, _ = st.ExecForTest(ctx, "DELETE FROM usage_reservations WHERE subject = ANY($1)", []string{a, b})
		_, _ = st.ExecForTest(ctx, "DELETE FROM usage_events WHERE subject = ANY($1)", []string{a, b})
	})
	now := time.Now().UTC()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if _, err := st.ExecForTest(ctx,
		`INSERT INTO usage_events (subject, kind, request_id, provider, model, input_tokens, output_tokens, cost_usd)
		 VALUES ($1, 'quick', gen_random_uuid(), 'deepseek', 'deepseek-chat', 10, 10, 0.80)`, a); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveSettings(ctx, UsageSettings{DailyQuick: 20, DailyResearch: 10, MonthlyCapUSD: 1.00}); err != nil {
		t.Fatal(err)
	}

	results := make(chan error, 2)
	for range 2 {
		go func() {
			_, err := st.Reserve(ctx, ReserveRequest{
				Subject: a, Kind: "quick", RequestID: uuid.New(), DailyLimit: 20,
				MonthlyCapUSD: 1.00, EstimateUSD: 0.15, DayStart: dayStart, MonthStart: monthStart,
			})
			results <- err
		}()
	}
	admitted, refused := 0, 0
	for range 2 {
		if err := <-results; err == nil {
			admitted++
		} else if lim, ok := err.(*ErrLimitReached); ok && lim.Limit == "cap" {
			refused++
		} else {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if admitted != 1 || refused != 1 {
		t.Fatalf("admitted = %d refused = %d, want 1 and 1", admitted, refused)
	}
	if _, err := st.Reserve(ctx, ReserveRequest{
		Subject: b, Kind: "quick", RequestID: uuid.New(), DailyLimit: 20,
		MonthlyCapUSD: 1.00, EstimateUSD: 0.15, DayStart: dayStart, MonthStart: monthStart,
	}); err != nil {
		t.Fatalf("subject B must not be affected by A's cap: %v", err)
	}
}

func TestCreateResearchJobChecksOwnerSpend(t *testing.T) {
	st := testStore
	ctx := context.Background()
	restore := allowUsage(t, st)
	defer restore()
	a := "usage-research-a-" + uuid.NewString()
	b := "usage-research-b-" + uuid.NewString()
	t.Cleanup(func() {
		_, _ = st.ExecForTest(ctx, "DELETE FROM usage_reservations WHERE subject = ANY($1)", []string{a, b})
		_, _ = st.ExecForTest(ctx, "DELETE FROM usage_events WHERE subject = ANY($1)", []string{a, b})
		_, _ = st.ExecForTest(ctx, "DELETE FROM research_jobs WHERE owner_subject = ANY($1)", []string{a, b})
	})
	if err := st.SaveSettings(ctx, UsageSettings{DailyQuick: 20, DailyResearch: 10, MonthlyCapUSD: 0.50}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.ExecForTest(ctx,
		`INSERT INTO usage_events (subject, kind, request_id, provider, model, input_tokens, output_tokens, cost_usd)
		 VALUES ($1, 'research', gen_random_uuid(), 'deepseek', 'deepseek-chat', 10, 10, 0.45)`, a); err != nil {
		t.Fatal(err)
	}

	if _, err := st.CreateResearchJob(ctx, a, "q", "literature-review", uuid.Nil, nil, 0.10, time.Now()); err == nil {
		t.Fatal("owner A is over the cap on its own spend and must be refused")
	}
	if _, err := st.CreateResearchJob(ctx, b, "q", "literature-review", uuid.Nil, nil, 0.10, time.Now()); err != nil {
		t.Fatalf("owner B has spent nothing and must not see A's spend: %v", err)
	}
}

// allowUsage raises the limits so a test can create a job, and restores them.
func TestResearchJobCountsAreOwnedAndWindowed(t *testing.T) {
	st := testStore
	ctx := context.Background()
	restore := allowUsage(t, st)
	defer restore()
	owner := "usage-jobs-" + uuid.NewString()
	other := "usage-jobs-other-" + uuid.NewString()
	t.Cleanup(func() {
		_, _ = st.ExecForTest(ctx, "DELETE FROM research_jobs WHERE owner_subject = ANY($1)", []string{owner, other})
		_, _ = st.ExecForTest(ctx, "DELETE FROM usage_reservations WHERE subject = ANY($1)", []string{owner, other})
	})

	now := time.Now().UTC()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	today, err := st.CreateResearchJob(ctx, owner, "today", "literature-review", uuid.Nil, nil, 0.10, now)
	if err != nil {
		t.Fatal(err)
	}
	yesterday, err := st.CreateResearchJob(ctx, owner, "yesterday", "literature-review", uuid.Nil, nil, 0.10, now.Add(-48*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateResearchJob(ctx, other, "other", "literature-review", uuid.Nil, nil, 0.10, now); err != nil {
		t.Fatal(err)
	}
	if _, err := st.ExecForTest(ctx, "UPDATE research_jobs SET created_at = $2 WHERE id = $1",
		yesterday.ID, dayStart.Add(-24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	var todayCreatedAt time.Time
	if err := st.pool.QueryRow(ctx, "SELECT created_at FROM research_jobs WHERE id = $1", today.ID).Scan(&todayCreatedAt); err != nil {
		t.Fatal(err)
	}
	if todayCreatedAt.Before(dayStart) {
		t.Fatalf("today job created_at = %v, before dayStart %v", todayCreatedAt, dayStart)
	}

	since, err := st.CountOwnedResearchJobsSince(ctx, owner, dayStart)
	if err != nil {
		t.Fatal(err)
	}
	if since != 1 {
		t.Fatalf("today research jobs = %d, want 1", since)
	}
	all, err := st.CountOwnedResearchJobs(ctx, owner)
	if err != nil {
		t.Fatal(err)
	}
	if all != 2 {
		t.Fatalf("all-time research jobs = %d, want 2", all)
	}
}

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

func TestUsageByJobListsThatJobsRowsOnly(t *testing.T) {
	st := testStore
	ctx := context.Background()
	restore := allowUsage(t, st)
	defer restore()
	owner := "usage-by-job-" + uuid.NewString()

	job, err := st.CreateResearchJob(ctx, owner, "q", "literature-review", uuid.Nil, nil, 0.10, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	other, err := st.CreateResearchJob(ctx, owner, "q2", "literature-review", uuid.Nil, nil, 0.10, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := st.ClaimResearchJobByID(ctx, job.ID, "w", time.Minute); err != nil || !ok {
		t.Fatalf("claim: ok=%v err=%v", ok, err)
	}
	if err := st.FinishResearchJob(ctx, "w", job.ID, "planning", ResearchFinish{
		Next: "awaiting_review", SpendUSD: 0.04, SpendDelta: 0.04, Actor: "w",
	}); err != nil {
		t.Fatal(err)
	}

	rows, err := st.UsageByJob(ctx, job.ID)
	if err != nil {
		t.Fatalf("UsageByJob: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want the one settled call", len(rows))
	}
	if rows[0].CostUSD != 0.04 || rows[0].Kind != "research" {
		t.Fatalf("row = %+v, want the research call at $0.04", rows[0])
	}

	none, err := st.UsageByJob(ctx, other.ID)
	if err != nil {
		t.Fatalf("UsageByJob other: %v", err)
	}
	if len(none) != 0 {
		t.Fatalf("other job rows = %d, want none: the read must be scoped by job", len(none))
	}
}

func TestAFinishedStepKeepsItsProviderAndTokenSplit(t *testing.T) {
	st := testStore
	ctx := context.Background()
	restore := allowUsage(t, st)
	defer restore()
	owner := "usage-split-" + uuid.NewString()

	job, err := st.CreateResearchJob(ctx, owner, "q", "literature-review", uuid.Nil, nil, 0.10, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := st.ClaimResearchJobByID(ctx, job.ID, "w", time.Minute); err != nil || !ok {
		t.Fatalf("claim: ok=%v err=%v", ok, err)
	}
	if err := st.FinishResearchJob(ctx, "w", job.ID, "planning", ResearchFinish{
		Next: "awaiting_review", SpendUSD: 0.04, SpendDelta: 0.04, Actor: "w",
		Calls: []UsageRecord{{
			Provider: "deepseek", Model: "flash",
			Usage:   model.Usage{InputTokens: 1000, CachedInputTokens: 400, OutputTokens: 200},
			CostUSD: 0.04,
		}},
	}); err != nil {
		t.Fatal(err)
	}

	rows, err := st.UsageByJob(ctx, job.ID)
	if err != nil {
		t.Fatalf("UsageByJob: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want the one call", len(rows))
	}
	got := rows[0]
	if got.Provider != "deepseek" || got.Model != "flash" {
		t.Fatalf("row = %+v, want the provider and model recorded", got)
	}
	if got.Usage.InputTokens != 1000 || got.Usage.CachedInputTokens != 400 || got.Usage.OutputTokens != 200 {
		t.Fatalf("usage = %+v, want the token split recorded", got.Usage)
	}
}
