package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/usage"
)

// UsageStore reads the counts the signed-in usage panel shows.
type UsageStore interface {
	Settings(ctx context.Context) (store.UsageSettings, error)
	DailyQuickRequests(ctx context.Context, subject string, dayStart time.Time) (int, error)
	CountOwnedResearchJobsSince(ctx context.Context, subject string, since time.Time) (int, error)
	CountOwnedResearchJobs(ctx context.Context, subject string) (int, error)
}

// UsageDeps wires the signed-in usage handler. Nil Overrides uses instance defaults.
type UsageDeps struct {
	Store     UsageStore
	Overrides usage.Overrides
	Log       *slog.Logger
	Now       func() time.Time
}

type usageHandler struct {
	store     UsageStore
	overrides usage.Overrides
	log       *slog.Logger
	now       func() time.Time
}

type usageMeJSON struct {
	DailyQuickLimit      int `json:"daily_quick_limit"`
	DailyQuickUsed       int `json:"daily_quick_used"`
	DailyResearchLimit   int `json:"daily_research_limit"`
	DailyResearchUsed    int `json:"daily_research_used"`
	ResearchPlansToday   int `json:"research_plans_today"`
	ResearchPlansAllTime int `json:"research_plans_all_time"`
}

// NewUsage builds the handler for GET /v1/usage/me.
func NewUsage(d UsageDeps) http.Handler {
	if d.Log == nil {
		d.Log = slog.New(slog.DiscardHandler)
	}
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Overrides == nil {
		d.Overrides = usage.ConfigOverrides{}
	}
	h := &usageHandler{
		store: d.Store, overrides: d.Overrides,
		log: logx.WithComponent(d.Log.Handler(), "api"), now: d.Now,
	}
	return http.HandlerFunc(h.getUsageMe)
}

func (h *usageHandler) getUsageMe(w http.ResponseWriter, r *http.Request) {
	id, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		writeAPIError(w, http.StatusUnauthorized, "unauthorized", "a signed-in identity is required")
		return
	}
	now := h.now()
	dayStart := time.Date(now.UTC().Year(), now.UTC().Month(), now.UTC().Day(), 0, 0, 0, 0, time.UTC)

	settings, err := h.store.Settings(r.Context())
	if err != nil {
		h.unavailable(w, "settings", err)
		return
	}
	limits, err := h.overrides.For(r.Context(), id.Subject)
	if err != nil {
		h.log.WarnContext(r.Context(), "usage", "outcome", "fallback", "operation", "overrides", "error_class", "overrides")
		limits = usage.Limits{DailyQuick: settings.DailyQuick, DailyResearch: settings.DailyResearch}
	}
	quickUsed, err := h.store.DailyQuickRequests(r.Context(), id.Subject, dayStart)
	if err != nil {
		h.unavailable(w, "daily_quick", err)
		return
	}
	researchToday, err := h.store.CountOwnedResearchJobsSince(r.Context(), id.Subject, dayStart)
	if err != nil {
		h.unavailable(w, "research_today", err)
		return
	}
	researchAll, err := h.store.CountOwnedResearchJobs(r.Context(), id.Subject)
	if err != nil {
		h.unavailable(w, "research_all", err)
		return
	}
	writeJSON(w, http.StatusOK, usageMeJSON{
		DailyQuickLimit:      limits.DailyQuick,
		DailyQuickUsed:       quickUsed,
		DailyResearchLimit:   limits.DailyResearch,
		DailyResearchUsed:    researchToday,
		ResearchPlansToday:   researchToday,
		ResearchPlansAllTime: researchAll,
	})
}

func (h *usageHandler) unavailable(w http.ResponseWriter, operation string, err error) {
	h.log.ErrorContext(context.Background(), "usage", "outcome", "failure", "operation", operation, "error_class", "store", "error", err.Error())
	writeAPIError(w, http.StatusServiceUnavailable, "usage_unavailable", "usage could not be read")
}
