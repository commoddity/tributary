package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/commoddity/tributary/internal/store/db"
)

// ErrResearchJobNotFound is a missing research job.
var ErrResearchJobNotFound = errors.New("store: research job not found")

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
func (s *Store) CreateResearchJob(ctx context.Context, owner, question, method string, budget float64, now time.Time) (ResearchJob, error) {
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
		outstanding, err := q.SumOutstandingReservations(ctx, timestamptz(month))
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
		})
		if err != nil {
			return err
		}
		if err := q.InsertResearchReservation(ctx, db.InsertResearchReservationParams{
			Subject: owner, RequestID: pgUUID(req), EstimateUsd: numericFromFloat(budget),
		}); err != nil {
			return err
		}
		out = researchJob(row.ID, row.OwnerSubject, row.Question, row.State, row.Method, row.BudgetUsd, row.SpendUsd, row.ReviewRounds, row.EvidenceCount, row.Error, row.RequestID)
		return nil
	})
	if err != nil {
		return ResearchJob{}, err
	}
	return out, nil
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
	return researchJob(row.ID, row.OwnerSubject, row.Question, row.State, row.Method, row.BudgetUsd, row.SpendUsd, row.ReviewRounds, row.EvidenceCount, row.Error, row.RequestID), true, nil
}

// ReleaseResearchLease drops a lease without changing state, so a failed step
// commits nothing and the job can be claimed again.
func (s *Store) ReleaseResearchLease(ctx context.Context, worker string, id uuid.UUID) error {
	return db.New(s.pool).ReleaseResearchLease(ctx, db.ReleaseResearchLeaseParams{ID: pgUUID(id), LeasedBy: worker})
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
		if err := writeResearchEvent(ctx, q, id, from, fin.Next, fin.Actor, fin.Reason); err != nil {
			return err
		}
		if err := q.InsertResearchEffect(ctx, db.InsertResearchEffectParams{JobID: pgUUID(id), State: from}); err != nil {
			return err
		}
		if fin.SpendDelta <= 0 {
			return nil
		}
		job, err := q.GetResearchJob(ctx, pgUUID(id))
		if err != nil {
			return err
		}
		return q.InsertUsageEvent(ctx, db.InsertUsageEventParams{
			Subject: job.OwnerSubject, Kind: "research", RequestID: job.RequestID,
			JobID:   pgtype.Text{String: uuidFromPg(job.ID).String(), Valid: true},
			CostUsd: numericFromFloat(fin.SpendDelta),
		})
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
		if err := writeResearchEvent(ctx, q, id, job.State, "cancelled", actor, ""); err != nil {
			return err
		}
		return q.DeleteResearchReservation(ctx, job.RequestID)
	})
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
	job := researchJob(row.ID, row.OwnerSubject, row.Question, row.State, row.Method, row.BudgetUsd, row.SpendUsd, row.ReviewRounds, row.EvidenceCount, row.Error, row.RequestID)
	job.Plan = row.Plan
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
		return writeResearchEvent(ctx, q, id, from, to, actor, reason)
	})
}

func writeResearchEvent(ctx context.Context, q *db.Queries, id uuid.UUID, from, to, actor, reason string) error {
	seq, err := q.NextResearchEventSequence(ctx, pgUUID(id))
	if err != nil {
		return err
	}
	details := []byte(`{}`)
	if reason != "" {
		raw, err := json.Marshal(map[string]string{"reason": reason})
		if err != nil {
			return err
		}
		details = raw
	}
	return q.InsertResearchEvent(ctx, db.InsertResearchEventParams{
		JobID: pgUUID(id), Sequence: seq, FromState: from, ToState: to, Actor: actor, Details: details,
	})
}

func researchJob(id pgtype.UUID, owner, question, state, method string, budget, spend pgtype.Numeric, rounds, evidence int32, errText string, request pgtype.UUID) ResearchJob {
	budgetF, _ := numericFloat(budget)
	spendF, _ := numericFloat(spend)
	return ResearchJob{
		ID: uuidFromPg(id), Owner: owner, Question: question, State: state, Method: method,
		BudgetUSD: budgetF, SpendUSD: spendF, ReviewRounds: int(rounds), Evidence: int(evidence),
		Error: errText, RequestID: uuidFromPg(request),
	}
}
