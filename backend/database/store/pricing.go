// The month's bill folded per user, and one user's jobs for that month.
package store

import (
	"context"
	"fmt"
	"time"

	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// UserPricing is one user's month-to-date bill, folded from the ledger.
type UserPricing struct {
	Subject           string
	SpendUSD          float64
	InputTokens       int
	CachedInputTokens int
	OutputTokens      int
	ReasoningTokens   int
	ByKind            map[string]float64
	ByMethod          map[string]float64
	ByProvider        map[string]float64
	RouteReasons      map[string]int
}

// JobPricing is one of a user's jobs for the month. It never carries the question.
type JobPricing struct {
	ID             string
	Method         string
	SpendUSD       float64
	State          string
	FallbackPinned bool
	FallbackReason string
	CreatedAt      time.Time
}

// MonthPricing folds every subject's ledger rows since monthStart in one query.
func (s *Store) MonthPricing(ctx context.Context, monthStart time.Time) ([]UserPricing, error) {
	rows, err := db.New(s.pool).MonthPricingRows(ctx, timestamptz(monthStart))
	if err != nil {
		return nil, fmt.Errorf("store: month pricing: %w", err)
	}
	order := make([]string, 0, len(rows))
	bySubject := make(map[string]*UserPricing, len(rows))
	for _, row := range rows {
		user, ok := bySubject[row.Subject]
		if !ok {
			user = &UserPricing{
				Subject:      row.Subject,
				ByKind:       map[string]float64{},
				ByMethod:     map[string]float64{},
				ByProvider:   map[string]float64{},
				RouteReasons: map[string]int{},
			}
			bySubject[row.Subject] = user
			order = append(order, row.Subject)
		}
		user.SpendUSD += row.CostUsd
		user.InputTokens += int(row.InputTokens)
		user.CachedInputTokens += int(row.CachedInputTokens)
		user.OutputTokens += int(row.OutputTokens)
		user.ReasoningTokens += int(row.ReasoningTokens)
		user.ByKind[row.Kind] += row.CostUsd
		user.ByMethod[row.Method] += row.CostUsd
		user.ByProvider[row.Provider+"/"+row.Model] += row.CostUsd
		if row.RouteReason != "" {
			user.RouteReasons[row.RouteReason]++
		}
	}
	out := make([]UserPricing, 0, len(order))
	for _, subject := range order {
		out = append(out, *bySubject[subject])
	}
	return out, nil
}

// MonthJobsForSubject lists one user's jobs since monthStart, newest first.
func (s *Store) MonthJobsForSubject(ctx context.Context, subject string, monthStart time.Time) ([]JobPricing, error) {
	rows, err := db.New(s.pool).MonthJobsForSubject(ctx, db.MonthJobsForSubjectParams{
		OwnerSubject: subject, Since: timestamptz(monthStart),
	})
	if err != nil {
		return nil, fmt.Errorf("store: month jobs: %w", err)
	}
	out := make([]JobPricing, 0, len(rows))
	for _, row := range rows {
		out = append(out, JobPricing{
			ID: uuidFromPg(row.ID).String(), Method: row.Method, SpendUSD: row.SpendUsd,
			State: row.State, FallbackPinned: row.FallbackPinned,
			FallbackReason: row.FallbackReason, CreatedAt: row.CreatedAt.Time.UTC(),
		})
	}
	return out, nil
}
