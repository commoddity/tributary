package store

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/commoddity/tributary/backend/database/sqlc"
	"github.com/commoddity/tributary/backend/model"
)

// ErrLimitReached reports a refused reservation and which limit refused it.
type ErrLimitReached struct {
	// Limit is "daily" or "cap".
	Limit string
	// ResetAt is when the refusing limit resets, in UTC.
	ResetAt time.Time
}

func (e *ErrLimitReached) Error() string { return "usage: limit reached: " + e.Limit }

// ReserveRequest is one admission attempt before a model call.
type ReserveRequest struct {
	Subject       string
	Kind          string
	RequestID     uuid.UUID
	DailyLimit    int
	MonthlyCapUSD float64
	EstimateUSD   float64
	// DayStart and MonthStart are the current UTC accounting windows.
	DayStart, MonthStart time.Time
}

// Reservation is an admitted reservation.
type Reservation struct {
	ID        uuid.UUID
	Subject   string
	Kind      string
	RequestID uuid.UUID
}

// UsageRecord is one settled model call.
type UsageRecord struct {
	Provider       string
	Model          string
	Usage          model.Usage
	CostUSD        float64
	ConversationID *uuid.UUID
	JobID          string
	RouteReason    string
}

// SettleRequest writes the settled records and frees the reservation.
type SettleRequest struct {
	Subject   string
	Kind      string
	RequestID uuid.UUID
	Records   []UsageRecord
}

// UsageSettings is the single instance-wide settings row.
type UsageSettings struct {
	DailyQuick    int
	DailyResearch int
	MonthlyCapUSD float64
}

// advisory lock keys: the instance cap is always taken before a subject day,
// so two transactions can never deadlock on them.
const (
	usageCapLock       = "tributary:usage_cap"
	usageSubjectPrefix = "tributary:usage_day:"
)

// Settings returns the instance usage settings.
func (s *Store) Settings(ctx context.Context) (UsageSettings, error) {
	row, err := db.New(s.pool).GetUsageSettings(ctx)
	if err != nil {
		return UsageSettings{}, fmt.Errorf("store: usage settings: %w", err)
	}
	capUSD, err := numericFloat(row.MonthlyCapUsd)
	if err != nil {
		return UsageSettings{}, fmt.Errorf("store: usage settings: %w", err)
	}
	return UsageSettings{
		DailyQuick:    int(row.DailyQuick),
		DailyResearch: int(row.DailyResearch),
		MonthlyCapUSD: capUSD,
	}, nil
}

// Reserve admits one request or returns *ErrLimitReached.
func (s *Store) Reserve(ctx context.Context, req ReserveRequest) (Reservation, error) {
	var out Reservation
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", usageCapLock); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", usageSubjectPrefix+req.Subject); err != nil {
			return err
		}
		row, err := db.New(tx).ReserveUsage(ctx, db.ReserveUsageParams{
			Subject:     req.Subject,
			Kind:        req.Kind,
			RequestID:   pgUUID(req.RequestID),
			EstimateUsd: numericFromFloat(req.EstimateUSD),
			DailyLimit:  int64(req.DailyLimit),
			MonthStart:  timestamptz(req.MonthStart),
			MonthlyCap:  numericFromFloat(req.MonthlyCapUSD),
			DayStart:    timestamptz(req.DayStart),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return s.limitRefusal(ctx, tx, req)
		}
		if err != nil {
			return err
		}
		out = Reservation{ID: uuidFromPg(row.ID), Subject: row.Subject, Kind: row.Kind, RequestID: req.RequestID}
		return nil
	})
	if err != nil {
		return Reservation{}, err
	}
	return out, nil
}

// limitRefusal names which guard refused the reservation.
func (s *Store) limitRefusal(ctx context.Context, tx pgx.Tx, req ReserveRequest) error {
	q := db.New(tx)
	count, err := q.CountDailyQuickRequests(ctx, db.CountDailyQuickRequestsParams{
		Subject: req.Subject, Since: timestamptz(req.DayStart),
	})
	if err != nil {
		return err
	}
	if req.DailyLimit > 0 && int(count) >= req.DailyLimit {
		return &ErrLimitReached{Limit: "daily", ResetAt: nextUTCMidnight(req.DayStart)}
	}
	return &ErrLimitReached{Limit: "cap", ResetAt: firstOfNextMonth(req.MonthStart)}
}

// Settle writes one event per model call and deletes the reservation.
func (s *Store) Settle(ctx context.Context, req SettleRequest) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		for _, rec := range req.Records {
			var conversationID pgtype.UUID
			if rec.ConversationID != nil {
				conversationID = pgUUID(*rec.ConversationID)
			}
			var jobID pgtype.Text
			if rec.JobID != "" {
				jobID = pgtype.Text{String: rec.JobID, Valid: true}
			}
			if err := q.InsertUsageEvent(ctx, db.InsertUsageEventParams{
				Subject:           req.Subject,
				Kind:              req.Kind,
				RequestID:         pgUUID(req.RequestID),
				ConversationID:    conversationID,
				JobID:             jobID,
				Provider:          rec.Provider,
				Model:             rec.Model,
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
		return q.DeleteUsageReservation(ctx, pgUUID(req.RequestID))
	})
}

// Release deletes a reservation without writing an event.
func (s *Store) Release(ctx context.Context, requestID uuid.UUID) error {
	return db.New(s.pool).DeleteUsageReservation(ctx, pgUUID(requestID))
}

// DailyQuickRequests counts distinct answered questions for a subject since dayStart.
func (s *Store) DailyQuickRequests(ctx context.Context, subject string, dayStart time.Time) (int, error) {
	count, err := db.New(s.pool).CountDailyQuickRequests(ctx, db.CountDailyQuickRequestsParams{
		Subject: subject, Since: timestamptz(dayStart),
	})
	return int(count), err
}

// CountOwnedResearchJobsSince returns how many research jobs subject started since since.
func (s *Store) CountOwnedResearchJobsSince(ctx context.Context, subject string, since time.Time) (int, error) {
	count, err := db.New(s.pool).CountOwnedResearchJobsSince(ctx, db.CountOwnedResearchJobsSinceParams{
		OwnerSubject: subject, Since: timestamptz(since),
	})
	return int(count), err
}

// CountOwnedResearchJobs returns every research job subject has ever started.
func (s *Store) CountOwnedResearchJobs(ctx context.Context, subject string) (int, error) {
	count, err := db.New(s.pool).CountOwnedResearchJobs(ctx, subject)
	return int(count), err
}

// SaveSettings writes the single settings row. The limiter reads it through its
// short cache, so a change applies without a restart.
func (s *Store) SaveSettings(ctx context.Context, in UsageSettings) error {
	return db.New(s.pool).UpdateUsageSettings(ctx, db.UpdateUsageSettingsParams{
		DailyQuick:    int32(in.DailyQuick),
		DailyResearch: int32(in.DailyResearch),
		MonthlyCapUsd: numericFromFloat(in.MonthlyCapUSD),
	})
}

// DailyCountsBySubject returns each subject's distinct answered questions since
// dayStart, in one query so the admin user list never becomes N+1.
func (s *Store) DailyCountsBySubject(ctx context.Context, dayStart time.Time) (map[string]int, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT subject, count(DISTINCT request_id)::bigint
		   FROM usage_events
		  WHERE kind = 'quick' AND created_at >= $1
		  GROUP BY subject`, timestamptz(dayStart))
	if err != nil {
		return nil, fmt.Errorf("store: daily counts: %w", err)
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var subject string
		var count int64
		if err := rows.Scan(&subject, &count); err != nil {
			return nil, fmt.Errorf("store: daily counts: %w", err)
		}
		out[subject] = int(count)
	}
	return out, rows.Err()
}

// MonthlySpend sums one subject's settled spend since monthStart.
func (s *Store) MonthlySpend(ctx context.Context, monthStart time.Time, subject string) (float64, error) {
	v, err := db.New(s.pool).SumMonthlySpend(ctx, db.SumMonthlySpendParams{
		Subject: subject, Since: timestamptz(monthStart),
	})
	if err != nil {
		return 0, err
	}
	return numericFloat(v)
}

// OutstandingReservations sums one subject's live reservations since monthStart.
func (s *Store) OutstandingReservations(ctx context.Context, monthStart time.Time, subject string) (float64, error) {
	v, err := db.New(s.pool).SumOutstandingReservations(ctx, db.SumOutstandingReservationsParams{
		Subject:       subject,
		Since:         timestamptz(monthStart),
		MaxAgeSeconds: reservationMaxAgeSeconds,
	})
	if err != nil {
		return 0, err
	}
	return numericFloat(v)
}

// MonthlySpendBySubject sums each subject's settled spend since monthStart in one
// query so the admin user list never becomes N+1.
func (s *Store) MonthlySpendBySubject(ctx context.Context, monthStart time.Time) (map[string]float64, error) {
	return s.groupedFloat(ctx, "monthly spend by subject",
		`SELECT subject, COALESCE(sum(cost_usd), 0)::numeric
		   FROM usage_events
		  WHERE created_at >= $1
		  GROUP BY subject`, timestamptz(monthStart))
}

// OutstandingReservationsBySubject sums each subject's live reservations since
// monthStart in one query.
func (s *Store) OutstandingReservationsBySubject(ctx context.Context, monthStart time.Time) (map[string]float64, error) {
	return s.groupedFloat(ctx, "outstanding by subject",
		`SELECT subject, COALESCE(sum(estimate_usd), 0)::numeric
		   FROM usage_reservations
		  WHERE created_at >= $1
		    AND created_at >= now() - make_interval(secs => $2)
		  GROUP BY subject`, timestamptz(monthStart), reservationMaxAgeSeconds)
}

func (s *Store) groupedFloat(ctx context.Context, op, sql string, args ...any) (map[string]float64, error) {
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("store: %s: %w", op, err)
	}
	defer rows.Close()
	out := map[string]float64{}
	for rows.Next() {
		var subject string
		var total pgtype.Numeric
		if err := rows.Scan(&subject, &total); err != nil {
			return nil, fmt.Errorf("store: %s: %w", op, err)
		}
		f, err := numericFloat(total)
		if err != nil {
			return nil, fmt.Errorf("store: %s: %w", op, err)
		}
		out[subject] = f
	}
	return out, rows.Err()
}

// numericFromFloat converts USD to the 6-decimal numeric the ledger stores.
// pgtype.Numeric.Scan does not accept a float64, so scale to micro-units.
func numericFromFloat(v float64) pgtype.Numeric {
	scaled := int64(math.Round(v * 1_000_000))
	return pgtype.Numeric{Int: big.NewInt(scaled), Exp: -6, Valid: true}
}

func numericFloat(n pgtype.Numeric) (float64, error) {
	f, err := n.Float64Value()
	if err != nil {
		return 0, err
	}
	return f.Float64, nil
}

func timestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}

// nextUTCMidnight returns the first instant after t that is 00:00 UTC.
func nextUTCMidnight(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1)
}

// firstOfNextMonth returns 00:00 UTC on the first day of the month after t.
func firstOfNextMonth(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, 1, 0)
}

// JobUsage is one settled ledger row belonging to a research job.
type JobUsage struct {
	Kind        string
	Provider    string
	Model       string
	Usage       model.Usage
	CostUSD     float64
	RouteReason string
	CreatedAt   time.Time
}

// UsageByJob lists one job's settled calls, oldest first.
func (s *Store) UsageByJob(ctx context.Context, jobID uuid.UUID) ([]JobUsage, error) {
	rows, err := db.New(s.pool).ListUsageByJob(ctx, pgtype.Text{String: jobID.String(), Valid: true})
	if err != nil {
		return nil, fmt.Errorf("usage by job: %w", err)
	}
	out := make([]JobUsage, 0, len(rows))
	for _, row := range rows {
		out = append(out, JobUsage{
			Kind: row.Kind, Provider: row.Provider, Model: row.Model,
			Usage: model.Usage{
				InputTokens: int(row.InputTokens), OutputTokens: int(row.OutputTokens),
				ReasoningTokens: int(row.ReasoningTokens), CachedInputTokens: int(row.CachedInputTokens),
			},
			CostUSD:     row.CostUsd,
			RouteReason: row.RouteReason,
			CreatedAt:   row.CreatedAt.Time.UTC(),
		})
	}
	return out, nil
}
