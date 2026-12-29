package model

import (
	"errors"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/config"
)

func deepSeekOffPeak() config.PriceRow {
	return config.PriceRow{
		Provider: "deepseek", Model: "deepseek-flash",
		InputPerMtok: 0.30, OutputPerMtok: 1.20,
		ReasoningPerMtok: 1.20, CachedInputPerMtok: 0.006,
		OffPeak: &config.PriceRates{
			InputPerMtok: 0.15, OutputPerMtok: 0.60,
			ReasoningPerMtok: 0.60, CachedInputPerMtok: 0.003,
		},
	}
}

func deepSeekWindows() []config.PriceWindow {
	return []config.PriceWindow{{Name: "peak", StartHour: 0, EndHour: 8}}
}

func cachedUsage() Usage {
	return Usage{InputTokens: 1_000_000, CachedInputTokens: 400_000, OutputTokens: 100_000, ReasoningTokens: 50_000}
}

const wantOffPeakBill = 600_000*0.15/1e6 + 400_000*0.003/1e6 + 100_000*0.60/1e6 + 50_000*0.60/1e6

func TestBillChargesCachedInputOnceAtTheCacheRate(t *testing.T) {
	prices := NewPriceTableWithWindows([]config.PriceRow{deepSeekOffPeak()}, deepSeekWindows())
	offPeak := time.Date(2026, 12, 10, 23, 0, 0, 0, time.UTC)

	got, err := prices.Bill(cachedUsage(), "deepseek", "deepseek-flash", offPeak)
	if err != nil {
		t.Fatalf("Bill: %v", err)
	}
	if diff := got.USD - wantOffPeakBill; diff > 1e-12 || diff < -1e-12 {
		t.Fatalf("bill = %.9f, want %.9f", got.USD, wantOffPeakBill)
	}
	doubleCounted := float64(cachedUsage().InputTokens)*0.15/1e6 +
		float64(cachedUsage().CachedInputTokens)*0.003/1e6 +
		float64(cachedUsage().OutputTokens)*0.60/1e6 +
		float64(cachedUsage().ReasoningTokens)*0.60/1e6
	if doubleCounted == got.USD {
		t.Fatal("the bill equals the old formula that charges cached tokens twice")
	}
}

func TestBillUsesTheSheetInForceWhenTheCallStarted(t *testing.T) {
	prices := NewPriceTableWithWindows([]config.PriceRow{deepSeekOffPeak()}, deepSeekWindows())
	peak := time.Date(2026, 12, 10, 3, 0, 0, 0, time.UTC)
	offPeak := time.Date(2026, 12, 10, 23, 0, 0, 0, time.UTC)

	peakBill, err := prices.Bill(cachedUsage(), "deepseek", "deepseek-flash", peak)
	if err != nil {
		t.Fatalf("Bill peak: %v", err)
	}
	offPeakBill, err := prices.Bill(cachedUsage(), "deepseek", "deepseek-flash", offPeak)
	if err != nil {
		t.Fatalf("Bill off-peak: %v", err)
	}
	if peakBill.USD != wantOffPeakBill*2 {
		t.Fatalf("peak bill = %.9f, want twice the off-peak sheet", peakBill.USD)
	}
	if offPeakBill.USD != wantOffPeakBill {
		t.Fatalf("off-peak bill = %.9f", offPeakBill.USD)
	}
}

func TestBillFloorsUncachedInputAtZero(t *testing.T) {
	prices := NewPriceTable([]config.PriceRow{{
		Provider: "p", Model: "m", InputPerMtok: 1, CachedInputPerMtok: 2,
	}})
	u := Usage{InputTokens: 100, CachedInputTokens: 400}

	got, err := prices.Bill(u, "p", "m", time.Time{})
	if err != nil {
		t.Fatalf("Bill: %v", err)
	}
	want := 400 * 2.0 / 1e6
	if got.USD != want {
		t.Fatalf("bill = %v, want %v: cached tokens beyond the total must not make input negative", got.USD, want)
	}
}

func TestBillRefusesAnUnpricedModel(t *testing.T) {
	prices := NewPriceTable(nil)
	if _, err := prices.Bill(Usage{InputTokens: 1}, "p", "m", time.Time{}); !errors.Is(err, ErrUnpriced) {
		t.Fatalf("err = %v, want ErrUnpriced", err)
	}
	if got := (Usage{InputTokens: 1_000_000}).WithCost(prices, "p", "m").USD; got != 0 {
		t.Fatalf("WithCost = %v: a reservation bound still prices an unknown model at zero", got)
	}
}

func TestRequirePricesSkipsAFakeHop(t *testing.T) {
	prices := NewPriceTable([]config.PriceRow{{Provider: "p", Model: "m", InputPerMtok: 1}})
	refs := []ModelRef{
		{Provider: "p", Model: "m"},
		{Provider: "dev", Model: "fake", Kind: "fake"},
	}
	if err := RequirePrices(prices, refs); err != nil {
		t.Fatalf("RequirePrices: %v", err)
	}
	refs = append(refs, ModelRef{Provider: "q", Model: "n"})
	if err := RequirePrices(prices, refs); err == nil {
		t.Fatal("want a refusal for a configured non-fake hop with no price row")
	}
}
