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

	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// reservationMaxAgeSeconds is how long a usage reservation is believed.
//
// A reservation holds cap headroom while a request is in flight and is deleted
// when the request settles. One that outlives the longest possible request is a
// leak: nothing will ever delete it, and counting it against the monthly cap
// makes later requests fail for spending that never happened. Thirty minutes is
// twice the research job's fifteen-minute wall-time ceiling, so a live request is
// never discounted.
const reservationMaxAgeSeconds = 30 * 60

// ErrResearchJobNotFound is a missing research job.
var ErrResearchJobNotFound = errors.New("store: research job not found")

// ErrResearchLeaseLost reports that a worker tried to record a step failure for
// a job it no longer holds, or one that has already moved on.
var ErrResearchLeaseLost = errors.New("store: research lease lost")

// ErrStalePlan means the plan changed since the caller read it.
var ErrStalePlan = errors.New("store: research plan is stale")

// ErrWrongState means the job is not in a state that accepts this write.
var ErrWrongState = errors.New("store: research job is in the wrong state")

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
	FocusOnly bool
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
}

// CreateResearchJob inserts a planning job and reserves its budget against
// the monthly cap. The daily research count is jobs this subject already
// created today. The count is not refunded if the job is later cancelled.
//
// followUpOf names the finished job this question continues, or uuid.Nil for a first
// question. A follow-up skips the checkpoint.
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
		n, err := q.CountOwnedResearchJobsSince(ctx, db.CountOwnedResearchJobsSinceParams{
			OwnerSubject: owner, Since: timestamptz(day),
		})
		if err != nil {
			return err
		}
		if int(n) >= int(settings.DailyResearch) {
			return &ErrLimitReached{Limit: "daily", ResetAt: day.Add(24 * time.Hour)}
		}
		spend, err := q.SumMonthlySpend(ctx, timestamptz(month))
		if err != nil {
			return err
		}
		// Only reservations young enough to belong to a request still running.
		// A reservation outlives its job when nothing settles it — a crash, or a
		// job row deleted by hand — and counting those forever is how a $20 cap
		// came to be exhausted by $41.75 of reservations nobody had spent.
		outstanding, err := q.SumOutstandingReservations(ctx, db.SumOutstandingReservationsParams{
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
		if capUSD <= 0 || spendF+outF+budget > capUSD {
			return &ErrLimitReached{Limit: "cap", ResetAt: month.AddDate(0, 1, 0)}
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

// SetResearchFocusOnly records the reader's choice to confine a job's search to the
// works it names.
//
// A separate statement rather than a parameter on CreateResearchJob: the column defaults
// to false, which is every existing job's behaviour, and only the request that carries
// the switch needs to set it.
func (s *Store) SetResearchFocusOnly(ctx context.Context, id uuid.UUID, focusOnly bool) error {
	_, err := s.pool.Exec(ctx,
		"UPDATE research_jobs SET focus_only = $2, updated_at = now() WHERE id = $1",
		pgUUID(id), focusOnly)
	if err != nil {
		return fmt.Errorf("store: set research focus_only: %w", err)
	}
	return nil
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
	return job, true, nil
}

// ReleaseResearchLease drops a lease without changing state, so a failed step
// commits nothing and the job can be claimed again.
func (s *Store) ReleaseResearchLease(ctx context.Context, worker string, id uuid.UUID) error {
	return db.New(s.pool).ReleaseResearchLease(ctx, db.ReleaseResearchLeaseParams{ID: pgUUID(id), LeasedBy: worker})
}

// RenewResearchLease extends a lease the worker still holds. It reports false
// when the lease was lost (the job was cancelled, or another worker took it),
// so the caller can stop working on a job it no longer owns.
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
		// Keyed on the transition, not the state: the review loop re-enters
		// writing, and keying on the state made that second commit fail, which
		// wedged the job in writing and retried it forever.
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
			// Nothing was spent, so the reservation is the only thing holding
			// headroom. Release it even though there is no cost to record.
			return q.DeleteResearchReservation(ctx, job.RequestID)
		}
		if err := q.InsertUsageEvent(ctx, db.InsertUsageEventParams{
			Subject: job.OwnerSubject, Kind: "research", RequestID: job.RequestID,
			JobID:   pgtype.Text{String: uuidFromPg(job.ID).String(), Valid: true},
			CostUsd: numericFromFloat(fin.SpendDelta),
		}); err != nil {
			return err
		}
		// Release the reservation once the real cost is recorded.
		//
		// A reservation holds headroom while a request runs; once the spend is in
		// usage_events the reservation is a double count. It was only ever deleted
		// on cancel, so every finished job kept holding its own budget forever:
		// twenty-five awaiting-review jobs and eleven done ones held $23 against a
		// $20 cap, and no later request could be created. A reservation that
		// outlives its job protects nothing and blocks everything.
		return q.DeleteResearchReservation(ctx, job.RequestID)
	})
}

// ApproveResearchJob moves awaiting_review to harvesting.
func (s *Store) ApproveResearchJob(ctx context.Context, id uuid.UUID, actor string) error {
	return moveResearch(ctx, s, id, func(q *db.Queries) (int64, string, string, error) {
		n, err := q.ApproveResearchJob(ctx, pgUUID(id))
		return n, "awaiting_review", "harvesting", err
	}, actor, "")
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

// UpdateResearchPlan replaces a plan awaiting review, guarded by the revision the
// caller read. A different stored revision is ErrStalePlan.
//
// method is passed explicitly rather than parsed out of the JSON: the column and the JSON are
// separate truths to the API, and a revised plan used to leave the column on the old method.
// expectedRevision is the integer the reader was given, not the plan prompt's metadata string,
// which is constant for a job's life and so could never catch a concurrent edit.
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

// FailResearchStep records one failed step in a state and fails the job when the
// budget for that state is spent.
//
// The returned state says what happened: still runnable, or failed. A
// deterministic failure used to retry forever because a step error released the
// lease and committed nothing, so nothing ever counted the attempts. The count
// is per state because the review loop re-enters writing, and is reset by the
// next successful step.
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
			// The lease was lost or the state moved. Nothing to count, and the
			// caller must not treat this as a job failure.
			return "", 0, ErrResearchLeaseLost
		}
		return "", 0, fmt.Errorf("store: record step failure: %w", err)
	}
	return row.State, int(row.Attempts), nil
}

// NoteResearchFailure appends a failed transition to the event log.
//
// FailStep has already moved the row to failed; this records why, so the history
// can distinguish a job that gave up from one that was never claimed. It is
// deliberately separate from the state change: if the log write fails, the job
// stays failed rather than reverting.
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
	return job, nil
}

type researchMover func(q *db.Queries) (int64, string, string, error)

func moveResearch(ctx context.Context, s *Store, id uuid.UUID, move researchMover, actor, reason string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		n, from, to, err := move(q)
		if err != nil || n != 1 {
			return err
		}
		_, err = writeResearchEvent(ctx, q, id, from, to, actor, reason)
		return err
	})
}

// writeResearchEvent appends one transition and returns the sequence it used.
// The sequence is the idempotency key for the step's effect, so it is returned
// rather than recomputed: two reads of max+1 inside one transaction would agree,
// but a second transaction would not.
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

// SearchDocuments finds works whose title contains q, for the plan
// checkpoint's Sources control.
//
// It is a substring match, unlike ResolveDocumentTitles: that one scopes a
// sub-question to a work the question named, where a fuzzy hit would silently
// scope to the wrong book. Here the reader picks from a list and a wrong hit is
// visible.
func (s *Store) SearchDocuments(ctx context.Context, query string, limit int) ([]DocumentTitle, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	if limit <= 0 || limit > maxSourceSearch {
		limit = maxSourceSearch
	}
	rows, err := db.New(s.pool).SearchDocumentsByTitle(ctx, db.SearchDocumentsByTitleParams{
		Q: query, RowLimit: int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("store: search documents: %w", err)
	}
	out := make([]DocumentTitle, 0, len(rows))
	for _, row := range rows {
		out = append(out, DocumentTitle{
			ID: row.ID, Title: row.Title, Author: row.Authors,
			Year: int(row.PublishedYear), Kind: row.Kind, SourceName: row.SourceName,
		})
	}
	return out, nil
}

// maxSourceSearch bounds a title search. The picker shows a short list; more
// than this is a query the reader should narrow rather than scroll.
const maxSourceSearch = 20

// DocumentTitle is one titled work the corpus holds.
type DocumentTitle struct {
	ID     int64
	Title  string
	Author []string
	// Year is the publication year the corpus records, or 0 when unknown.
	Year int
	// Kind and SourceName disambiguate two works sharing a title, which a bare
	// title list cannot.
	Kind       string
	SourceName string
}

// ResolveDocumentTitles maps each title the plan named to the document that is that work.
//
// A question naming a book should be answered from the book, not from the articles about
// it. An exact case-insensitive match is tried first, then a substring match accepted only
// when exactly one document matches: a model that has never seen the corpus shortens a
// title to the part a person says aloud, and an exact-only rule dropped that work entirely
// — never scoped, never read, cited once while the card promised two.
//
// Uniqueness is what keeps this safe. A substring matching two works is not a resolution,
// and the search scope is the one place a wrong pick is invisible. Author and year come
// from the document row, not the plan: the model names the work, the corpus knows when it
// was published.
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
			}
			continue
		case !errors.Is(err, pgx.ErrNoRows):
			return nil, fmt.Errorf("store: resolve title %q: %w", title, err)
		}
		// No exact match. Try the shortened form the plan used.
		candidates, err := q.MatchDocumentByTitleSubstring(ctx, db.MatchDocumentByTitleSubstringParams{
			Title: title, RowLimit: 2,
		})
		if err != nil {
			return nil, fmt.Errorf("store: match title %q: %w", title, err)
		}
		if len(candidates) != 1 {
			// None means the corpus does not hold it; more than one means the
			// short title is ambiguous. Both leave it unresolved, which keeps the
			// search corpus-wide rather than pointed at a guess.
			continue
		}
		out[title] = DocumentTitle{
			ID: candidates[0].ID, Title: candidates[0].Title,
			Author: candidates[0].Authors, Year: int(candidates[0].PublishedYear),
		}
	}
	return out, nil
}
