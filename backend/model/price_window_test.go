package model_test

import (
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/model"
)

// peakWindows is the published shape: 01:00-04:00 and 06:00-10:00 UTC, weekdays.
// Sunday is 0, matching time.Weekday.
func peakWindows() []config.PriceWindow {
	weekdays := []int{1, 2, 3, 4, 5}
	return []config.PriceWindow{
		{Name: "peak", StartHour: 1, EndHour: 4, Weekdays: weekdays},
		{Name: "peak", StartHour: 6, EndHour: 10, Weekdays: weekdays},
	}
}

// dualSheet is a row with both sheets, like the provider that discounts off-peak.
func dualSheet() config.PriceRow {
	return config.PriceRow{
		Provider: "p", Model: "m",
		InputPerMtok: 0.30, OutputPerMtok: 1.20, ReasoningPerMtok: 1.20, CachedInputPerMtok: 0.006,
		OffPeak: &config.PriceRates{
			InputPerMtok: 0.15, OutputPerMtok: 0.60, ReasoningPerMtok: 0.60, CachedInputPerMtok: 0.003,
		},
	}
}

// TestSheetAt_picksTheWindowByTheHourItIsBilled is the whole point of the change: the
// same call costs twice as much at 07:00 as at 05:00, and a rate fixed at startup
// would get one of them wrong.
func TestSheetAt_picksTheWindowByTheHourItIsBilled(t *testing.T) {
	prices := model.NewPriceTableWithWindows([]config.PriceRow{dualSheet()}, peakWindows())
	// 2026-12-10 is a Thursday, so all these hours are weekdays.
	day := func(hour int) time.Time {
		return time.Date(2026, 12, 10, hour, 30, 0, 0, time.UTC)
	}
	tests := []struct {
		name     string
		at       time.Time
		wantIn   float64
		wantName string
	}{
		{name: "01:30 is inside the first peak window", at: day(1), wantIn: 0.30, wantName: "peak"},
		{name: "03:30 is still peak", at: day(3), wantIn: 0.30, wantName: "peak"},
		{name: "04:00 is the boundary and off-peak", at: day(4), wantIn: 0.15, wantName: "off-peak"},
		{name: "05:30 is between the windows", at: day(5), wantIn: 0.15, wantName: "off-peak"},
		{name: "07:00 is inside the second peak window", at: day(7), wantIn: 0.30, wantName: "peak"},
		{name: "10:00 is the boundary and off-peak", at: day(10), wantIn: 0.15, wantName: "off-peak"},
		{name: "23:00 is off-peak", at: day(23), wantIn: 0.15, wantName: "off-peak"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := prices.SheetAt("p", "m", tt.at)
			if !ok {
				t.Fatal("model was not priced")
			}
			if got.InputPerMtok != tt.wantIn {
				t.Fatalf("input rate = %v, want %v", got.InputPerMtok, tt.wantIn)
			}
			if name := prices.WindowAt(tt.at); name != tt.wantName {
				t.Fatalf("window = %q, want %q", name, tt.wantName)
			}
		})
	}
}

// TestSheetAt_aWeekendHasNoPeakWindow pins the weekday restriction: a Saturday at
// 07:00 is off-peak even though a Thursday at 07:00 is peak.
func TestSheetAt_aWeekendHasNoPeakWindow(t *testing.T) {
	prices := model.NewPriceTableWithWindows([]config.PriceRow{dualSheet()}, peakWindows())
	saturday := time.Date(2026, 12, 12, 7, 0, 0, 0, time.UTC)
	if saturday.Weekday() != time.Saturday {
		t.Fatalf("fixture is %v, not Saturday", saturday.Weekday())
	}
	got, _ := prices.SheetAt("p", "m", saturday)
	if got.InputPerMtok != 0.15 {
		t.Fatalf("input rate = %v, want the off-peak 0.15", got.InputPerMtok)
	}
}

// TestSheetAt_aRowWithNoOffPeakChargesOneRate keeps the distinction free for a provider
// that does not discount: only a row that asks for two sheets gets two.
func TestSheetAt_aRowWithNoOffPeakChargesOneRate(t *testing.T) {
	flat := config.PriceRow{Provider: "p", Model: "flat", InputPerMtok: 0.30, OutputPerMtok: 1.20}
	prices := model.NewPriceTableWithWindows([]config.PriceRow{flat}, peakWindows())
	// An hour that would be off-peak for a dual-sheet row.
	offPeakHour := time.Date(2026, 12, 10, 23, 0, 0, 0, time.UTC)
	got, ok := prices.SheetAt("p", "flat", offPeakHour)
	if !ok {
		t.Fatal("model was not priced")
	}
	if got.InputPerMtok != 0.30 {
		t.Fatalf("input rate = %v, want the row's only rate", got.InputPerMtok)
	}
}

// TestWithCostAt_pricesEachSnapshotAtItsOwnHour proves the arithmetic follows the
// window, not just the lookup: one million input tokens costs twice as much at peak.
func TestWithCostAt_pricesEachSnapshotAtItsOwnHour(t *testing.T) {
	prices := model.NewPriceTableWithWindows([]config.PriceRow{dualSheet()}, peakWindows())
	million := model.Usage{InputTokens: 1_000_000}
	peak := time.Date(2026, 12, 10, 7, 0, 0, 0, time.UTC)
	offPeak := time.Date(2026, 12, 10, 23, 0, 0, 0, time.UTC)

	if got := million.WithCostAt(prices, "p", "m", peak).USD; got != 0.30 {
		t.Fatalf("peak cost = %v, want 0.30", got)
	}
	if got := million.WithCostAt(prices, "p", "m", offPeak).USD; got != 0.15 {
		t.Fatalf("off-peak cost = %v, want 0.15", got)
	}
	// A zero time means "unknown", which prices at peak: a cap that over-reports stops
	// a run early rather than letting it overshoot.
	if got := million.WithCost(prices, "p", "m").USD; got != 0.30 {
		t.Fatalf("unknown-time cost = %v, want the peak 0.30", got)
	}
}

// TestWindowAt_namesFlatWhenNothingIsConfigured keeps a report honest for a provider
// with one rate: it should not claim a peak/off-peak distinction that does not exist.
func TestWindowAt_namesFlatWhenNothingIsConfigured(t *testing.T) {
	prices := model.NewPriceTable([]config.PriceRow{dualSheet()})
	if got := prices.WindowAt(time.Now()); got != "flat" {
		t.Fatalf("window = %q, want flat", got)
	}
}

// TestDescribePrices_printsTheSheetAndWindow is what an operator reads before approving
// a cap: which of two prices they are approving.
func TestDescribePrices_printsTheSheetAndWindow(t *testing.T) {
	prices := model.NewPriceTableWithWindows([]config.PriceRow{dualSheet()}, peakWindows())
	at := time.Date(2026, 12, 10, 7, 0, 0, 0, time.UTC)
	doc := prices.DescribePrices("p", "m", at)
	for _, want := range []string{"input $0.3", "cached $0.006", "output $1.2", "peak"} {
		if !strings.Contains(doc, want) {
			t.Fatalf("description does not contain %q: %s", want, doc)
		}
	}
	if got := prices.DescribePrices("p", "unknown", at); got != "unpriced" {
		t.Fatalf("unknown model described as %q", got)
	}
}
