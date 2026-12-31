package research

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/usage"
)

var _ jobStopper = (*Engine)(nil)

// EvalOwnerPrefix marks a research job owned by an evaluation run rather than a person.
// Evaluation jobs pay through the instance key, so their owner is never a subject.
const EvalOwnerPrefix = "eval-"

// IsEvalOwner reports whether owner names an evaluation run.
func IsEvalOwner(owner string) bool {
	return strings.HasPrefix(owner, EvalOwnerPrefix)
}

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
	Checkpoint    string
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
	SetCheckpoint(ctx context.Context, id uuid.UUID, checkpoint string) error
	SetScope(ctx context.Context, id uuid.UUID, scope store.JobScope) error
	SetFallbackPinned(ctx context.Context, id uuid.UUID, pinned bool, reason string) error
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
func (b StoreBackend) SetCheckpoint(ctx context.Context, id uuid.UUID, checkpoint string) error {
	return b.Store.SetResearchCheckpoint(ctx, id, checkpoint)
}
func (b StoreBackend) Cancel(ctx context.Context, id uuid.UUID, actor string) error {
	return b.Store.CancelResearchJob(ctx, id, actor)
}
func (b StoreBackend) Stop(ctx context.Context, id uuid.UUID, actor string) error {
	return b.Store.StopResearchJob(ctx, id, actor)
}
func (b StoreBackend) SetScope(ctx context.Context, id uuid.UUID, scope store.JobScope) error {
	return b.Store.SetResearchScope(ctx, id, scope)
}
func (b StoreBackend) SetFallbackPinned(ctx context.Context, id uuid.UUID, pinned bool, reason string) error {
	return b.Store.SetResearchFallbackPinned(ctx, id, pinned, reason)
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
	// StepTimeout bounds one state's work. A provider that stops sending would
	// otherwise hold the lease until it expires, and a caller waiting on the job
	// sees a stall rather than a failure.
	StepTimeout time.Duration
	Prices      model.PriceTable
	// MaxStepAttempts is how many consecutive failures of one state are allowed
	// before the job fails. Zero uses defaultMaxStepAttempts.
	MaxStepAttempts int
	Steps           map[State]Step
	Log             *slog.Logger
	Now             func() time.Time
	OnFailed        func(ctx context.Context, job store.ResearchJob, reason string)
	OnDone          func(ctx context.Context, job store.ResearchJob)
	ReviewCaps      *ReviewCaps

	mu     sync.Mutex
	active map[uuid.UUID]*activeStep
}

type activeStep struct {
	cancel  context.CancelFunc
	aborted bool
}

// Create starts a first question. FocusWorks travel with it: a reader who pins a book
// to the question gets a plan that names it, exactly as a follow-up does.
func (e *Engine) Create(ctx context.Context, owner, question, method string, focusWorks []string) (store.ResearchJob, error) {
	return e.Backend.Create(ctx, owner, question, method, uuid.Nil, focusWorks, e.BudgetUSD, e.now())
}

// CreateFollowUp starts a job that continues a finished one.
//
// The parent is stored rather than inferred, so the planner knows the new question
// continues a report and the state machine knows it may skip the checkpoint.
func (e *Engine) CreateFollowUp(ctx context.Context, owner, question, method string, parent uuid.UUID, focusWorks []string) (store.ResearchJob, error) {
	return e.Backend.Create(ctx, owner, question, method, parent, focusWorks, e.BudgetUSD, e.now())
}

// Approve lets a human move awaiting_review to harvesting. A job that was
// stopped while planning goes back to planning to retry the planner.
func (e *Engine) Approve(ctx context.Context, id uuid.UUID, actor string) error {
	job, err := e.Backend.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := e.Backend.Approve(ctx, id, actor); err != nil {
		return err
	}
	to := Harvesting
	switch {
	case job.Checkpoint == store.CheckpointPostHarvest:
		to = Writing
	case len(job.Plan) == 0:
		to = Planning
	}
	e.transition(id, AwaitingReview, to, actor)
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
	e.abort(id)
	e.transition(id, State(job.State), Cancelled, actor)
	return nil
}

type jobStopper interface {
	Stop(ctx context.Context, id uuid.UUID, actor string) error
}

// Stop returns an active job to review, keeping its plan editable. An in-flight
// step is cancelled immediately rather than waiting for its lease to expire.
func (e *Engine) Stop(ctx context.Context, id uuid.UUID, actor string) error {
	stopper, ok := e.Backend.(jobStopper)
	if !ok {
		return ErrStopUnsupported
	}
	job, err := e.Backend.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := stopper.Stop(ctx, id, actor); err != nil {
		return err
	}
	e.abort(id)
	e.transition(id, State(job.State), AwaitingReview, actor)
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

func (e *Engine) run(ctx context.Context, worker string, job store.ResearchJob) (bool, error) {
	step := e.Steps[State(job.State)]
	if step == nil {
		_ = e.Backend.Release(context.WithoutCancel(ctx), worker, job.ID)
		return false, nil
	}
	stepCtx, stopHeartbeat := e.keepLease(ctx, worker, job)
	e.trackActive(job.ID, stopHeartbeat)
	defer e.untrackActive(job.ID)
	calls := &usage.Recorder{}
	if !model.IsSubjectless(stepCtx) && !IsEvalOwner(job.Owner) {
		stepCtx = model.WithSubject(stepCtx, job.Owner)
	}
	hold := fallbackHoldFor(job)
	stepCtx = model.WithFallbackHold(stepCtx, hold)
	stepCtx, stopDeadline := e.withStepDeadline(stepCtx)
	recordCtx := usage.WithRecorder(stepCtx, calls)
	result, err := runStepWithDeadline(stepCtx, recordCtx, step, job)
	stopDeadline()
	stopHeartbeat()
	clean := context.WithoutCancel(ctx)
	e.persistFallbackHold(clean, job, hold)
	var billed []store.UsageRecord
	if err == nil {
		spend, priced, cerr := e.costCalls(calls.Records())
		if cerr != nil {
			err = cerr
		} else {
			result.SpendDelta += spend
			billed = priced
		}
	}
	if err != nil {
		if ctx.Err() != nil || e.aborted(job.ID) {
			_ = e.Backend.Release(clean, worker, job.ID)
			return false, err
		}
		state, attempts, ferr := e.Backend.FailStep(clean, worker, job.ID, job.State, e.maxAttemptsFor(err), err.Error())
		if ferr != nil {
			_ = e.Backend.Release(clean, worker, job.ID)
			return false, err
		}
		if state != job.State {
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
		directDone := next == Done && job.Method == simpleRetrievalMethod
		if !directDone {
			next = BudgetRoute(State(job.State), evidence)
			reason = "budget_exhausted"
		}
	}
	rounds := job.ReviewRounds
	if State(job.State) == Reviewing && (next == Harvesting || next == Writing) {
		rounds = job.ReviewRounds + 1
	}
	checkpoint := job.Checkpoint
	if result.Checkpoint != "" {
		checkpoint = result.Checkpoint
	}
	if err := AllowedWithCheckpoint(job.Method, State(job.State), next, job.ReviewRounds, job.FollowUpOf != uuid.Nil, e.caps(), checkpoint); err != nil {
		e.log().Error("research_job", "outcome", "illegal_transition", "job_id", job.ID.String(),
			"from", job.State, "to", next, "error", err.Error())
		return e.settleFailed(clean, worker, job, spend, evidence, rounds, result.SpendDelta, err)
	}
	errText := ""
	if next == Failed {
		errText = reason
	}
	if err := e.Backend.Finish(clean, worker, job.ID, job.State, store.ResearchFinish{
		Next: string(next), SpendUSD: spend, Evidence: evidence, ReviewRounds: rounds,
		Reason: reason, Error: errText, Actor: worker, SpendDelta: result.SpendDelta,
		Plan: result.Plan, Checkpoint: result.Checkpoint, Calls: billed,
	}); err != nil {
		return false, err
	}
	e.transition(job.ID, State(job.State), next, worker)
	if next == Failed && e.OnFailed != nil {
		e.OnFailed(clean, job, reason)
	}
	if next == Done && e.OnDone != nil {
		doneJob := job
		doneJob.State = string(Done)
		doneJob.ReviewRounds = rounds
		doneJob.SpendUSD = spend
		e.OnDone(clean, doneJob)
	}
	if err := e.Backend.ClearAttempts(clean, job.ID); err != nil {
		e.log().Warn("research_job", "outcome", "attempts_not_cleared", "job_id", job.ID.String(), "error", err.Error())
	}
	return true, nil
}

// settleFailed commits a failed step after a post-step transition was refused, so
// the observed spend is recorded and the job cannot be re-claimed in its old state.
func (e *Engine) settleFailed(ctx context.Context, worker string, job store.ResearchJob, spend float64, evidence, rounds int, spendDelta float64, cause error) (bool, error) {
	if err := e.Backend.Finish(ctx, worker, job.ID, job.State, store.ResearchFinish{
		Next: string(Failed), SpendUSD: spend, Evidence: evidence, ReviewRounds: rounds,
		Reason: "illegal_transition", Error: cause.Error(), Actor: worker, SpendDelta: spendDelta,
	}); err != nil {
		_ = e.Backend.Release(ctx, worker, job.ID)
		return false, err
	}
	e.transition(job.ID, State(job.State), Failed, worker)
	if e.OnFailed != nil {
		e.OnFailed(ctx, job, "illegal_transition")
	}
	return false, cause
}

func (e *Engine) caps() ReviewCaps {
	if e.ReviewCaps != nil {
		return *e.ReviewCaps
	}
	return DefaultReviewCaps()
}

func (e *Engine) maxAttempts() int {
	if e.MaxStepAttempts > 0 {
		return e.MaxStepAttempts
	}
	return defaultMaxStepAttempts
}

func (e *Engine) maxAttemptsFor(err error) int {
	if errors.Is(err, ErrPlanOffTopic) || errors.Is(err, ErrWrongShape) {
		return 1
	}
	return e.maxAttempts()
}

// defaultMaxStepAttempts is the budget when none is configured.
const defaultMaxStepAttempts = 3

func (e *Engine) costCalls(records []model.UsageRecord) (float64, []store.UsageRecord, error) {
	var total float64
	out := make([]store.UsageRecord, 0, len(records))
	for _, rec := range records {
		billed, err := e.Prices.Bill(rec.Usage, rec.Provider, rec.Model, rec.At)
		if err != nil {
			return 0, nil, fmt.Errorf("research: step spend: %w", err)
		}
		total += billed.USD
		out = append(out, store.UsageRecord{
			Provider: rec.Provider, Model: rec.Model, Usage: rec.Usage, CostUSD: billed.USD,
			RouteReason: rec.RouteReason,
		})
	}
	return total, out, nil
}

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
		e.OnFailed(ctx, job, reason)
	}
	e.transition(job.ID, State(job.State), Failed, "worker")
}

func (e *Engine) trackActive(id uuid.UUID, cancel context.CancelFunc) {
	if cancel == nil {
		return
	}
	e.mu.Lock()
	if e.active == nil {
		e.active = make(map[uuid.UUID]*activeStep)
	}
	e.active[id] = &activeStep{cancel: cancel}
	e.mu.Unlock()
}

// StepTimeout bounds one state's work when none is configured.
//
// Above model.CallTimeout so a single slow call can finish, and above the harvest's
// own 8-minute wall time so that bound is the one that fires first.
const StepTimeout = 20 * time.Minute

func runStepWithDeadline(deadlineCtx, stepCtx context.Context, step Step, job store.ResearchJob) (StepResult, error) {
	type outcome struct {
		result StepResult
		err    error
	}
	done := make(chan outcome, 1)
	go func() {
		result, err := step(stepCtx, job)
		done <- outcome{result: result, err: err}
	}()
	select {
	case got := <-done:
		return got.result, got.err
	case <-deadlineCtx.Done():
		return StepResult{}, deadlineCtx.Err()
	}
}

func (e *Engine) withStepDeadline(ctx context.Context) (context.Context, context.CancelFunc) {
	limit := e.StepTimeout
	if limit <= 0 {
		limit = StepTimeout
	}
	return context.WithTimeout(ctx, limit)
}

func fallbackHoldFor(job store.ResearchJob) *model.FallbackHold {
	return &model.FallbackHold{Question: job.Question, Pinned: job.FallbackPinned, Reason: job.FallbackReason}
}

func (e *Engine) persistFallbackHold(ctx context.Context, job store.ResearchJob, hold *model.FallbackHold) {
	if hold == nil || !hold.IsPinned() || job.FallbackPinned {
		return
	}
	if err := e.Backend.SetFallbackPinned(ctx, job.ID, true, hold.RouteReason()); err != nil && e.Log != nil {
		e.Log.Warn("research_job", "outcome", "failure", "operation", "fallback_pin", "job_id", job.ID.String())
	}
}

func (e *Engine) untrackActive(id uuid.UUID) {
	e.mu.Lock()
	delete(e.active, id)
	e.mu.Unlock()
}

func (e *Engine) abort(id uuid.UUID) {
	e.mu.Lock()
	step := e.active[id]
	if step != nil {
		step.aborted = true
	}
	e.mu.Unlock()
	if step != nil && step.cancel != nil {
		step.cancel()
	}
}

func (e *Engine) aborted(id uuid.UUID) bool {
	e.mu.Lock()
	step := e.active[id]
	aborted := step != nil && step.aborted
	e.mu.Unlock()
	return aborted
}

func (e *Engine) transition(id uuid.UUID, from, to State, actor string) {
	e.log().Info("research_job", "outcome", "transition", "job_id", id.String(), "from", string(from), "to", string(to), "actor", actor)
}

func (e *Engine) keepLease(ctx context.Context, worker string, job store.ResearchJob) (context.Context, func()) {
	lease := e.Lease
	if lease <= 0 {
		lease = 30 * time.Second
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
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
