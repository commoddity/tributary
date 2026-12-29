// Stored balance readings, so a weekly drop is a delta the app can compute.
package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// BalanceSample is one stored reading.
type BalanceSample struct {
	Provider     string
	Subject      string
	RemainingUSD float64
	Source       string
	ReadAt       time.Time
}

// BalanceDelta is the drop between the oldest reading inside the window and the
// newest one. Known is false when no reading is old enough to compare.
type BalanceDelta struct {
	DropUSD  float64
	Known    bool
	Since    time.Time
	Observed time.Time
}

const balanceSampleRetention = 90 * 24 * time.Hour
const balanceDeltaWindow = 7 * 24 * time.Hour

// RecordBalanceSample stores one reading and prunes readings past the retention.
func (s *Store) RecordBalanceSample(ctx context.Context, in BalanceSample) error {
	if in.ReadAt.IsZero() {
		in.ReadAt = time.Now().UTC()
	}
	q := db.New(s.pool)
	if err := q.InsertBalanceSample(ctx, db.InsertBalanceSampleParams{
		Provider:     in.Provider,
		Subject:      in.Subject,
		RemainingUsd: numericFromUSD(in.RemainingUSD),
		Source:       in.Source,
		ReadAt:       timestampFromTime(in.ReadAt),
	}); err != nil {
		return fmt.Errorf("store: insert balance sample: %w", err)
	}
	if _, err := q.PruneBalanceSamples(ctx, timestampFromTime(in.ReadAt.Add(-balanceSampleRetention))); err != nil {
		return fmt.Errorf("store: prune balance samples: %w", err)
	}
	return nil
}

// LatestBalanceSample returns the newest reading for one provider and subject.
func (s *Store) LatestBalanceSample(ctx context.Context, provider, subject string) (BalanceSample, bool, error) {
	row, err := db.New(s.pool).LatestBalanceSample(ctx, db.LatestBalanceSampleParams{
		Provider: provider, Subject: subject,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return BalanceSample{}, false, nil
	}
	if err != nil {
		return BalanceSample{}, false, fmt.Errorf("store: latest balance sample: %w", err)
	}
	return BalanceSample{
		Provider: row.Provider, Subject: row.Subject,
		RemainingUSD: usdFromNumeric(row.RemainingUsd), Source: row.Source,
		ReadAt: row.ReadAt.Time.UTC(),
	}, true, nil
}

// WeeklyBalanceDelta reports the drop since the oldest reading inside seven days.
func (s *Store) WeeklyBalanceDelta(ctx context.Context, provider, subject string, now time.Time) (BalanceDelta, error) {
	latest, ok, err := s.LatestBalanceSample(ctx, provider, subject)
	if err != nil || !ok {
		return BalanceDelta{}, err
	}
	since := now.Add(-balanceDeltaWindow)
	row, err := db.New(s.pool).BalanceSampleAtOrBefore(ctx, db.BalanceSampleAtOrBeforeParams{
		Provider: provider, Subject: subject, Before: timestampFromTime(since),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return BalanceDelta{Observed: latest.ReadAt}, nil
	}
	if err != nil {
		return BalanceDelta{}, fmt.Errorf("store: balance sample before window: %w", err)
	}
	drop := usdFromNumeric(row.RemainingUsd) - latest.RemainingUSD
	if drop < 0 {
		drop = 0
	}
	return BalanceDelta{
		DropUSD: drop, Known: true,
		Since: row.ReadAt.Time.UTC(), Observed: latest.ReadAt,
	}, nil
}

// LatestBalanceBySubject returns the newest reading per subject for one provider.
func (s *Store) LatestBalanceBySubject(ctx context.Context, provider string, subjects []string) (map[string]BalanceSample, error) {
	out := map[string]BalanceSample{}
	if len(subjects) == 0 {
		return out, nil
	}
	rows, err := db.New(s.pool).LatestBalanceSamples(ctx, db.LatestBalanceSamplesParams{
		Provider: provider, Subjects: subjects,
	})
	if err != nil {
		return nil, fmt.Errorf("store: latest balance samples: %w", err)
	}
	for _, row := range rows {
		out[row.Subject] = BalanceSample{
			Provider: row.Provider, Subject: row.Subject,
			RemainingUSD: usdFromNumeric(row.RemainingUsd), Source: row.Source,
			ReadAt: row.ReadAt.Time.UTC(),
		}
	}
	return out, nil
}

// KeyedSubjects lists every subject holding a key for one provider.
func (s *Store) KeyedSubjects(ctx context.Context, provider string) ([]string, error) {
	out, err := db.New(s.pool).KeyedSubjects(ctx, provider)
	if err != nil {
		return nil, fmt.Errorf("store: keyed subjects: %w", err)
	}
	return out, nil
}

func timestampFromTime(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func numericFromUSD(usd float64) pgtype.Numeric {
	var n pgtype.Numeric
	_ = n.Scan(fmt.Sprintf("%.6f", usd))
	return n
}

func usdFromNumeric(n pgtype.Numeric) float64 {
	f, err := n.Float64Value()
	if err != nil || !f.Valid {
		return 0
	}
	return f.Float64
}
