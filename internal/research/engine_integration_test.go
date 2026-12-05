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

// TestReviewLoopCanRevisitWriting is the wedge that stopped a real job dead.
//
// The effect table was keyed on (job_id, state), assuming a job visits each
// state once. The review loop visits `writing` twice — reviewing -> harvesting
// -> writing — so the second commit failed the primary key, rolled the
// transition back, and the worker retried writing forever. The job sat in
// `writing` with no error on the job row and only a duplicate-key line in the
// log, so from the UI it looked like a job that would never finish.
func TestReviewLoopCanRevisitWriting(t *testing.T) {
	st := openResearchDB(t)
	restore := widenLimits(t, st)
	defer restore()
	var writes int
	eng := &Engine{
		Backend: StoreBackend{Store: st}, BudgetUSD: 5, Lease: 30 * time.Second,
		Steps: map[State]Step{},
	}
	eng.Steps[Planning] = func(context.Context, store.ResearchJob) (StepResult, error) {
		return StepResult{Next: AwaitingReview}, nil
	}
	eng.Steps[Harvesting] = func(context.Context, store.ResearchJob) (StepResult, error) {
		return StepResult{Next: Writing, EvidenceDelta: 1}, nil
	}
	eng.Steps[Writing] = func(context.Context, store.ResearchJob) (StepResult, error) {
		writes++
		return StepResult{Next: Reviewing}, nil
	}
	eng.Steps[Reviewing] = func(context.Context, store.ResearchJob) (StepResult, error) {
		// The first review asks for a second pass; the second finishes. This is
		// what makes the job visit `writing` twice.
		if writes == 1 {
			return StepResult{Next: Harvesting, Reason: "review_gaps"}, nil
		}
		return StepResult{Next: Done}, nil
	}
	owner := fmt.Sprintf("research-review-%d", time.Now().UnixNano())
	job, err := eng.Create(context.Background(), owner, "q", "compare-sources")
	if err != nil {
		t.Fatal(err)
	}
	// Drive this job explicitly. RunOnce claims whichever job is free, and the
	// shared test database holds other rows, so its order is not this test's to
	// rely on.
	run := func(step State) {
		t.Helper()
		got, err := st.GetResearchJob(context.Background(), job.ID)
		if err != nil {
			t.Fatal(err)
		}
		job = got
		if job.State != string(step) {
			t.Fatalf("state = %s, want %s", job.State, step)
		}
		ok, err := eng.RunJob(context.Background(), "w", job.ID)
		if err != nil {
			t.Fatalf("step %s: %v", step, err)
		}
		if !ok {
			t.Fatalf("step %s: job was not claimable", step)
		}
	}
	run(Planning)
	if err := eng.Approve(context.Background(), job.ID, "tester"); err != nil {
		t.Fatal(err)
	}
	// First pass: harvesting -> writing -> reviewing, which returns Reviewing's
	// gaps and sends the job back to harvesting.
	run(Harvesting)
	run(Writing)
	run(Reviewing)
	// Second pass: the same states again. The second writing commit is the one
	// that used to collide on the effect key.
	run(Harvesting)
	run(Writing)
	run(Reviewing)
	got, err := st.GetResearchJob(context.Background(), job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != string(Done) {
		t.Fatalf("state = %s, want done: the job is wedged", got.State)
	}
	if writes != 2 {
		t.Fatalf("wrote %d times, want 2", writes)
	}
	effects, err := st.ResearchEffects(context.Background(), job.ID)
	if err != nil {
		t.Fatal(err)
	}
	// One effect per committed transition, so the revisits each count.
	if effects < 6 {
		t.Fatalf("effects = %d, want one per transition", effects)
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
