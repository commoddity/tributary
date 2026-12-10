package model_test

import (
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/model"
)

// TestResolvedAt_pricesTheEstimateAtTheWindowItPrints is the defect this exists for.
//
// A dry run prints which window it is in and then quotes a figure. When the estimate
// priced at the peak sheet regardless of hour, the two disagreed by a factor of two
// during off-peak: measured at 10:16 UTC it said $1.24 while the price line said
// off-peak, and the real run cost about half that.
func TestResolvedAt_pricesTheEstimateAtTheWindowItPrints(t *testing.T) {
	prices := model.NewPriceTableWithWindows([]config.PriceRow{dualSheet()}, peakWindows())
	offPeakHour := time.Date(2026, 12, 10, 23, 0, 0, 0, time.UTC)

	resolved := prices.ResolvedAt(offPeakHour)
	million := model.Usage{InputTokens: 1_000_000}
	// WithCost has no time of its own, so it can only be right once the table has
	// already been resolved.
	if got := million.WithCost(resolved, "p", "m").USD; got != 0.15 {
		t.Fatalf("resolved cost = %v, want the off-peak 0.15", got)
	}
	// The unresolved table still prices at peak, which is why resolving is required.
	if got := million.WithCost(prices, "p", "m").USD; got != 0.30 {
		t.Fatalf("unresolved cost = %v, want the peak 0.30", got)
	}
}

// TestResolvedAt_leavesTheSourceTableAlone stops a resolved copy from silently
// changing the table a run uses for its ledger.
func TestResolvedAt_leavesTheSourceTableAlone(t *testing.T) {
	prices := model.NewPriceTableWithWindows([]config.PriceRow{dualSheet()}, peakWindows())
	offPeakHour := time.Date(2026, 12, 10, 23, 0, 0, 0, time.UTC)
	_ = prices.ResolvedAt(offPeakHour)

	// The original must still know it is off-peak at that hour.
	got, _ := prices.SheetAt("p", "m", offPeakHour)
	if got.InputPerMtok != 0.15 {
		t.Fatalf("the source table was mutated: input rate = %v", got.InputPerMtok)
	}
}

// TestResolvedAt_keepsAFlatRowUnchanged keeps a single-rate provider working: resolving
// must not invent a discount.
func TestResolvedAt_keepsAFlatRowUnchanged(t *testing.T) {
	flat := config.PriceRow{Provider: "p", Model: "flat", InputPerMtok: 0.30, OutputPerMtok: 1.20}
	prices := model.NewPriceTableWithWindows([]config.PriceRow{flat}, peakWindows())
	resolved := prices.ResolvedAt(time.Date(2026, 12, 10, 23, 0, 0, 0, time.UTC))
	million := model.Usage{InputTokens: 1_000_000}
	if got := million.WithCost(resolved, "p", "flat").USD; got != 0.30 {
		t.Fatalf("flat row cost = %v, want 0.30 at every hour", got)
	}
}
