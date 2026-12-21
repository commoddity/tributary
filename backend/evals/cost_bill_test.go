// Pricing a bill: every call is priced at the sheet in force when it ran.
package evals_test

import (
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
)

func peakWindowsBill() []config.PriceWindow {
	weekdays := []int{1, 2, 3, 4, 5}
	return []config.PriceWindow{
		{Name: "peak", StartHour: 1, EndHour: 4, Weekdays: weekdays},
		{Name: "peak", StartHour: 6, EndHour: 10, Weekdays: weekdays},
	}
}

func dualSheetBill() model.PriceTable {
	return model.NewPriceTableWithWindows([]config.PriceRow{{
		Provider: "fake", Model: "m",
		InputPerMtok: 1, OutputPerMtok: 2,
		OffPeak: &config.PriceRates{InputPerMtok: 0.5, OutputPerMtok: 1},
	}}, peakWindowsBill())
}

func TestCost_pricesAtCallTimeSheet(t *testing.T) {
	prices := dualSheetBill()
	offPeak := time.Date(2026, 12, 10, 5, 30, 0, 0, time.UTC)
	a := evals.Answer{
		Usage:    model.Usage{InputTokens: 1_000_000},
		Provider: "fake", Model: "m",
		JudgeCost:     model.Usage{OutputTokens: 1_000_000},
		JudgeProvider: "fake", JudgeModel: "m",
		AnswerAt: offPeak,
		JudgeAt:  offPeak,
	}
	if got := evals.Cost(a, prices); got != 1.5 {
		t.Fatalf("Cost = %v, want 1.5 off-peak", got)
	}
	peak := time.Date(2026, 12, 10, 7, 30, 0, 0, time.UTC)
	a.AnswerAt, a.JudgeAt = peak, peak
	if got := evals.Cost(a, prices); got != 3 {
		t.Fatalf("Cost = %v, want 3 at peak", got)
	}
}
