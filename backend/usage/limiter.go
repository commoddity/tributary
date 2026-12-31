package usage

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
)

// Request kinds a reservation may carry.
const (
	KindQuick    = "quick"
	KindResearch = "research"
	// KindUtility is work no reader asked for: the example pools a corpus change
	// regenerates. It is metered against the cap and never against a daily count,
	// because it belongs to no subject.
	KindUtility = "utility"
)

// Settings are the instance-wide defaults a limiter falls back to.
type Settings struct {
	DailyQuick    int
	DailyResearch int
	MonthlyCapUSD float64
}

// LimitReachedError is a refused request. Its text never carries message copy;
// the HTTP layer owns that.
type LimitReachedError struct {
	Limit   string
	ResetAt time.Time
}

func (e *LimitReachedError) Error() string { return "limit reached" }

// Store is the persistence the limiter needs.
type Store interface {
	Settings(ctx context.Context) (store.UsageSettings, error)
	DailyQuickRequests(ctx context.Context, subject string, dayStart time.Time) (int, error)
	MonthlySpend(ctx context.Context, monthStart time.Time, subject string) (float64, error)
	OutstandingReservations(ctx context.Context, monthStart time.Time, subject string) (float64, error)
	Reserve(ctx context.Context, req store.ReserveRequest) (store.Reservation, error)
	Settle(ctx context.Context, req store.SettleRequest) error
	Release(ctx context.Context, requestID uuid.UUID) error
}

// Config builds a Limiter in one step.
type Config struct {
	Store     Store
	Limits    Limits
	Settings  Settings
	Prices    model.PriceTable
	MaxOutput int
	// Overrides resolves per-user limits. Nil means the configured defaults.
	Overrides Overrides
	// HeadModel names the provider and model the estimate is priced against.
	HeadModel func() (provider, modelID string)
	Handler   slog.Handler
}

// NewLimiter returns a limiter wired to the store and the configured defaults.
func NewLimiter(c Config) *Limiter {
	log := slog.New(slog.DiscardHandler)
	if c.Handler != nil {
		log = logxWithComponent(c.Handler, "usage")
	}
	if c.Overrides == nil {
		c.Overrides = ConfigOverrides{Limits: c.Limits}
	}
	return &Limiter{
		Store:     c.Store,
		Overrides: c.Overrides,
		Estimator: Estimator{Prices: c.Prices, MaxOutput: c.MaxOutput},
		Settings:  c.Settings,
		HeadModel: c.HeadModel,
		Log:       log,
	}
}

// Limiter admits or refuses requests and settles them afterwards.
type Limiter struct {
	Store     Store
	Overrides Overrides
	Estimator Estimator
	// Settings seed the daily limits and the cap when the database row cannot
	// be read.
	Settings Settings
	// HeadModel names the provider and model the estimate is priced against.
	HeadModel func() (provider, modelID string)
	Log       *slog.Logger
	Now       func() time.Time
}

// ReserveInput is one admission attempt.
type ReserveInput struct {
	Subject     string
	Kind        string
	RequestID   uuid.UUID
	PromptBytes int
}

// Handle is an admitted request. Exactly one of Settle or Release must run.
type Handle struct {
	store     Store
	prices    model.PriceTable
	subject   string
	kind      string
	requestID uuid.UUID
	log       *slog.Logger
}

// RequestID returns the reservation's request id.
func (h *Handle) RequestID() uuid.UUID { return h.requestID }

// Reserve checks the limits and records an estimate, or refuses.
func (l *Limiter) Reserve(ctx context.Context, in ReserveInput) (*Handle, error) {
	now := l.now()
	dayStart := startOfUTCDay(now)
	monthStart := startOfUTCMonth(now)

	settings, err := l.Store.Settings(ctx)
	if err != nil {
		l.logger().ErrorContext(ctx, "usage", "outcome", "error", "operation", "settings", "error_class", "store")
		return nil, ErrUnavailable
	}
	limits, err := l.Overrides.For(ctx, in.Subject)
	if err != nil {
		l.logger().WarnContext(ctx, "usage", "outcome", "fallback", "operation", "overrides", "error_class", "overrides")
		limits = Limits{DailyQuick: l.Settings.DailyQuick, DailyResearch: l.Settings.DailyResearch}
	}
	dailyLimit := limits.DailyQuick
	if in.Kind == KindResearch {
		dailyLimit = limits.DailyResearch
	}
	monthlyCap := settings.MonthlyCapUSD
	if auth.LimitExempt(ctx) {
		dailyLimit = 0
		monthlyCap = 0
	}

	count, err := l.Store.DailyQuickRequests(ctx, in.Subject, dayStart)
	if err != nil {
		l.logger().ErrorContext(ctx, "usage", "outcome", "error", "operation", "daily_count", "error_class", "store")
		return nil, ErrUnavailable
	}
	spend, err := l.Store.MonthlySpend(ctx, monthStart, in.Subject)
	if err != nil {
		l.logger().ErrorContext(ctx, "usage", "outcome", "error", "operation", "monthly_spend", "error_class", "store")
		return nil, ErrUnavailable
	}
	outstanding, err := l.Store.OutstandingReservations(ctx, monthStart, in.Subject)
	if err != nil {
		l.logger().ErrorContext(ctx, "usage", "outcome", "error", "operation", "outstanding", "error_class", "store")
		return nil, ErrUnavailable
	}

	provider, modelID := "", ""
	if l.HeadModel != nil {
		provider, modelID = l.HeadModel()
	}
	estimate := l.Estimator.Estimate(in.PromptBytes, provider, modelID)

	decision := Decide(DecisionInput{
		DailyLimit:     dailyLimit,
		DailyCount:     count,
		MonthlyCapUSD:  monthlyCap,
		SpendUSD:       spend,
		OutstandingUSD: outstanding,
		EstimateUSD:    estimate,
		Now:            now,
	})
	if !decision.Allowed {
		l.logger().InfoContext(ctx, "usage", "outcome", "limit_reached", "limit", decision.Limit)
		return nil, &LimitReachedError{Limit: decision.Limit, ResetAt: decision.ResetAt}
	}

	_, err = l.Store.Reserve(ctx, store.ReserveRequest{
		Subject: in.Subject, Kind: in.Kind, RequestID: in.RequestID,
		DailyLimit: dailyLimit, MonthlyCapUSD: monthlyCap,
		EstimateUSD: estimate, DayStart: dayStart, MonthStart: monthStart,
	})
	if err != nil {
		var limited *store.ErrLimitReached
		if errors.As(err, &limited) {
			l.logger().InfoContext(ctx, "usage", "outcome", "limit_reached", "limit", limited.Limit)
			return nil, &LimitReachedError{Limit: limited.Limit, ResetAt: limited.ResetAt}
		}
		l.logger().ErrorContext(ctx, "usage", "outcome", "error", "operation", "reserve", "error_class", "store")
		return nil, ErrUnavailable
	}
	l.logger().InfoContext(ctx, "usage", "outcome", "allowed")
	return &Handle{
		store: l.Store, prices: l.Estimator.Prices,
		subject: in.Subject, kind: in.Kind, requestID: in.RequestID, log: l.logger(),
	}, nil
}

// Settle writes one ledger row per model call and frees the reservation.
func (h *Handle) Settle(ctx context.Context, records []model.UsageRecord) error {
	out := make([]store.UsageRecord, 0, len(records))
	total := 0.0
	for _, rec := range records {
		billed, err := h.prices.Bill(rec.Usage, rec.Provider, rec.Model, rec.At)
		if err != nil {
			h.log.Error("usage", "outcome", "error", "operation", "settle",
				"error_class", "unpriced", "provider", rec.Provider, "model", rec.Model)
			return err
		}
		total += billed.USD
		out = append(out, store.UsageRecord{
			Provider: rec.Provider, Model: rec.Model, Usage: rec.Usage, CostUSD: billed.USD,
			RouteReason: rec.RouteReason,
		})
	}
	if err := h.store.Settle(ctx, store.SettleRequest{
		Subject: h.subject, Kind: h.kind, RequestID: h.requestID, Records: out,
	}); err != nil {
		h.log.Error("usage", "outcome", "error", "operation", "settle", "error_class", "store")
		return err
	}
	h.log.Info("usage", "outcome", "settled", "cost_usd", total, "calls", len(out))
	return nil
}

// Release drops the reservation without writing a ledger row.
func (h *Handle) Release(ctx context.Context) error {
	if err := h.store.Release(ctx, h.requestID); err != nil {
		h.log.Error("usage", "outcome", "error", "operation", "release", "error_class", "store")
		return err
	}
	h.log.Info("usage", "outcome", "released")
	return nil
}

// logxWithComponent returns a logger whose records carry the component name.
func logxWithComponent(h slog.Handler, component string) *slog.Logger {
	return slog.New(h).With(slog.String("component", component))
}

func (l *Limiter) now() time.Time {
	if l.Now != nil {
		return l.Now()
	}
	return time.Now()
}

func (l *Limiter) logger() *slog.Logger {
	if l.Log != nil {
		return l.Log
	}
	return slog.New(slog.DiscardHandler)
}

func startOfUTCDay(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}

func startOfUTCMonth(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), 1, 0, 0, 0, 0, time.UTC)
}
