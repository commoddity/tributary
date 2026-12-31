package usage_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/usage"
)

// fakeStore records the calls the limiter makes.
type fakeStore struct {
	settings       store.UsageSettings
	settingsErr    error
	dailyCount     int
	dailyErr       error
	spend          float64
	spendErr       error
	outstanding    float64
	outstandingErr error

	spendSubjects       []string
	outstandingSubjects []string

	reserveErr error
	reserved   []store.ReserveRequest
	released   []uuid.UUID
	settled    []store.SettleRequest
}

func (f *fakeStore) Settings(context.Context) (store.UsageSettings, error) {
	return f.settings, f.settingsErr
}

func (f *fakeStore) DailyQuickRequests(context.Context, string, time.Time) (int, error) {
	return f.dailyCount, f.dailyErr
}

func (f *fakeStore) MonthlySpend(_ context.Context, _ time.Time, subject string) (float64, error) {
	f.spendSubjects = append(f.spendSubjects, subject)
	return f.spend, f.spendErr
}

func (f *fakeStore) OutstandingReservations(_ context.Context, _ time.Time, subject string) (float64, error) {
	f.outstandingSubjects = append(f.outstandingSubjects, subject)
	return f.outstanding, f.outstandingErr
}

func (f *fakeStore) Reserve(_ context.Context, req store.ReserveRequest) (store.Reservation, error) {
	f.reserved = append(f.reserved, req)
	if f.reserveErr != nil {
		return store.Reservation{}, f.reserveErr
	}
	return store.Reservation{ID: uuid.New(), Subject: req.Subject, Kind: req.Kind, RequestID: req.RequestID}, nil
}

func (f *fakeStore) Settle(_ context.Context, req store.SettleRequest) error {
	f.settled = append(f.settled, req)
	return nil
}

func (f *fakeStore) Release(_ context.Context, id uuid.UUID) error {
	f.released = append(f.released, id)
	return nil
}

func newLimiter(t *testing.T, s usage.Store) *usage.Limiter {
	t.Helper()
	return &usage.Limiter{
		Store:     s,
		Overrides: usage.ConfigOverrides{Limits: usage.Limits{DailyQuick: 20, DailyResearch: 1}},
		Estimator: usage.Estimator{Prices: priceTable(), MaxOutput: 1000},
		Settings:  usage.Settings{DailyQuick: 20, DailyResearch: 1, MonthlyCapUSD: 20},
		Now:       func() time.Time { return time.Date(2026, 12, 3, 13, 0, 0, 0, time.UTC) },
		HeadModel: func() (string, string) { return "deepseek", "flash" },
	}
}

func TestLimiterReserveAllowed(t *testing.T) {
	fs := &fakeStore{
		settings:    store.UsageSettings{DailyQuick: 20, DailyResearch: 1, MonthlyCapUSD: 20},
		dailyCount:  3,
		spend:       1,
		outstanding: 0,
	}
	lim := newLimiter(t, fs)
	h, err := lim.Reserve(t.Context(), usage.ReserveInput{
		Subject: "user-1", Kind: usage.KindQuick, RequestID: uuid.New(), PromptBytes: 4000,
	})
	if err != nil {
		t.Fatalf("Reserve: %v", err)
	}
	if h == nil || h.RequestID() == uuid.Nil {
		t.Fatal("Reserve returned no handle")
	}
	if len(fs.reserved) != 1 {
		t.Fatalf("store reservations = %d, want 1", len(fs.reserved))
	}
	if fs.reserved[0].Kind != "quick" || fs.reserved[0].DailyLimit != 20 {
		t.Fatalf("reservation = %+v", fs.reserved[0])
	}
	if fs.reserved[0].EstimateUSD <= 0 {
		t.Fatalf("estimate = %v, want a positive reservation", fs.reserved[0].EstimateUSD)
	}
}

func TestLimiterReserveFiltersBySubject(t *testing.T) {
	fs := &fakeStore{
		settings: store.UsageSettings{DailyQuick: 20, DailyResearch: 1, MonthlyCapUSD: 20},
	}
	lim := newLimiter(t, fs)
	if _, err := lim.Reserve(t.Context(), usage.ReserveInput{
		Subject: "user-a", Kind: usage.KindQuick, RequestID: uuid.New(), PromptBytes: 400,
	}); err != nil {
		t.Fatalf("Reserve: %v", err)
	}
	if len(fs.spendSubjects) != 1 || fs.spendSubjects[0] != "user-a" {
		t.Fatalf("spend lookup subjects = %v, want [user-a]", fs.spendSubjects)
	}
	if len(fs.outstandingSubjects) != 1 || fs.outstandingSubjects[0] != "user-a" {
		t.Fatalf("outstanding lookup subjects = %v, want [user-a]", fs.outstandingSubjects)
	}
}

func TestLimiterReserveDailyRefusal(t *testing.T) {
	fs := &fakeStore{
		settings:   store.UsageSettings{DailyQuick: 20, DailyResearch: 1, MonthlyCapUSD: 20},
		dailyCount: 20,
	}
	lim := newLimiter(t, fs)
	_, err := lim.Reserve(t.Context(), usage.ReserveInput{
		Subject: "user-1", Kind: usage.KindQuick, RequestID: uuid.New(),
	})
	var limited *usage.LimitReachedError
	if !errors.As(err, &limited) {
		t.Fatalf("err = %v, want *LimitReachedError", err)
	}
	if limited.Limit != usage.LimitDaily {
		t.Fatalf("limit = %q, want daily", limited.Limit)
	}
	if limited.ResetAt.IsZero() {
		t.Fatal("a refusal must carry a reset time")
	}
	if len(fs.reserved) != 0 {
		t.Fatal("a refused request must not reach the store's reserve")
	}
}

func TestLimiterReserveCapRefusal(t *testing.T) {
	fs := &fakeStore{
		settings:    store.UsageSettings{DailyQuick: 20, DailyResearch: 1, MonthlyCapUSD: 20},
		spend:       19.99,
		outstanding: 0.5,
	}
	lim := newLimiter(t, fs)
	_, err := lim.Reserve(t.Context(), usage.ReserveInput{
		Subject: "user-1", Kind: usage.KindQuick, RequestID: uuid.New(), PromptBytes: 4000,
	})
	var limited *usage.LimitReachedError
	if !errors.As(err, &limited) || limited.Limit != usage.LimitCap {
		t.Fatalf("err = %v, want a cap refusal", err)
	}
}

func TestLimiterAdminExemptBypassesDailyAndCap(t *testing.T) {
	fs := &fakeStore{
		settings:    store.UsageSettings{DailyQuick: 20, DailyResearch: 1, MonthlyCapUSD: 20},
		dailyCount:  50,
		spend:       100,
		outstanding: 10,
	}
	lim := newLimiter(t, fs)
	ctx := auth.WithLimitExempt(t.Context())
	h, err := lim.Reserve(ctx, usage.ReserveInput{
		Subject: "admin", Kind: usage.KindResearch, RequestID: uuid.New(), PromptBytes: 4000,
	})
	if err != nil {
		t.Fatalf("admin Reserve: %v, want allowed despite limits", err)
	}
	if h == nil {
		t.Fatal("admin Reserve returned a nil handle")
	}
	if len(fs.reserved) != 1 {
		t.Fatalf("reserved = %d, want 1", len(fs.reserved))
	}
	if fs.reserved[0].DailyLimit != 0 {
		t.Fatalf("daily limit = %d, want 0 (unlimited)", fs.reserved[0].DailyLimit)
	}
}

func TestLimiterAdminExemptCapsRaisesReserveCeiling(t *testing.T) {
	fs := &fakeStore{
		settings: store.UsageSettings{DailyQuick: 20, DailyResearch: 1, MonthlyCapUSD: 1},
		spend:    100,
	}
	lim := newLimiter(t, fs)
	ctx := auth.WithLimitExempt(t.Context())
	if _, err := lim.Reserve(ctx, usage.ReserveInput{
		Subject: "admin", Kind: usage.KindQuick, RequestID: uuid.New(), PromptBytes: 400,
	}); err != nil {
		t.Fatalf("admin quick Reserve: %v", err)
	}
	if fs.reserved[0].MonthlyCapUSD != 0 {
		t.Fatalf("monthly cap = %v, want 0 (unlimited)", fs.reserved[0].MonthlyCapUSD)
	}
}

func TestLimiterStoreFailure(t *testing.T) {
	fs := &fakeStore{settingsErr: errors.New("db down")}
	lim := newLimiter(t, fs)
	_, err := lim.Reserve(t.Context(), usage.ReserveInput{
		Subject: "user-1", Kind: usage.KindQuick, RequestID: uuid.New(),
	})
	if !errors.Is(err, usage.ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
}

func TestLimiterOverrideErrorFallsBackToConfig(t *testing.T) {
	fs := &fakeStore{
		settings:   store.UsageSettings{DailyQuick: 20, DailyResearch: 1, MonthlyCapUSD: 20},
		dailyCount: 0,
	}
	lim := newLimiter(t, fs)
	lim.Overrides = failingOverrides{}
	if _, err := lim.Reserve(t.Context(), usage.ReserveInput{
		Subject: "user-1", Kind: usage.KindQuick, RequestID: uuid.New(),
	}); err != nil {
		t.Fatalf("Reserve: %v", err)
	}
	if fs.reserved[0].DailyLimit != 20 {
		t.Fatalf("daily limit = %d, want the configured 20", fs.reserved[0].DailyLimit)
	}
}

func TestHandleSettleAndRelease(t *testing.T) {
	fs := &fakeStore{
		settings: store.UsageSettings{DailyQuick: 20, DailyResearch: 1, MonthlyCapUSD: 20},
	}
	lim := newLimiter(t, fs)
	req := uuid.New()
	h, err := lim.Reserve(t.Context(), usage.ReserveInput{
		Subject: "user-1", Kind: usage.KindQuick, RequestID: req, PromptBytes: 400,
	})
	if err != nil {
		t.Fatal(err)
	}
	err = h.Settle(t.Context(), []model.UsageRecord{{
		Provider: "deepseek", Model: "flash",
		Usage:       model.Usage{InputTokens: 10, OutputTokens: 5},
		RouteReason: model.RefusalReason,
	}})
	if err != nil {
		t.Fatalf("Settle: %v", err)
	}
	if len(fs.settled) != 1 || fs.settled[0].RequestID != req || fs.settled[0].Subject != "user-1" {
		t.Fatalf("settled = %+v", fs.settled)
	}
	if fs.settled[0].Records[0].CostUSD <= 0 {
		t.Fatalf("settled cost = %v, want priced", fs.settled[0].Records[0].CostUSD)
	}
	if fs.settled[0].Records[0].RouteReason != model.RefusalReason {
		t.Fatalf("route reason = %q, want the reason the call moved", fs.settled[0].Records[0].RouteReason)
	}

	req2 := uuid.New()
	h2, err := lim.Reserve(t.Context(), usage.ReserveInput{
		Subject: "user-1", Kind: usage.KindQuick, RequestID: req2, PromptBytes: 400,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := h2.Release(t.Context()); err != nil {
		t.Fatalf("Release: %v", err)
	}
	if len(fs.released) != 1 || fs.released[0] != req2 {
		t.Fatalf("released = %v", fs.released)
	}
	if len(fs.settled) != 1 {
		t.Fatalf("Release wrote a ledger event: %+v", fs.settled)
	}
}

func TestLimitReachedErrorText(t *testing.T) {
	err := &usage.LimitReachedError{Limit: usage.LimitDaily, ResetAt: time.Now()}
	if err.Error() != "limit reached" {
		t.Fatalf("Error() = %q", err.Error())
	}
}

type failingOverrides struct{}

func (failingOverrides) For(context.Context, string) (usage.Limits, error) {
	return usage.Limits{}, errors.New("management api down")
}
