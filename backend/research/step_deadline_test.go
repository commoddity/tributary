package research

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/database/store"
)

func TestEveryStepRunsUnderItsOwnDeadline(t *testing.T) {
	if StepTimeout <= 0 {
		t.Fatal("a step must carry a deadline; without one a blocked call holds the lease until it expires")
	}
	if StepTimeout <= 8*time.Minute {
		t.Fatalf("StepTimeout = %v, want above the per-call bound so one slow call can finish", StepTimeout)
	}
}

func TestAStepThatIgnoresCancellationStillReturns(t *testing.T) {
	mem := newMem()
	eng := engine(mem, nil)
	eng.StepTimeout = 100 * time.Millisecond
	eng.MaxStepAttempts = 1

	blocked := make(chan struct{})
	defer close(blocked)
	eng.Steps = map[State]Step{
		Planning: func(ctx context.Context, _ store.ResearchJob) (StepResult, error) {
			<-blocked
			return StepResult{Next: AwaitingReview}, nil
		},
	}
	_ = mustCreate(t, eng, "q")

	done := make(chan error, 1)
	go func() {
		_, err := eng.RunOnce(context.Background(), "w")
		done <- err
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("a step that exceeded its deadline must not report success")
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("err = %v, want DeadlineExceeded", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("a blocked step held the engine past its deadline")
	}
}
