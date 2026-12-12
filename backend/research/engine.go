package research

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
)

// Step runs one claimed state and returns the move to commit.
// A non-nil error commits nothing. The lease is released.
type Step func(ctx context.Context, job store.ResearchJob) (StepResult, error)

// StepResult is the output of one fake or real step.
type StepResult struct {
	Next          State
	SpendDelta    float64
	EvidenceDelta int
	Reason        string
	Plan          []byte
}

// Backend is the persistence an engine needs. The Postgres implementation is
// StoreBackend. Tests use a memory double.
type Backend interface {
	Create(ctx context.Context, owner, question, method string, followUpOf uuid.UUID, focusWorks []string, budget float64, now time.Time) (store.ResearchJob, error)
	Claim(ctx context.Context, worker string, lease time.Duration) (store.ResearchJob, bool, error)
	// ClaimByID leases one specific job, so a caller steps the job it created
	// rather than whichever job happens to be oldest.
	ClaimByID(ctx context.Context, id uuid.UUID, worker string, lease time.Duration) (store.ResearchJob, bool, error)
	Release(ctx context.Context, worker string, id uuid.UUID) error
	// FailStep counts one failed step and fails the job once the budget for
	// that state is spent. It reports the resulting state and attempt count.
	FailStep(ctx context.Context, worker string, id uuid.UUID, state string, maxAttempts int, reason string) (string, int, error)
	// ClearAttempts starts a fresh failure budget after a committed step.
	ClearAttempts(ctx context.Context, id uuid.UUID) error
	// NoteFailure appends the failed transition to the event log after a job has
	// given up, so the thread and the history say why.
	NoteFailure(ctx context.Context, id uuid.UUID, from, reason string, attempts int) error
	// Renew extends a lease the worker still holds, reporting false when the
	// lease was lost.
	Renew(ctx context.Context, worker string, id uuid.UUID, state string, lease time.Duration) (bool, error)
	Finish(ctx context.Context, worker string, id uuid.UUID, from string, fin store.ResearchFinish) error
	Approve(ctx context.Context, id uuid.UUID, actor string) error
	Cancel(ctx context.Context, id uuid.UUID, actor string) error
	Get(ctx context.Context, id uuid.UUID) (store.ResearchJob, error)
	Effects(ctx context.Context, id uuid.UUID) (int, error)
	Events(ctx context.Context, id uuid.UUID) (int, error)
}

// StoreBackend is the Postgres backend.
type StoreBackend struct{ Store *store.Store }

func (b StoreBackend) Create(ctx context.Context, owner, question, method string, followUpOf uuid.UUID, focusWorks []string, budget float64, now time.Time) (store.ResearchJob, error) {
	return b.Store.CreateResearchJob(ctx, owner, question, method, followUpOf, focusWorks, budget, now)
}
func (b StoreBackend) Claim(ctx context.Context, worker string, lease time.Duration) (store.ResearchJob, bool, error) {
	return b.Store.ClaimResearchJob(ctx, worker, lease)
}
func (b StoreBackend) ClaimByID(ctx context.Context, id uuid.UUID, worker string, lease time.Duration) (store.ResearchJob, bool, error) {
	return b.Store.ClaimResearchJobByID(ctx, id, worker, lease)
}
func (b StoreBackend) Release(ctx context.Context, worker string, id uuid.UUID) error {
	return b.Store.ReleaseResearchLease(ctx, worker, id)
}
func (b StoreBackend) FailStep(ctx context.Context, worker string, id uuid.UUID, state string, maxAttempts int, reason string) (string, int, error) {
	return b.Store.FailResearchStep(ctx, worker, id, state, maxAttempts, reason)
}
func (b StoreBackend) ClearAttempts(ctx context.Context, id uuid.UUID) error {
	return b.Store.ClearResearchStepAttempts(ctx, id)
}
func (b StoreBackend) NoteFailure(ctx context.Context, id uuid.UUID, from, reason string, attempts int) error {
	return b.Store.NoteResearchFailure(ctx, id, from, reason, attempts)
}
func (b StoreBackend) Renew(ctx context.Context, worker string, id uuid.UUID, state string, lease time.Duration) (bool, error) {
	return b.Store.RenewResearchLease(ctx, worker, id, state, lease)
}
func (b StoreBackend) Finish(ctx context.Context, worker string, id uuid.UUID, from string, fin store.ResearchFinish) error {
	return b.Store.FinishResearchJob(ctx, worker, id, from, fin)
}
func (b StoreBackend) Approve(ctx context.Context, id uuid.UUID, actor string) error {
	return b.Store.ApproveResearchJob(ctx, id, actor)
}
func (b StoreBackend) Cancel(ctx context.Context, id uuid.UUID, actor string) error {
	return b.Store.CancelResearchJob(ctx, id, actor)
}
func (b StoreBackend) Get(ctx context.Context, id uuid.UUID) (store.ResearchJob, error) {
	return b.Store.GetResearchJob(ctx, id)
}
func (b StoreBackend) Effects(ctx context.Context, id uuid.UUID) (int, error) {
	return b.Store.ResearchEffects(ctx, id)
}
func (b StoreBackend) Events(ctx context.Context, id uuid.UUID) (int, error) {
	return b.Store.ResearchEvents(ctx, id)
}

// Engine claims jobs and commits one step at a time.
type Engine struct {
	Backend   Backend
	BudgetUSD float64
	Lease     time.Duration
	// MaxStepAttempts is how many consecutive failures of one state are allowed
	// before the job fails. Zero uses defaultMaxStepAttempts.
	MaxStepAttempts int
	Steps           map[State]Step
	Log             *slog.Logger
	Now             func() time.Time
	// OnFailed is called once when a job gives up, so the thread it belongs to can
	// record that it stopped and why.
	//
	// The engine has no conversation writer and should not grow one: it runs jobs,
	// and a job that is API-only has no thread. The service owns the thread, so it
	// supplies this. Without it a failed job left a thread holding a plan and
	// nothing else, and the plan card offered Start again after a reload because
	// the page had no way to know the job was over.
	OnFailed func(ctx context.Context, job store.ResearchJob, reason string)
}

// Create starts a job in planning.
func (e *Engine) Create(ctx context.Context, owner, question, method string) (store.ResearchJob, error) {
	return e.Backend.Create(ctx, owner, question, method, uuid.Nil, nil, e.BudgetUSD, e.now())
}

// CreateFollowUp starts a job that continues a finished one.
//
// The parent is stored rather than inferred, so the planner knows the new question
// continues a report and the state machine knows it may skip the checkpoint.
func (e *Engine) CreateFollowUp(ctx context.Context, owner, question, method string, parent uuid.UUID, focusWorks []string) (store.ResearchJob, error) {
	return e.Backend.Create(ctx, owner, question, method, parent, focusWorks, e.BudgetUSD, e.now())
}

// Approve lets a human move awaiting_review to harvesting.
func (e *Engine) Approve(ctx context.Context, id uuid.UUID, actor string) error {
	if err := e.Backend.Approve(ctx, id, actor); err != nil {
		return err
	}
	e.transition(id, AwaitingReview, Harvesting, actor)
	return nil
}

// Cancel stops an active job. An in-flight finish then writes nothing.
func (e *Engine) Cancel(ctx context.Context, id uuid.UUID, actor string) error {
	job, err := e.Backend.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := e.Backend.Cancel(ctx, id, actor); err != nil {
		return err
	}
	e.transition(id, State(job.State), Cancelled, actor)
	return nil
}

// RunOnce claims one job, runs its step, and commits the transition.
// ok is false when no job is free. A step error releases the lease and
// commits nothing.
func (e *Engine) RunOnce(ctx context.Context, worker string) (bool, error) {
	job, ok, err := e.Backend.Claim(ctx, worker, e.Lease)
	if err != nil || !ok {
		return false, err
	}
	return e.run(ctx, worker, job)
}

// RunJob steps one specific job. It is what a request uses after creating a
// job, so it never steps an older job belonging to someone else.
func (e *Engine) RunJob(ctx context.Context, worker string, id uuid.UUID) (bool, error) {
	job, ok, err := e.Backend.ClaimByID(ctx, id, worker, e.Lease)
	if err != nil || !ok {
		return false, err
	}
	return e.run(ctx, worker, job)
}

// run executes the claimed step and commits the transition. The lease is
// renewed while the step runs: a step that outlives it would otherwise be
// reclaimed and restarted by the same worker, which is how a slow harvest
// looped forever without ever storing a passage.
func (e *Engine) run(ctx context.Context, worker string, job store.ResearchJob) (bool, error) {
	step := e.Steps[State(job.State)]
	if step == nil {
		// No handler for this state yet. Release it quietly so a worker loop
		// does not log an error every tick for a step a later slice adds.
		_ = e.Backend.Release(context.WithoutCancel(ctx), worker, job.ID)
		return false, nil
	}
	stepCtx, stopHeartbeat := e.keepLease(ctx, worker, job)
	result, err := step(stepCtx, job)
	stopHeartbeat()
	// The step's context is cancelled when the worker is stopped. Releasing
	// the lease has to use a context that is still live, or the job stays
	// leased until the lease expires.
	clean := context.WithoutCancel(ctx)
	if err != nil {
		if ctx.Err() != nil {
			// The worker is shutting down. Release and leave the job alone: a
			// shutdown is not the job's failure, and counting it would spend the
			// budget on deploys.
			_ = e.Backend.Release(clean, worker, job.ID)
			return false, err
		}
		state, attempts, ferr := e.Backend.FailStep(clean, worker, job.ID, job.State, e.maxAttempts(), err.Error())
		if ferr != nil {
			// A lost lease is expected: the job was cancelled, taken over, or
			// already moved on. There is nothing to count and nothing to fail.
			_ = e.Backend.Release(clean, worker, job.ID)
			return false, err
		}
		if state != job.State {
			// The budget is spent and the job is now failed. Record the
			// transition so the thread and the UI can say why.
			e.log().Info("research_job", "outcome", "gave_up", "job_id", job.ID.String(),
				"state", job.State, "attempts", attempts, "error", err.Error())
			e.recordFailure(clean, job, attempts, err)
			return true, err
		}
		e.log().Warn("research_job", "outcome", "retrying", "job_id", job.ID.String(),
			"state", job.State, "attempts", attempts, "max_attempts", e.maxAttempts(), "error", err.Error())
		return false, err
	}
	spend := job.SpendUSD + result.SpendDelta
	evidence := job.Evidence + result.EvidenceDelta
	next := result.Next
	reason := result.Reason
	if spend > job.BudgetUSD {
		next = BudgetRoute(evidence)
		reason = "budget_exhausted"
	}
	rounds := job.ReviewRounds
	if State(job.State) == Reviewing && next == Harvesting {
		rounds = job.ReviewRounds + 1
	}
	if err := Allowed(State(job.State), next, job.ReviewRounds, job.FollowUpOf != uuid.Nil); err != nil {
		_ = e.Backend.Release(clean, worker, job.ID)
		return false, err
	}
	errText := ""
	if next == Failed {
		errText = reason
	}
	if err := e.Backend.Finish(clean, worker, job.ID, job.State, store.ResearchFinish{
		Next: string(next), SpendUSD: spend, Evidence: evidence, ReviewRounds: rounds,
		Reason: reason, Error: errText, Actor: worker, SpendDelta: result.SpendDelta,
		Plan: result.Plan,
	}); err != nil {
		return false, err
	}
	e.transition(job.ID, State(job.State), next, worker)
	// A step that decides to stop the job — budget exhaustion is the common one —
	// commits through Finish rather than failing, so it never reaches
	// recordFailure. Without this the thread of a job that ran out of budget ended
	// on its last progress line, and the plan card offered Start on a dead job.
	if next == Failed && e.OnFailed != nil {
		e.OnFailed(clean, job, reason)
	}
	// The step committed, so its failure budget is spent correctly: the next
	// state starts from zero.
	if err := e.Backend.ClearAttempts(clean, job.ID); err != nil {
		e.log().Warn("research_job", "outcome", "attempts_not_cleared", "job_id", job.ID.String(), "error", err.Error())
	}
	return true, nil
}

// maxAttempts is how many consecutive failures of one state are allowed before
// the job is failed. A step failure is usually deterministic — a bad prompt, an
// output budget too small for the provider, a schema the model cannot satisfy —
// so a third try is not a retry, it is a loop.
func (e *Engine) maxAttempts() int {
	if e.MaxStepAttempts > 0 {
		return e.MaxStepAttempts
	}
	return defaultMaxStepAttempts
}

// defaultMaxStepAttempts is the budget when none is configured.
const defaultMaxStepAttempts = 3

// recordFailure writes the failed transition into the event log, so a job that
// gave up is distinguishable from one that was never claimed. The row was
// already moved to failed by FailStep, which owns the atomic part; this only
// records history and must never undo that decision.
func (e *Engine) recordFailure(ctx context.Context, job store.ResearchJob, attempts int, cause error) {
	reason := cause.Error()
	if reason == "" {
		reason = "step_failed"
	}
	if err := e.Backend.NoteFailure(ctx, job.ID, job.State, reason, attempts); err != nil {
		e.log().Warn("research_job", "outcome", "failure_event_not_written",
			"job_id", job.ID.String(), "attempts", attempts, "error", err.Error())
	}
	if e.OnFailed != nil {
		// The thread records that the job stopped. Without it a reload showed a plan
		// whose Start button returned 409, because nothing on the page said the job
		// was over.
		e.OnFailed(ctx, job, reason)
	}
	e.transition(job.ID, State(job.State), Failed, "worker")
}

func (e *Engine) transition(id uuid.UUID, from, to State, actor string) {
	e.log().Info("research_job", "outcome", "transition", "job_id", id.String(), "from", string(from), "to", string(to), "actor", actor)
}

// keepLease extends the lease while a step runs, at a third of its length. A
// lost lease cancels the step, so a job that was cancelled or taken over stops
// working instead of writing a result nobody owns.
func (e *Engine) keepLease(ctx context.Context, worker string, job store.ResearchJob) (context.Context, func()) {
	lease := e.Lease
	if lease <= 0 {
		lease = 30 * time.Second
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	// Renew at a third of the lease. The floor is 50ms, not a second: a floor
	// longer than the lease would mean the lease expires before the first
	// renewal, which is the failure this heartbeat exists to prevent.
	every := lease / 3
	if every < 50*time.Millisecond {
		every = 50 * time.Millisecond
	}
	go func() {
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-ctx.Done():
				return
			case <-t.C:
				ok, err := e.Backend.Renew(context.WithoutCancel(ctx), worker, job.ID, job.State, lease)
				if err != nil {
					// A transient failure is not fatal: the next tick retries,
					// and the step still finishes or expires on its own.
					continue
				}
				if !ok {
					e.log().Info("research_lease", "outcome", "lost", "job_id", job.ID.String(), "state", job.State)
					cancel()
					return
				}
			}
		}
	}()
	return ctx, func() {
		close(done)
		cancel()
	}
}

func (e *Engine) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	return time.Now()
}

func (e *Engine) log() *slog.Logger {
	if e.Log != nil {
		return e.Log
	}
	return slog.New(slog.DiscardHandler)
}
