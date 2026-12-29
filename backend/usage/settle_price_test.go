package usage_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/usage"
)

func settleHandle(t *testing.T, prices model.PriceTable) (*usage.Handle, *fakeStore) {
	t.Helper()
	fs := &fakeStore{settings: store.UsageSettings{DailyQuick: 20, DailyResearch: 1, MonthlyCapUSD: 20}}
	lim := newLimiter(t, fs)
	lim.Estimator = usage.Estimator{Prices: prices, MaxOutput: 1000}
	h, err := lim.Reserve(t.Context(), usage.ReserveInput{
		Subject: "user-1", Kind: usage.KindQuick, RequestID: uuid.New(), PromptBytes: 400,
	})
	if err != nil {
		t.Fatalf("Reserve: %v", err)
	}
	return h, fs
}

func TestSettleRefusesAnUnpricedCallAndWritesNoRow(t *testing.T) {
	h, fs := settleHandle(t, priceTable())
	err := h.Settle(t.Context(), []model.UsageRecord{{
		Provider: "deepseek", Model: "flash",
		Usage: model.Usage{InputTokens: 1000},
		At:    time.Date(2026, 12, 3, 13, 0, 0, 0, time.UTC),
	}})
	if err != nil {
		t.Fatalf("Settle: %v", err)
	}
	if len(fs.settled) != 1 || fs.settled[0].Records[0].CostUSD == 0 {
		t.Fatalf("settled = %+v, want one priced row", fs.settled)
	}

	h2, fs2 := settleHandle(t, priceTable())
	err = h2.Settle(t.Context(), []model.UsageRecord{{
		Provider: "nobody", Model: "nothing",
		Usage: model.Usage{InputTokens: 1000},
	}})
	if !errors.Is(err, model.ErrUnpriced) {
		t.Fatalf("err = %v, want ErrUnpriced", err)
	}
	if len(fs2.settled) != 0 {
		t.Fatalf("settled %d requests, want none: an unpriced call must not be stored as free", len(fs2.settled))
	}
}

func TestSettleBillsCachedInputOnce(t *testing.T) {
	prices := model.NewPriceTable([]config.PriceRow{
		{Provider: "deepseek", Model: "flash", InputPerMtok: 1, CachedInputPerMtok: 0.5},
	})
	h, fs := settleHandle(t, prices)
	u := model.Usage{InputTokens: 1_000_000, CachedInputTokens: 400_000}
	if err := h.Settle(t.Context(), []model.UsageRecord{{
		Provider: "deepseek", Model: "flash", Usage: u,
	}}); err != nil {
		t.Fatalf("Settle: %v", err)
	}
	got := fs.settled[0].Records[0].CostUSD
	if want := 600_000*1.0/1e6 + 400_000*0.5/1e6; got != want {
		t.Fatalf("cost = %v, want %v", got, want)
	}
}
