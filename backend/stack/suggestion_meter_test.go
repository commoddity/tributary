package stack

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/usage"
)

type countingModel struct {
	calls int
	err   error
}

func (m *countingModel) Generate(context.Context, model.GenerateRequest) (model.GenerateResponse, error) {
	m.calls++
	if m.err != nil {
		return model.GenerateResponse{}, m.err
	}
	return model.GenerateResponse{
		Text: `{"questions":["A question?"]}`, Provider: "fake", Model: "fake",
		Usage: model.Usage{InputTokens: 10, OutputTokens: 5},
	}, nil
}

func (m *countingModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, errors.New("not streamed")
}

type fakeUsageStore struct {
	capUSD        float64
	spend         float64
	outstanding   float64
	dailyRequests int
	reserved      int
	settled       int
	released      int
	lastKind      string
	lastSubject   string
}

func (f *fakeUsageStore) Settings(context.Context) (store.UsageSettings, error) {
	return store.UsageSettings{DailyQuick: 20, DailyResearch: 200, MonthlyCapUSD: f.capUSD}, nil
}

func (f *fakeUsageStore) DailyQuickRequests(context.Context, string, time.Time) (int, error) {
	return f.dailyRequests, nil
}

func (f *fakeUsageStore) MonthlySpend(context.Context, time.Time, string) (float64, error) {
	return f.spend, nil
}

func (f *fakeUsageStore) OutstandingReservations(context.Context, time.Time, string) (float64, error) {
	return f.outstanding, nil
}

func (f *fakeUsageStore) Reserve(_ context.Context, req store.ReserveRequest) (store.Reservation, error) {
	f.reserved++
	f.lastKind = req.Kind
	f.lastSubject = req.Subject
	return store.Reservation{}, nil
}

func (f *fakeUsageStore) Settle(context.Context, store.SettleRequest) error {
	f.settled++
	return nil
}

func (f *fakeUsageStore) Release(context.Context, uuid.UUID) error {
	f.released++
	return nil
}

func newMeter(t *testing.T, p *fakeUsageStore, inner model.Model) meteredModel {
	t.Helper()
	prices := model.NewPriceTable([]config.PriceRow{{
		Provider: "fake", Model: "fake", InputPerMtok: 0.14, OutputPerMtok: 0.28,
	}})
	return meteredModel{
		inner: inner,
		limiter: usage.NewLimiter(usage.Config{
			Store:     p,
			Limits:    usage.Limits{DailyQuick: 20, DailyResearch: 200},
			Settings:  usage.Settings{DailyQuick: 20, DailyResearch: 200, MonthlyCapUSD: p.capUSD},
			Prices:    prices,
			MaxOutput: 800,
			HeadModel: func() (string, string) { return "fake", "fake" },
		}),
	}
}

func TestUtilityGenerationIsChargedToTheCapNotADailyCount(t *testing.T) {
	p := &fakeUsageStore{capUSD: 20}
	inner := &countingModel{}
	m := newMeter(t, p, inner)

	if _, err := m.Generate(t.Context(), model.GenerateRequest{
		Messages: []model.Message{{Role: "user", Content: "Write some questions."}},
	}); err != nil {
		t.Fatal(err)
	}
	if p.lastKind != usage.KindUtility {
		t.Fatalf("reserved kind = %q, want %q: a quick reservation would spend a reader's count",
			p.lastKind, usage.KindUtility)
	}
	if p.lastSubject != suggestionSubject {
		t.Fatalf("reserved subject = %q, want %q", p.lastSubject, suggestionSubject)
	}
}

func TestSuggestionGeneratorIsMeteredWhenALimiterIsWired(t *testing.T) {
	p := &fakeUsageStore{capUSD: 20}
	limiter := usage.NewLimiter(usage.Config{
		Store:     p,
		Limits:    usage.Limits{DailyQuick: 20, DailyResearch: 200},
		Settings:  usage.Settings{DailyQuick: 20, DailyResearch: 200, MonthlyCapUSD: 20},
		MaxOutput: 800,
	})
	temperature := 0.9
	metered := suggestionGenerator(nil, limiter, &temperature, nil)
	if _, ok := metered.(meteredModel); !ok {
		t.Fatalf("generator = %T, want a metered model: an unmetered pool spends past the cap", metered)
	}

	unmetered := suggestionGenerator(nil, nil, &temperature, nil)
	if _, ok := unmetered.(meteredModel); ok {
		t.Fatal("a nil limiter produced a metered model")
	}
}

func TestMeteredGenerateReservesBeforeTheCallAndSettlesAfter(t *testing.T) {
	p := &fakeUsageStore{capUSD: 20}
	inner := &countingModel{}
	m := newMeter(t, p, inner)

	if _, err := m.Generate(t.Context(), model.GenerateRequest{
		Messages: []model.Message{{Role: "user", Content: "Write some questions."}},
	}); err != nil {
		t.Fatal(err)
	}
	if inner.calls != 1 {
		t.Fatalf("model calls = %d, want 1", inner.calls)
	}
	if p.reserved != 1 {
		t.Fatalf("reservations = %d, want the call reserved first", p.reserved)
	}
	if p.settled != 1 {
		t.Fatalf("settled = %d, want the cost recorded", p.settled)
	}
}

func TestMeteredGenerateRefusesWhenTheCapIsSpent(t *testing.T) {
	p := &fakeUsageStore{capUSD: 1, spend: 1}
	inner := &countingModel{}
	m := newMeter(t, p, inner)

	_, err := m.Generate(t.Context(), model.GenerateRequest{
		Messages: []model.Message{{Role: "user", Content: "Write some questions."}},
	})
	var limited *usage.LimitReachedError
	if !errors.As(err, &limited) {
		t.Fatalf("err = %v, want a limit refusal", err)
	}
	if inner.calls != 0 {
		t.Fatalf("model calls = %d; a refused reservation must not reach the model", inner.calls)
	}
	if p.settled != 0 {
		t.Fatalf("settled = %d; a refused call has nothing to settle", p.settled)
	}
}

func TestMeteredGenerateReleasesTheReservationWhenTheCallFails(t *testing.T) {
	p := &fakeUsageStore{capUSD: 20}
	inner := &countingModel{err: errors.New("provider is down")}
	m := newMeter(t, p, inner)

	if _, err := m.Generate(t.Context(), model.GenerateRequest{
		Messages: []model.Message{{Role: "user", Content: "Write some questions."}},
	}); err == nil {
		t.Fatal("a failed call reported success")
	}
	if p.released != 1 {
		t.Fatalf("released = %d, want the reservation freed", p.released)
	}
	if p.settled != 0 {
		t.Fatalf("settled = %d; a failed call must not write a ledger row", p.settled)
	}
}
