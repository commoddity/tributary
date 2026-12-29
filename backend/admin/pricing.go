// The admin pricing reads: every user's month-to-date bill, and one user's jobs.
package admin

import (
	"context"
	"net/http"
	"sort"
	"time"

	"github.com/commoddity/tributary/backend/database/store"
)

// PricingReader reads the month's folded bill and one user's jobs for it.
type PricingReader interface {
	MonthPricing(ctx context.Context, monthStart time.Time) ([]store.UserPricing, error)
	MonthJobsForSubject(ctx context.Context, subject string, monthStart time.Time) ([]store.JobPricing, error)
}

// PricingAdapter adapts *store.Store to PricingReader.
type PricingAdapter struct{ Store *store.Store }

func (a PricingAdapter) MonthPricing(ctx context.Context, monthStart time.Time) ([]store.UserPricing, error) {
	return a.Store.MonthPricing(ctx, monthStart)
}

func (a PricingAdapter) MonthJobsForSubject(ctx context.Context, subject string, monthStart time.Time) ([]store.JobPricing, error) {
	return a.Store.MonthJobsForSubject(ctx, subject, monthStart)
}

type pricingUserJSON struct {
	Subject           string             `json:"subject"`
	Email             string             `json:"email"`
	SpendUSD          float64            `json:"spend_usd"`
	OutstandingUSD    float64            `json:"outstanding_usd"`
	InputTokens       int                `json:"input_tokens"`
	CachedInputTokens int                `json:"cached_input_tokens"`
	OutputTokens      int                `json:"output_tokens"`
	ReasoningTokens   int                `json:"reasoning_tokens"`
	ByKind            map[string]float64 `json:"by_kind"`
	ByMethod          map[string]float64 `json:"by_method"`
	ByProvider        map[string]float64 `json:"by_provider"`
	RouteReasons      map[string]int     `json:"route_reasons"`
}

type pricingJobJSON struct {
	ID             string  `json:"id"`
	Method         string  `json:"method"`
	SpendUSD       float64 `json:"spend_usd"`
	State          string  `json:"state"`
	FallbackPinned bool    `json:"fallback_pinned"`
	FallbackReason string  `json:"fallback_reason,omitempty"`
	CreatedAt      string  `json:"created_at"`
}

func (h *handler) getPricing(w http.ResponseWriter, r *http.Request) {
	if h.deps.Pricing == nil {
		writeError(w, http.StatusServiceUnavailable, "pricing_unavailable", "the pricing reader is not configured")
		return
	}
	month := startOfUTCMonth(time.Now())
	users, err := h.deps.Pricing.MonthPricing(r.Context(), month)
	if err != nil {
		h.internalError(w, r, "month_pricing", err)
		return
	}
	emails, err := h.emailBySubject(r)
	if err != nil {
		h.providerError(w, r, "list_users", err)
		return
	}
	outstanding, err := h.deps.Usage.OutstandingReservationsBySubject(r.Context(), month)
	if err != nil {
		h.internalError(w, r, "outstanding", err)
		return
	}
	rows := make([]pricingUserJSON, 0, len(users))
	for _, u := range users {
		rows = append(rows, pricingUserJSON{
			Subject: u.Subject, Email: emails[u.Subject],
			SpendUSD: u.SpendUSD, OutstandingUSD: outstanding[u.Subject],
			InputTokens: u.InputTokens, CachedInputTokens: u.CachedInputTokens,
			OutputTokens: u.OutputTokens, ReasoningTokens: u.ReasoningTokens,
			ByKind: nonNilCosts(u.ByKind), ByMethod: nonNilCosts(u.ByMethod),
			ByProvider: nonNilCosts(u.ByProvider), RouteReasons: nonNilCounts(u.RouteReasons),
		})
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Email == rows[j].Email {
			return rows[i].Subject < rows[j].Subject
		}
		if rows[i].Email == "" {
			return false
		}
		if rows[j].Email == "" {
			return true
		}
		return rows[i].Email < rows[j].Email
	})
	writeJSON(w, http.StatusOK, map[string]any{"users": rows})
}

func (h *handler) getUserPricing(w http.ResponseWriter, r *http.Request) {
	if h.deps.Pricing == nil {
		writeError(w, http.StatusServiceUnavailable, "pricing_unavailable", "the pricing reader is not configured")
		return
	}
	subject := r.PathValue("id")
	month := startOfUTCMonth(time.Now())
	jobs, err := h.deps.Pricing.MonthJobsForSubject(r.Context(), subject, month)
	if err != nil {
		h.internalError(w, r, "month_jobs", err)
		return
	}
	emails, err := h.emailBySubject(r)
	if err != nil {
		h.providerError(w, r, "list_users", err)
		return
	}
	rows := make([]pricingJobJSON, 0, len(jobs))
	for _, job := range jobs {
		rows = append(rows, pricingJobJSON{
			ID: job.ID, Method: job.Method, SpendUSD: job.SpendUSD, State: job.State,
			FallbackPinned: job.FallbackPinned, FallbackReason: job.FallbackReason,
			CreatedAt: job.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"subject": subject, "email": emails[subject], "jobs": rows})
}

func (h *handler) emailBySubject(r *http.Request) (map[string]string, error) {
	users, err := h.deps.Directory.ListUsers(r.Context())
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(users))
	for _, u := range users {
		out[u.ID] = u.Email
	}
	return out, nil
}

func nonNilCosts(in map[string]float64) map[string]float64 {
	if in == nil {
		return map[string]float64{}
	}
	return in
}

func nonNilCounts(in map[string]int) map[string]int {
	if in == nil {
		return map[string]int{}
	}
	return in
}
