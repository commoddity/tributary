//go:build integration

package research

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/internal/store"
)

func TestWorkersDoNotShareAStep(t *testing.T) {
	st := openResearchDB(t)
	restore := widenLimits(t, st)
	defer restore()
	eng := &Engine{
		Backend: StoreBackend{Store: st}, BudgetUSD: 0.05, Lease: 30 * time.Second,
		Steps: map[State]Step{
			Planning: func(context.Context, store.ResearchJob) (StepResult, error) {
				return StepResult{Next: AwaitingReview}, nil
			},
		},
	}
	owner := fmt.Sprintf("research-race-%d", time.Now().UnixNano())
	const n = 6
	ids := make([]uuid.UUID, 0, n)
	for i := range n {
		job, err := eng.Create(context.Background(), owner, fmt.Sprintf("q-%d", i), "compare-sources")
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, job.ID)
	}
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				ok, err := eng.RunOnce(context.Background(), "worker")
				if err != nil {
					t.Errorf("RunOnce: %v", err)
					return
				}
				if !ok {
					return
				}
			}
		}()
	}
	wg.Wait()
	// Each job moved once. A double claim would fail the effect primary key
	// or leave a job in planning.
	for _, id := range ids {
		got, err := st.GetResearchJob(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		effects, err := st.ResearchEffects(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		if got.State != string(AwaitingReview) || effects != 1 {
			t.Fatalf("job %s state %s effects %d", id, got.State, effects)
		}
	}
}

func TestResumeAfterCancel(t *testing.T) {
	st := openResearchDB(t)
	restore := widenLimits(t, st)
	defer restore()
	started := make(chan struct{})
	eng := &Engine{
		Backend: StoreBackend{Store: st}, BudgetUSD: 0.05, Lease: 30 * time.Second,
		Steps: map[State]Step{
			Planning: func(ctx context.Context, _ store.ResearchJob) (StepResult, error) {
				select {
				case <-started:
				default:
					close(started)
				}
				<-ctx.Done()
				return StepResult{}, ctx.Err()
			},
		},
	}
	owner := fmt.Sprintf("research-resume-%d", time.Now().UnixNano())
	job, err := eng.Create(context.Background(), owner, "q", "build-a-timeline")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := eng.RunOnce(ctx, "w")
		done <- err
	}()
	<-started
	cancel()
	if err := <-done; err == nil {
		t.Fatal("want the cancelled step to fail")
	}
	effects, err := st.ResearchEffects(context.Background(), job.ID)
	if err != nil || effects != 0 {
		t.Fatalf("effects=%d err=%v", effects, err)
	}
	eng.Steps[Planning] = func(context.Context, store.ResearchJob) (StepResult, error) {
		return StepResult{Next: AwaitingReview}, nil
	}
	if ok, err := eng.RunOnce(context.Background(), "w2"); err != nil || !ok {
		t.Fatalf("resume ok=%v err=%v", ok, err)
	}
	got, err := st.GetResearchJob(context.Background(), job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != string(AwaitingReview) {
		t.Fatalf("state %s", got.State)
	}
	effects, _ = st.ResearchEffects(context.Background(), job.ID)
	if effects != 1 {
		t.Fatalf("effects %d", effects)
	}
}

func openResearchDB(t *testing.T) *store.Store {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = "postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable"
	}
	st, err := store.Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return st
}

func widenLimits(t *testing.T, st *store.Store) func() {
	t.Helper()
	ctx := context.Background()
	prev, err := st.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SaveSettings(ctx, store.UsageSettings{DailyQuick: prev.DailyQuick, DailyResearch: 1000, MonthlyCapUSD: 1_000_000}); err != nil {
		t.Fatal(err)
	}
	return func() {
		_ = st.SaveSettings(context.Background(), prev)
	}
}
