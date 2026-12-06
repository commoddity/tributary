package research

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/internal/prompts"
	"github.com/commoddity/tributary/internal/store"
)

// TestLeaseIsRenewedWhileAStepRuns is the regression for a harvest that looped
// forever: its search took longer than the lease, so the job was reclaimed and
// restarted before it could store anything.
func TestLeaseIsRenewedWhileAStepRuns(t *testing.T) {
	mem := newMem()
	started := make(chan struct{})
	eng := &Engine{
		Backend: mem, BudgetUSD: 1, Lease: 30 * time.Millisecond,
	}
	eng.Steps = map[State]Step{
		Planning: func(ctx context.Context, _ store.ResearchJob) (StepResult, error) {
			close(started)
			// Run well past the lease.
			time.Sleep(120 * time.Millisecond)
			return StepResult{Next: AwaitingReview}, nil
		},
	}
	job := mustCreate(t, eng, "q")
	done := make(chan error, 1)
	go func() {
		_, err := eng.RunJob(context.Background(), "w", job.ID)
		done <- err
	}()
	<-started
	if err := <-done; err != nil {
		t.Fatalf("step failed: %v", err)
	}
	if mem.renewals() == 0 {
		t.Fatal("the lease was never renewed during a step that outlived it")
	}
	mustState(t, mem, job.ID, AwaitingReview)
}

// TestLostLeaseStopsTheStep proves a cancelled job is not written to by the
// worker that was still running it.
func TestLostLeaseStopsTheStep(t *testing.T) {
	mem := newMem()
	running := make(chan struct{})
	eng := &Engine{Backend: mem, BudgetUSD: 1, Lease: 30 * time.Millisecond}
	eng.Steps = map[State]Step{
		Planning: func(ctx context.Context, job store.ResearchJob) (StepResult, error) {
			close(running)
			// Someone else cancels the job while this step is in flight.
			_ = mem.Cancel(ctx, job.ID, "person")
			<-ctx.Done()
			return StepResult{}, ctx.Err()
		},
	}
	job := mustCreate(t, eng, "q")
	done := make(chan error, 1)
	go func() {
		_, err := eng.RunJob(context.Background(), "w", job.ID)
		done <- err
	}()
	<-running
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("a step whose lease was lost reported success")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the step kept running after its lease was lost")
	}
	mustState(t, mem, job.ID, Cancelled)
}

func TestRevisePlanKeepsTheVersionAndAppliesTheChange(t *testing.T) {
	current := samplePlan()
	revised := samplePlan()
	revised.Method = "compare-sources"
	revised.SubQuestions = revised.SubQuestions[:2]
	revised.SubQuestions = append(revised.SubQuestions,
		SubQuestion{ID: "q4", Text: "What did the 1970s debt crisis change?", Queries: []string{"debt crisis"}, Rationale: "Adds the break the reader asked about."})
	fake := &scriptModel{repeat: mustJSON(t, revised)}
	out, err := RevisePlan(context.Background(), fake, prompts.Loader{}, current, "add a question about the debt crisis", []string{"literature-review", "compare-sources"})
	if err != nil {
		t.Fatal(err)
	}
	if out.Version != current.Version {
		t.Fatalf("version changed to %q", out.Version)
	}
	if !strings.Contains(fake.last, "debt crisis") {
		t.Fatal("the instruction did not reach the prompt")
	}
	if len(out.SubQuestions) != 3 {
		t.Fatalf("sub-questions = %d", len(out.SubQuestions))
	}
}

func TestDescribePlanChangeNamesWhatMoved(t *testing.T) {
	before := samplePlan()
	after := samplePlan()
	after.SubQuestions = []SubQuestion{
		{ID: "q1", Text: "How is the term introduced?", Queries: []string{"term introduction"}},
		{ID: "q2", Text: "What later formulation revises it?", Queries: []string{"later formulation"}},
		{ID: "q9", Text: "What did the debt crisis change?", Queries: []string{"debt crisis"}},
	}
	note := describePlanChange(before, after, "replace the disagreement question")
	if !strings.Contains(note, "replaced 1 question") {
		t.Fatalf("note = %q", note)
	}
	if !strings.Contains(note, "replace the disagreement question") {
		t.Fatalf("the reader's words are missing: %q", note)
	}
}
