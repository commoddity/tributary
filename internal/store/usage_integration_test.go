//go:build integration

package store

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/internal/model"
)

func TestUsageReserveSettle(t *testing.T) {
	st := testStore
	resetUsage(t, st)
	ctx := t.Context()
	subject := "subject-reserve-settle"
	req := uuid.New()

	res, err := st.Reserve(ctx, ReserveRequest{
		Subject: subject, Kind: "quick", RequestID: req,
		DailyLimit: 5, MonthlyCapUSD: 100, EstimateUSD: 0.01,
	})
	if err != nil {
		t.Fatalf("reserve: %v", err)
	}
	if res.RequestID != req {
		t.Fatalf("reservation request id = %s, want %s", res.RequestID, req)
	}

	err = st.Settle(ctx, SettleRequest{
		Subject: subject, Kind: "quick", RequestID: req,
		Records: []UsageRecord{{
			Provider: "p", Model: "m",
			Usage:   model.Usage{InputTokens: 100, OutputTokens: 50},
			CostUSD: 0.02,
		}},
	})
	if err != nil {
		t.Fatalf("settle: %v", err)
	}

	left, err := st.OutstandingReservations(ctx, monthStart(t))
	if err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Fatalf("outstanding after settle = %v, want 0", left)
	}
	spend, err := st.MonthlySpend(ctx, monthStart(t), subject)
	if err != nil {
		t.Fatal(err)
	}
	if spend != 0.02 {
		t.Fatalf("spend = %v, want 0.02", spend)
	}
	count, err := st.DailyQuickRequests(ctx, subject, dayStart(t))
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("daily count = %d, want 1", count)
	}
}

func TestUsageReleaseWritesNothing(t *testing.T) {
	st := testStore
	resetUsage(t, st)
	ctx := t.Context()
	subject := "subject-release"
	req := uuid.New()

	if _, err := st.Reserve(ctx, ReserveRequest{
		Subject: subject, Kind: "quick", RequestID: req,
		DailyLimit: 5, MonthlyCapUSD: 100, EstimateUSD: 1,
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.Release(ctx, req); err != nil {
		t.Fatal(err)
	}

	left, err := st.OutstandingReservations(ctx, monthStart(t))
	if err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Fatalf("outstanding after release = %v, want 0", left)
	}
	count, err := st.DailyQuickRequests(ctx, subject, dayStart(t))
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("daily count after release = %d, want 0", count)
	}
}

func TestUsageDailyGuard(t *testing.T) {
	st := testStore
	resetUsage(t, st)
	ctx := t.Context()
	subject := "subject-daily-guard"

	for i := range 2 {
		req := uuid.New()
		if _, err := st.Reserve(ctx, ReserveRequest{
			Subject: subject, Kind: "quick", RequestID: req,
			DailyLimit: 2, MonthlyCapUSD: 100, EstimateUSD: 0,
		}); err != nil {
			t.Fatalf("reserve %d: %v", i, err)
		}
		if err := st.Settle(ctx, SettleRequest{
			Subject: subject, Kind: "quick", RequestID: req,
			Records: []UsageRecord{{Provider: "p", Model: "m", CostUSD: 0}},
		}); err != nil {
			t.Fatalf("settle %d: %v", i, err)
		}
	}

	_, err := st.Reserve(ctx, ReserveRequest{
		Subject: subject, Kind: "quick", RequestID: uuid.New(),
		DailyLimit: 2, MonthlyCapUSD: 100, EstimateUSD: 0,
	})
	var limited *ErrLimitReached
	if !errors.As(err, &limited) || limited.Limit != "daily" {
		t.Fatalf("err = %v, want a daily limit refusal", err)
	}
	if limited.ResetAt.UTC().Format("15:04") != "00:00" {
		t.Fatalf("reset = %s, want the next UTC midnight", limited.ResetAt)
	}
}

func TestUsageCapGuard(t *testing.T) {
	st := testStore
	resetUsage(t, st)
	ctx := t.Context()
	subject := "subject-cap-guard"

	// The first reservation is outstanding, so the second must see it.
	if _, err := st.Reserve(ctx, ReserveRequest{
		Subject: subject, Kind: "quick", RequestID: uuid.New(),
		DailyLimit: 50, MonthlyCapUSD: 1, EstimateUSD: 0.6,
	}); err != nil {
		t.Fatalf("first reserve: %v", err)
	}
	_, err := st.Reserve(ctx, ReserveRequest{
		Subject: subject, Kind: "quick", RequestID: uuid.New(),
		DailyLimit: 50, MonthlyCapUSD: 1, EstimateUSD: 0.6,
	})
	var limited *ErrLimitReached
	if !errors.As(err, &limited) || limited.Limit != "cap" {
		t.Fatalf("err = %v, want a cap refusal", err)
	}
}

// TestUsageConcurrentReservations asserts the atomic guard: with a cap that
// admits five one-unit reservations, at most six may succeed.
func TestUsageConcurrentReservations(t *testing.T) {
	st := testStore
	resetUsage(t, st)
	ctx := t.Context()
	subject := "subject-concurrent"

	const goroutines = 20
	var wg sync.WaitGroup
	results := make(chan error, goroutines)
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := st.Reserve(ctx, ReserveRequest{
				Subject: subject, Kind: "quick", RequestID: uuid.New(),
				DailyLimit: 1000, MonthlyCapUSD: 5, EstimateUSD: 1,
			})
			results <- err
		}()
	}
	wg.Wait()
	close(results)

	admitted := 0
	for err := range results {
		if err == nil {
			admitted++
		}
	}
	if admitted != 5 {
		t.Fatalf("admitted %d reservations, want exactly 5", admitted)
	}
	// The guard is exact, so with a cap of 5 and an estimate of 1 exactly 5
	// may be admitted. Rounding never admits a sixth.
	if admitted > 5 {
		t.Fatalf("admitted %d reservations, want at most 5", admitted)
	}
}

func TestUsageDailyCountsBySubject(t *testing.T) {
	st := testStore
	resetUsage(t, st)
	ctx := t.Context()

	// Two subjects, one with two quick requests today and one utility row that
	// must not count; a third subject's row is backdated to yesterday.
	for _, r := range []struct {
		subject string
		kind    string
		req     uuid.UUID
		age     time.Duration
	}{
		{"subject-count-a", "quick", uuid.New(), 0},
		{"subject-count-a", "quick", uuid.New(), 0},
		{"subject-count-a", "utility", uuid.New(), 0},
		{"subject-count-b", "quick", uuid.New(), 0},
		{"subject-count-c", "quick", uuid.New(), 30 * time.Hour},
	} {
		if _, err := st.pool.Exec(ctx,
			`INSERT INTO usage_events (subject, kind, request_id, created_at) VALUES ($1, $2, $3, now() - $4::interval)`,
			r.subject, r.kind, r.req, r.age.String()); err != nil {
			t.Fatal(err)
		}
	}

	got, err := st.DailyCountsBySubject(ctx, dayStart(t))
	if err != nil {
		t.Fatal(err)
	}
	if got["subject-count-a"] != 2 {
		t.Fatalf("a = %d, want 2 (utility excluded, duplicates not double counted)", got["subject-count-a"])
	}
	if got["subject-count-b"] != 1 {
		t.Fatalf("b = %d, want 1", got["subject-count-b"])
	}
	if _, ok := got["subject-count-c"]; ok {
		t.Fatalf("yesterday's row counted: %v", got)
	}
}

// resetUsage clears the instance-wide sums these tests measure. The cap and the
// outstanding total are not per subject, so each test starts from an empty ledger.
func resetUsage(t *testing.T, st *Store) {
	t.Helper()
	ctx := t.Context()
	if _, err := st.pool.Exec(ctx, "DELETE FROM usage_reservations"); err != nil {
		t.Fatalf("reset reservations: %v", err)
	}
	if _, err := st.pool.Exec(ctx, "DELETE FROM usage_events"); err != nil {
		t.Fatalf("reset events: %v", err)
	}
}

// dayStart and monthStart mirror the service's UTC reset boundaries.
func dayStart(t *testing.T) time.Time {
	t.Helper()
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func monthStart(t *testing.T) time.Time {
	t.Helper()
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
}
