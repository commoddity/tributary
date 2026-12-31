package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/commoddity/tributary/backend/auth"
	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// reservationMaxAgeSeconds is how long a usage reservation is believed.
const reservationMaxAgeSeconds = 30 * 60

// ResearchSummary is one row of a caller's jobs list.
type ResearchSummary struct {
	ID             uuid.UUID
	Question       string
	State          string
	Method         string
	UpdatedAt      time.Time
	ConversationID uuid.UUID
}

// ResearchJob is one persisted research job. Question is stored and is not
// logged by the engine.
type ResearchJob struct {
	ID           uuid.UUID
	Owner        string
	Question     string
	State        string
	Method       string
	BudgetUSD    float64
	SpendUSD     float64
	ReviewRounds int
	Evidence     int
	Error        string
	RequestID    uuid.UUID
	Plan         []byte
	// PlanRevision is the optimistic-concurrency token the checkpoint hands
	// back and expects next time. Monotonic, so an editor holding an old number
	// is refused rather than silently overwriting a newer plan.
	PlanRevision int
	// FollowUpOf is the finished job this one continues, or uuid.Nil for a first
	// question. A follow-up skips the checkpoint.
	FollowUpOf uuid.UUID
	// FocusWorks are the works the reader pinned to this turn, carried to the planner.
	FocusWorks []string
	// FocusOnly is the reader's choice to search only those works rather than those
	// works as well as the corpus.
	FocusOnly      bool
	FallbackPinned bool
	FallbackReason string
	Scope          JobScope
	Checkpoint     string
}

// JobScope is a job's stored search ceiling. A harvest may narrow inside it and
// must never widen it, and RangeStated separates an explicit "all time" from a
// range the reader never answered.
type JobScope struct {
	IncludeJournalism bool
	NewsMode          string
	Kinds             []string
	PublishedAfter    *time.Time
	PublishedBefore   *time.Time
	RangeStated       bool
}

const (
	NewsAll     = "all"
	NewsOnly    = "only"
	NewsExclude = "exclude"
)

// DefaultScope is what a caller that names no scope gets: every held kind, news
// included, and a stated range. It is a function rather than a zero value
// because this struct's zero value would exclude news outlets.
func DefaultScope() JobScope {
	return JobScope{IncludeJournalism: true, NewsMode: NewsAll, RangeStated: true}
}

func normalizeNewsMode(mode string) string {
	switch mode {
	case NewsOnly, NewsExclude:
		return mode
	default:
		return NewsAll
	}
}

func storedNewsMode(mode string, includeJournalism bool) string {
	read := normalizeNewsMode(mode)
	if read == NewsAll && !includeJournalism {
		return NewsExclude
	}
	return read
}

// ResearchFinish is the transition a worker commits with its step output.
type ResearchFinish struct {
	Next         string
	SpendUSD     float64
	Evidence     int
	ReviewRounds int
	Reason       string
	Error        string
	Actor        string
	SpendDelta   float64
	Plan         []byte
	Checkpoint   string
	// Calls is the step's per-call detail, so the ledger keeps the provider,
	// model and token split rather than one aggregated figure.
	Calls []UsageRecord
}

func (s *Store) CreateResearchJob(ctx context.Context, owner, question, method string, followUpOf uuid.UUID, focusWorks []string, budget float64, now time.Time) (ResearchJob, error) {
	if budget <= 0 {
		return ResearchJob{}, fmt.Errorf("store: research budget must be positive")
	}
	now = now.UTC()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	var out ResearchJob
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		settings, err := q.GetUsageSettings(ctx)
		if err != nil {
			return err
		}
		if !auth.LimitExempt(ctx) {
			n, err := q.CountOwnedResearchJobsSince(ctx, db.CountOwnedResearchJobsSinceParams{
				OwnerSubject: owner, Since: timestamptz(day),
			})
			if err != nil {
				return err
			}
			if int(settings.DailyResearch) > 0 && int(n) >= int(settings.DailyResearch) {
				return &ErrLimitReached{Limit: "daily", ResetAt: day.Add(24 * time.Hour)}
			}
			spend, err := q.SumMonthlySpend(ctx, db.SumMonthlySpendParams{
				Subject: owner, Since: timestamptz(month),
			})
			if err != nil {
				return err
			}
			outstanding, err := q.SumOutstandingReservations(ctx, db.SumOutstandingReservationsParams{
				Subject:       owner,
				Since:         timestamptz(month),
				MaxAgeSeconds: reservationMaxAgeSeconds,
			})
			if err != nil {
				return err
			}
			spendF, err := numericFloat(spend)
			if err != nil {
				return err
			}
			outF, err := numericFloat(outstanding)
			if err != nil {
				return err
			}
			capUSD, err := numericFloat(settings.MonthlyCapUsd)
			if err != nil {
				return err
			}
			if capUSD > 0 && spendF+outF+budget > capUSD {
				return &ErrLimitReached{Limit: "cap", ResetAt: month.AddDate(0, 1, 0)}
			}
		}
		id, req := uuid.New(), uuid.New()
		row, err := q.InsertResearchJob(ctx, db.InsertResearchJobParams{
			ID: pgUUID(id), OwnerSubject: owner, Question: question, Method: method,
			BudgetUsd: numericFromFloat(budget), RequestID: pgUUID(req),
			FollowUpOf: pgUUIDOrNull(followUpOf), FocusWorks: nonNilStrings(focusWorks),
		})
		if err != nil {
			return err
		}
		if err := q.InsertResearchReservation(ctx, db.InsertResearchReservationParams{
			Subject: owner, RequestID: pgUUID(req), EstimateUsd: numericFromFloat(budget),
		}); err != nil {
			return err
		}
		out = researchJob(row.ID, row.OwnerSubject, row.Question, row.State, row.Method, row.BudgetUsd, row.SpendUsd, row.ReviewRounds, row.EvidenceCount, row.Error, row.RequestID, nil)
		out.FollowUpOf = parentJobOf(row.FollowUpOf)
		out.FocusWorks = row.FocusWorks
		out.FocusOnly = row.FocusOnly
		return nil
	})
	if err != nil {
		return ResearchJob{}, err
	}
	return out, nil
}

func (s *Store) SetResearchFocusOnly(ctx context.Context, id uuid.UUID, focusOnly bool) error {
	_, err := s.pool.Exec(ctx,
		"UPDATE research_jobs SET focus_only = $2, updated_at = now() WHERE id = $1",
		pgUUID(id), focusOnly)
	if err != nil {
		return fmt.Errorf("store: set research focus_only: %w", err)
	}
	return nil
}

// SetResearchScope writes the resolved scope a job was created with.
func (s *Store) SetResearchScope(ctx context.Context, id uuid.UUID, scope JobScope) error {
	mode := storedNewsMode(scope.NewsMode, scope.IncludeJournalism)
	err := db.New(s.pool).SetResearchScope(ctx, db.SetResearchScopeParams{
		ID: pgUUID(id), IncludeJournalism: mode != NewsExclude, NewsMode: mode,
		Kinds:           nonNilStrings(scope.Kinds),
		PublishedAfter:  timestamptzOrNull(scope.PublishedAfter),
		PublishedBefore: timestamptzOrNull(scope.PublishedBefore),
		RangeStated:     scope.RangeStated,
	})
	if err != nil {
		return fmt.Errorf("store: set research scope: %w", err)
	}
	return nil
}

func jobScopeOf(includeJournalism bool, newsMode string, kinds []string, after, before pgtype.Timestamptz, rangeStated bool) JobScope {
	mode := storedNewsMode(newsMode, includeJournalism)
	return JobScope{
		IncludeJournalism: mode != NewsExclude, NewsMode: mode, Kinds: kinds,
		PublishedAfter: timestamptzPtr(after), PublishedBefore: timestamptzPtr(before),
		RangeStated: rangeStated,
	}
}

func timestamptzPtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	at := t.Time.UTC()
	return &at
}

func timestamptzOrNull(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}

// ClaimResearchJob leases one runnable job. ok is false when none is free.
func (s *Store) ClaimResearchJob(ctx context.Context, worker string, lease time.Duration) (ResearchJob, bool, error) {
	secs := int32(lease / time.Second)
	if lease < 0 {
		secs = -1
	}
	row, err := db.New(s.pool).ClaimResearchJob(ctx, db.ClaimResearchJobParams{LeaseSeconds: secs, Worker: worker})
	if errors.Is(err, pgx.ErrNoRows) {
		return ResearchJob{}, false, nil
	}
	if err != nil {
		return ResearchJob{}, false, err
	}
	job := researchJob(row.ID, row.OwnerSubject, row.Question, row.State, row.Method, row.BudgetUsd, row.SpendUsd, row.ReviewRounds, row.EvidenceCount, row.Error, row.RequestID, row.Plan)
	job.FollowUpOf = parentJobOf(row.FollowUpOf)
	job.FocusWorks = row.FocusWorks
	job.FocusOnly = row.FocusOnly
	job.FallbackPinned = row.FallbackPinned
	job.FallbackReason = row.FallbackReason
	job.Scope = jobScopeOf(row.IncludeJournalism, row.NewsMode, row.Kinds, row.PublishedAfter, row.PublishedBefore, row.RangeStated)
	job.Checkpoint = row.Checkpoint
	return job, true, nil
}

// ClaimResearchJobByID leases one specific runnable job. It is what a caller
// uses to step the job it just created, rather than whichever job is oldest.
func (s *Store) ClaimResearchJobByID(ctx context.Context, id uuid.UUID, worker string, lease time.Duration) (ResearchJob, bool, error) {
	secs := int32(lease / time.Second)
	row, err := db.New(s.pool).ClaimResearchJobByID(ctx, db.ClaimResearchJobByIDParams{
		LeaseSeconds: secs, Worker: worker, ID: pgUUID(id),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ResearchJob{}, false, nil
	}
	if err != nil {
		return ResearchJob{}, false, err
	}
	job := researchJob(row.ID, row.OwnerSubject, row.Question, row.State, row.Method, row.BudgetUsd, row.SpendUsd, row.ReviewRounds, row.EvidenceCount, row.Error, row.RequestID, row.Plan)
	job.FollowUpOf = parentJobOf(row.FollowUpOf)
	job.FocusWorks = row.FocusWorks
	job.FocusOnly = row.FocusOnly
	job.FallbackPinned = row.FallbackPinned
	job.FallbackReason = row.FallbackReason
	job.Scope = jobScopeOf(row.IncludeJournalism, row.NewsMode, row.Kinds, row.PublishedAfter, row.PublishedBefore, row.RangeStated)
	job.Checkpoint = row.Checkpoint
	return job, true, nil
}

// ReleaseResearchLease drops a lease without changing state, so a failed step
// commits nothing and the job can be claimed again.
func (s *Store) ReleaseResearchLease(ctx context.Context, worker string, id uuid.UUID) error {
	return db.New(s.pool).ReleaseResearchLease(ctx, db.ReleaseResearchLeaseParams{ID: pgUUID(id), LeasedBy: worker})
}

func (s *Store) RenewResearchLease(ctx context.Context, worker string, id uuid.UUID, state string, lease time.Duration) (bool, error) {
	secs := int32(lease / time.Second)
	n, err := db.New(s.pool).RenewResearchLease(ctx, db.RenewResearchLeaseParams{
		LeaseSeconds: secs, ID: pgUUID(id), Worker: worker, State: state,
	})
	if err != nil {
		return false, err
	}
	return n == 1, nil
}

// FinishResearchJob commits the step output, the event, and the effect row
// together. A lost race or a cancel that landed first writes nothing.
func (s *Store) FinishResearchJob(ctx context.Context, worker string, id uuid.UUID, from string, fin ResearchFinish) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		n, err := q.FinishResearchJob(ctx, db.FinishResearchJobParams{
			NextState: fin.Next, SpendUsd: numericFromFloat(fin.SpendUSD),
			EvidenceCount: int32(fin.Evidence), ReviewRounds: int32(fin.ReviewRounds),
			Error: fin.Error, ID: pgUUID(id), FromState: from, Worker: worker,
			Checkpoint: fin.Checkpoint,
		})
		if err != nil || n != 1 {
			return err
		}
		if len(fin.Plan) > 0 {
			if err := q.SetResearchPlan(ctx, db.SetResearchPlanParams{ID: pgUUID(id), Plan: fin.Plan}); err != nil {
				return err
			}
		}
		seq, err := writeResearchEvent(ctx, q, id, from, fin.Next, fin.Actor, fin.Reason)
		if err != nil {
			return err
		}
		if err := q.InsertResearchEffect(ctx, db.InsertResearchEffectParams{
			JobID: pgUUID(id), State: from, Sequence: seq,
		}); err != nil {
			return err
		}
		job, err := q.GetResearchJob(ctx, pgUUID(id))
		if err != nil {
			return err
		}
		if fin.SpendDelta <= 0 {
			return q.DeleteResearchReservation(ctx, job.RequestID)
		}
		jobIDText := pgtype.Text{String: uuidFromPg(job.ID).String(), Valid: true}
		for _, call := range fin.Calls {
			if err := q.InsertUsageEvent(ctx, db.InsertUsageEventParams{
				Subject: job.OwnerSubject, Kind: "research", RequestID: job.RequestID,
				JobID: jobIDText, Provider: call.Provider, Model: call.Model,
				InputTokens:       int32(call.Usage.InputTokens),
				OutputTokens:      int32(call.Usage.OutputTokens),
				ReasoningTokens:   int32(call.Usage.ReasoningTokens),
				CachedInputTokens: int32(call.Usage.CachedInputTokens),
				CostUsd:           numericFromFloat(call.CostUSD),
				RouteReason:       call.RouteReason,
			}); err != nil {
				return err
			}
		}
		if len(fin.Calls) == 0 {
			if err := q.InsertUsageEvent(ctx, db.InsertUsageEventParams{
				Subject: job.OwnerSubject, Kind: "research", RequestID: job.RequestID,
				JobID: jobIDText, CostUsd: numericFromFloat(fin.SpendDelta),
			}); err != nil {
				return err
			}
		}
		return q.DeleteResearchReservation(ctx, job.RequestID)
	})
}

// RecordPlanSpend writes the ledger rows a plan edit's model calls cost, so the spend
// counts against the monthly cap. It takes no reservation, so the caller's edit is
// never refused for budget after the reader has already saved it.
func (s *Store) RecordPlanSpend(ctx context.Context, subject string, jobID uuid.UUID, records []UsageRecord) error {
	if len(records) == 0 {
		return nil
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		requestID := uuid.New()
		for _, rec := range records {
			if err := q.InsertUsageEvent(ctx, db.InsertUsageEventParams{
				Subject: subject, Kind: "research", RequestID: pgUUID(requestID),
				JobID:    pgtype.Text{String: jobID.String(), Valid: true},
				Provider: rec.Provider, Model: rec.Model,
				InputTokens:       int32(rec.Usage.InputTokens),
				OutputTokens:      int32(rec.Usage.OutputTokens),
				ReasoningTokens:   int32(rec.Usage.ReasoningTokens),
				CachedInputTokens: int32(rec.Usage.CachedInputTokens),
				CostUsd:           numericFromFloat(rec.CostUSD),
				RouteReason:       rec.RouteReason,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

// ApproveResearchJob moves awaiting_review to harvesting, or back to planning
// when the job was stopped before a plan was stored.
func (s *Store) ApproveResearchJob(ctx context.Context, id uuid.UUID, actor string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		job, err := q.GetResearchJob(ctx, pgUUID(id))
		if err != nil {
			return err
		}
		n, err := q.ApproveResearchJob(ctx, pgUUID(id))
		if err != nil || n != 1 {
			return err
		}
		to := "harvesting"
		switch {
		case job.Checkpoint == CheckpointPostHarvest:
			to = "writing"
		case len(job.Plan) == 0:
			to = "planning"
		}
		_, err = writeResearchEvent(ctx, q, id, job.State, to, actor, "")
		return err
	})
}

// CancelResearchJob cancels any active job and releases its reservation.
func (s *Store) CancelResearchJob(ctx context.Context, id uuid.UUID, actor string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		job, err := q.GetResearchJob(ctx, pgUUID(id))
		if err != nil {
			return err
		}
		n, err := q.CancelResearchJob(ctx, pgUUID(id))
		if err != nil || n != 1 {
			return err
		}
		if _, err := writeResearchEvent(ctx, q, id, job.State, "cancelled", actor, ""); err != nil {
			return err
		}
		return q.DeleteResearchReservation(ctx, job.RequestID)
	})
}

// StopResearchJob returns an active job to review, preserving completed
// harvests and evidence so an unchanged plan resumes where it left off.
func (s *Store) StopResearchJob(ctx context.Context, id uuid.UUID, actor string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		job, err := q.GetResearchJob(ctx, pgUUID(id))
		if err != nil {
			return err
		}
		n, err := q.StopResearchJob(ctx, pgUUID(id))
		if err != nil || n != 1 {
			return err
		}
		_, err = writeResearchEvent(ctx, q, id, job.State, "awaiting_review", actor, "")
		return err
	})
}

const CheckpointPostHarvest = "post_harvest"

// SetResearchCheckpoint records or clears the pause marker on a job.
func (s *Store) SetResearchCheckpoint(ctx context.Context, id uuid.UUID, checkpoint string) error {
	if err := db.New(s.pool).SetResearchCheckpoint(ctx, db.SetResearchCheckpointParams{
		ID: pgUUID(id), Checkpoint: checkpoint,
	}); err != nil {
		return fmt.Errorf("store: set research checkpoint: %w", err)
	}
	return nil
}

// ClearResearchCheckpoint discards harvests, evidence and round counters for a
// stopped job that the reader wants to start fresh.
func (s *Store) ClearResearchCheckpoint(ctx context.Context, id uuid.UUID) error {
	return db.New(s.pool).ClearResearchCheckpoint(ctx, pgUUID(id))
}

// ListResearchJobs returns the owner's jobs, newest first.
func (s *Store) ListResearchJobs(ctx context.Context, owner string, limit int) ([]ResearchSummary, error) {
	rows, err := db.New(s.pool).ListResearchJobs(ctx, db.ListResearchJobsParams{
		OwnerSubject: owner, RowLimit: int32(limit),
	})
	if err != nil {
		return nil, err
	}
	out := make([]ResearchSummary, len(rows))
	for i, row := range rows {
		out[i] = ResearchSummary{
			ID: uuidFromPg(row.ID), Question: row.Question, State: row.State,
			Method: row.Method, UpdatedAt: row.UpdatedAt.Time,
			ConversationID: uuidFromPg(row.ConversationID),
		}
	}
	return out, nil
}

func (s *Store) UpdateResearchPlan(
	ctx context.Context, id uuid.UUID, expectedRevision int, plan []byte, method string,
) (ResearchJob, error) {
	job, err := s.GetResearchJob(ctx, id)
	if err != nil {
		return ResearchJob{}, err
	}
	if job.State != "awaiting_review" {
		return ResearchJob{}, ErrWrongState
	}
	next, err := db.New(s.pool).UpdateResearchPlanAwaitingReview(ctx, db.UpdateResearchPlanAwaitingReviewParams{
		Plan: plan, Method: method, ID: pgUUID(id), ExpectedRevision: int32(expectedRevision),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		// The WHERE clause matched nothing: either the revision moved under us or
		// the state left awaiting_review between the read and the write. Both are
		// "your copy is stale", which is what the caller needs to know.
		return ResearchJob{}, ErrStalePlan
	}
	if err != nil {
		return ResearchJob{}, err
	}
	job.Plan = plan
	if method != "" {
		job.Method = method
	}
	job.PlanRevision = int(next)
	return job, nil
}

// SetPlanForTest stores a plan on a job without the checkpoint's version
// guard. It exists so a proof can start from a known plan; product code never
// calls it.
func (s *Store) SetPlanForTest(ctx context.Context, id uuid.UUID, plan []byte) error {
	if _, err := s.pool.Exec(ctx, "UPDATE research_jobs SET plan = $1::jsonb WHERE id = $2", plan, pgUUID(id)); err != nil {
		return err
	}
	return nil
}

// ExecForTest runs one statement for test setup and cleanup. Product code
// never calls it.
func (s *Store) ExecForTest(ctx context.Context, sql string, args ...any) (int64, error) {
	tag, err := s.pool.Exec(ctx, sql, args...)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (s *Store) FailResearchStep(ctx context.Context, worker string, id uuid.UUID, state string, maxAttempts int, reason string) (string, int, error) {
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	row, err := db.New(s.pool).RecordResearchStepFailure(ctx, db.RecordResearchStepFailureParams{
		State: state, MaxAttempts: int32(maxAttempts), Reason: reason,
		ID: pgUUID(id), Worker: worker,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", 0, ErrResearchLeaseLost
		}
		return "", 0, fmt.Errorf("store: record step failure: %w", err)
	}
	return row.State, int(row.Attempts), nil
}

// NoteResearchFailure appends a failed transition to the event log.
func (s *Store) NoteResearchFailure(ctx context.Context, id uuid.UUID, from, reason string, attempts int) error {
	details, err := json.Marshal(map[string]any{"reason": reason, "attempts": attempts})
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		seq, err := q.NextResearchEventSequence(ctx, pgUUID(id))
		if err != nil {
			return err
		}
		return q.InsertResearchEvent(ctx, db.InsertResearchEventParams{
			JobID: pgUUID(id), Sequence: seq, FromState: from, ToState: "failed",
			Actor: "worker", Details: details,
		})
	})
}

// ClearResearchStepAttempts starts a fresh failure budget after a committed
// step, so a later state is not judged by an earlier state's mistakes.
func (s *Store) ClearResearchStepAttempts(ctx context.Context, id uuid.UUID) error {
	if err := db.New(s.pool).ClearResearchStepAttempts(ctx, pgUUID(id)); err != nil {
		return fmt.Errorf("store: clear step attempts: %w", err)
	}
	return nil
}

// ResearchEffects is how many step outputs have been committed for the job.
func (s *Store) ResearchEffects(ctx context.Context, id uuid.UUID) (int, error) {
	n, err := db.New(s.pool).CountResearchEffects(ctx, pgUUID(id))
	return int(n), err
}

// ResearchEvents is how many transitions have been committed for the job.
func (s *Store) ResearchEvents(ctx context.Context, id uuid.UUID) (int, error) {
	n, err := db.New(s.pool).CountResearchEvents(ctx, pgUUID(id))
	return int(n), err
}

// GetResearchJob reads one job.
func (s *Store) GetResearchJob(ctx context.Context, id uuid.UUID) (ResearchJob, error) {
	row, err := db.New(s.pool).GetResearchJob(ctx, pgUUID(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return ResearchJob{}, ErrResearchJobNotFound
	}
	if err != nil {
		return ResearchJob{}, err
	}
	job := researchJob(row.ID, row.OwnerSubject, row.Question, row.State, row.Method, row.BudgetUsd, row.SpendUsd, row.ReviewRounds, row.EvidenceCount, row.Error, row.RequestID, nil)
	job.Plan = row.Plan
	job.PlanRevision = int(row.PlanRevision)
	job.FollowUpOf = parentJobOf(row.FollowUpOf)
	job.FocusWorks = row.FocusWorks
	job.FocusOnly = row.FocusOnly
	job.FallbackPinned = row.FallbackPinned
	job.FallbackReason = row.FallbackReason
	job.Scope = jobScopeOf(row.IncludeJournalism, row.NewsMode, row.Kinds, row.PublishedAfter, row.PublishedBefore, row.RangeStated)
	job.Checkpoint = row.Checkpoint
	return job, nil
}

// SetResearchFallbackPinned records whether later calls on this job start on the
// fallback hop and why.
func (s *Store) SetResearchFallbackPinned(ctx context.Context, id uuid.UUID, pinned bool, reason string) error {
	if err := db.New(s.pool).SetResearchFallbackPinned(ctx, db.SetResearchFallbackPinnedParams{
		ID: pgUUID(id), FallbackPinned: pinned, FallbackReason: reason,
	}); err != nil {
		return fmt.Errorf("store: set research fallback pin: %w", err)
	}
	return nil
}

// writeResearchEvent appends one transition and returns the sequence it used.
func writeResearchEvent(ctx context.Context, q *db.Queries, id uuid.UUID, from, to, actor, reason string) (int32, error) {
	seq, err := q.NextResearchEventSequence(ctx, pgUUID(id))
	if err != nil {
		return 0, err
	}
	details := []byte(`{}`)
	if reason != "" {
		raw, err := json.Marshal(map[string]string{"reason": reason})
		if err != nil {
			return 0, err
		}
		details = raw
	}
	if err := q.InsertResearchEvent(ctx, db.InsertResearchEventParams{
		JobID: pgUUID(id), Sequence: seq, FromState: from, ToState: to, Actor: actor, Details: details,
	}); err != nil {
		return 0, err
	}
	return seq, nil
}

func researchJob(id pgtype.UUID, owner, question, state, method string, budget, spend pgtype.Numeric, rounds, evidence int32, errText string, request pgtype.UUID, plan []byte) ResearchJob {
	budgetF, _ := numericFloat(budget)
	spendF, _ := numericFloat(spend)
	return ResearchJob{
		ID: uuidFromPg(id), Owner: owner, Question: question, State: state, Method: method,
		BudgetUSD: budgetF, SpendUSD: spendF, ReviewRounds: int(rounds), Evidence: int(evidence),
		Error: errText, RequestID: uuidFromPg(request), Plan: plan,
	}
}

// followUpOf is the parent job id when the row names one, and uuid.Nil otherwise.
func parentJobOf(id pgtype.UUID) uuid.UUID {
	if !id.Valid {
		return uuid.Nil
	}
	return uuidFromPg(id)
}

// pgUUIDOrNull encodes uuid.Nil as SQL NULL, which is what "a first question" means.
func pgUUIDOrNull(id uuid.UUID) pgtype.UUID {
	if id == uuid.Nil {
		return pgtype.UUID{}
	}
	return pgUUID(id)
}

// SourceQuery is what a picker asks for: the words, the media types it may show, the
// works already chosen, and which page it wants.
type SourceQuery struct {
	Text     string
	Kinds    []string
	Excluded []string
	Page     int
	PerPage  int
}

// SourcePage is one page of a work search with the totals it was drawn from. Total
// excludes the reader's own choices; Matched includes them, so a picker can tell "no
// such work" from "you already chose every match".
type SourcePage struct {
	Works   []DocumentTitle
	Total   int
	Matched int
}

func (s *Store) SearchDocuments(ctx context.Context, q SourceQuery) (SourcePage, error) {
	text := strings.TrimSpace(q.Text)
	if text == "" {
		return SourcePage{}, nil
	}
	per := q.PerPage
	if per <= 0 || per > maxSourceSearch {
		per = maxSourceSearch
	}
	page := max(q.Page, 1)
	offset := (page - 1) * per
	q2 := db.New(s.pool)
	total, err := q2.CountSourceMatches(ctx, db.CountSourceMatchesParams{
		Q: text, Kinds: q.Kinds, Excluded: q.Excluded,
	})
	if err != nil {
		return SourcePage{}, fmt.Errorf("store: count documents: %w", err)
	}
	rows, err := q2.SearchDocuments(ctx, db.SearchDocumentsParams{
		Q: text, Kinds: q.Kinds, Excluded: q.Excluded,
		RowLimit: int32(per), RowOffset: int32(offset),
	})
	if err != nil {
		return SourcePage{}, fmt.Errorf("store: search documents: %w", err)
	}
	out := make([]DocumentTitle, 0, len(rows))
	for _, row := range rows {
		out = append(out, DocumentTitle{
			ID: row.ID, Title: row.Title, Author: row.Authors,
			Year: int(row.PublishedYear), Kind: row.Kind, SourceName: row.SourceName,
			CanonicalURL: row.CanonicalUrl, MediaURL: row.MediaUrl,
		})
	}
	return SourcePage{Works: out, Total: int(total.Total), Matched: int(total.Matched)}, nil
}

// maxSourceSearch is the page size a work search returns. The picker pages through
// the rest rather than pretending the first page is the library.
const maxSourceSearch = 20

// DocumentTitle is one titled work the corpus holds.
type DocumentTitle struct {
	ID     int64
	Title  string
	Author []string
	// Year is the publication year the corpus records, or 0 when unknown.
	Year         int
	Kind         string
	SourceName   string
	CanonicalURL string
	MediaURL     string
}

// ResolveDocumentTitles maps each title the plan named to the document that is that work.
func (s *Store) ResolveDocumentTitles(ctx context.Context, titles []string) (map[string]DocumentTitle, error) {
	out := make(map[string]DocumentTitle, len(titles))
	q := db.New(s.pool)
	for _, title := range titles {
		title = strings.TrimSpace(title)
		if title == "" {
			continue
		}
		row, err := q.ResolveDocumentByTitle(ctx, title)
		switch {
		case err == nil:
			out[title] = DocumentTitle{
				ID: row.ID, Title: row.Title, Author: row.Authors, Year: int(row.PublishedYear),
				Kind: row.Kind, CanonicalURL: row.CanonicalUrl, MediaURL: row.MediaUrl,
			}
			continue
		case !errors.Is(err, pgx.ErrNoRows):
			return nil, fmt.Errorf("store: resolve title %q: %w", title, err)
		}
		candidates, err := q.MatchDocumentByTitleSubstring(ctx, db.MatchDocumentByTitleSubstringParams{
			Title: title, RowLimit: 2,
		})
		if err != nil {
			return nil, fmt.Errorf("store: match title %q: %w", title, err)
		}
		if len(candidates) != 1 {
			continue
		}
		out[title] = DocumentTitle{
			ID: candidates[0].ID, Title: candidates[0].Title,
			Author: candidates[0].Authors, Year: int(candidates[0].PublishedYear),
			Kind: candidates[0].Kind, CanonicalURL: candidates[0].CanonicalUrl, MediaURL: candidates[0].MediaUrl,
		}
	}
	return out, nil
}
