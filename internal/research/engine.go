package research

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/internal/store"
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
	Create(ctx context.Context, owner, question, method string, budget float64, now time.Time) (store.ResearchJob, error)
	Claim(ctx context.Context, worker string, lease time.Duration) (store.ResearchJob, bool, error)
	// ClaimByID leases one specific job, so a caller steps the job it created
	// rather than whichever job happens to be oldest.
	ClaimByID(ctx context.Context, id uuid.UUID, worker string, lease time.Duration) (store.ResearchJob, bool, error)
	Release(ctx context.Context, worker string, id uuid.UUID) error
	Finish(ctx context.Context, worker string, id uuid.UUID, from string, fin store.ResearchFinish) error
	Approve(ctx context.Context, id uuid.UUID, actor string) error
	Cancel(ctx context.Context, id uuid.UUID, actor string) error
	Get(ctx context.Context, id uuid.UUID) (store.ResearchJob, error)
	Effects(ctx context.Context, id uuid.UUID) (int, error)
	Events(ctx context.Context, id uuid.UUID) (int, error)
}

// StoreBackend is the Postgres backend.
type StoreBackend struct{ Store *store.Store }

func (b StoreBackend) Create(ctx context.Context, owner, question, method string, budget float64, now time.Time) (store.ResearchJob, error) {
	return b.Store.CreateResearchJob(ctx, owner, question, method, budget, now)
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
	Steps     map[State]Step
	Log       *slog.Logger
	Now       func() time.Time
}

// Create starts a job in planning.
func (e *Engine) Create(ctx context.Context, owner, question, method string) (store.ResearchJob, error) {
	return e.Backend.Create(ctx, owner, question, method, e.BudgetUSD, e.now())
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

// run executes the claimed step and commits the transition.
func (e *Engine) run(ctx context.Context, worker string, job store.ResearchJob) (bool, error) {
	step := e.Steps[State(job.State)]
	if step == nil {
		// No handler for this state yet. Release it quietly so a worker loop
		// does not log an error every tick for a step a later slice adds.
		_ = e.Backend.Release(context.WithoutCancel(ctx), worker, job.ID)
		return false, nil
	}
	result, err := step(ctx, job)
	// The step's context is cancelled when the worker is stopped. Releasing
	// the lease has to use a context that is still live, or the job stays
	// leased until the lease expires.
	clean := context.WithoutCancel(ctx)
	if err != nil {
		_ = e.Backend.Release(clean, worker, job.ID)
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
	if err := Allowed(State(job.State), next, job.ReviewRounds); err != nil {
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
	return true, nil
}

func (e *Engine) transition(id uuid.UUID, from, to State, actor string) {
	e.log().Info("research_job", "outcome", "transition", "job_id", id.String(), "from", string(from), "to", string(to), "actor", actor)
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
