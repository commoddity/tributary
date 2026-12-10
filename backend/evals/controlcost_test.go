package evals_test

import (
	"math"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
)

// TestEstimateControlsJudge_handComputed pins the estimator against arithmetic done
// by hand, because a dry-run whose number is wrong is a cap the operator approved on
// false information.
//
// With $1 per million input tokens, $2 per million output and $2 per million
// reasoning, one call at 3,600 input characters is:
//
//	1,000 input  × $1/1e6 = $0.001
//	  800 output × $2/1e6 = $0.0016
//	17,500 reason × $2/1e6 = $0.035
//
// so $0.0376 a call, and two items over three repeats is $0.2256.
func TestEstimateControlsJudge_handComputed(t *testing.T) {
	prices := model.NewPriceTable([]config.PriceRow{{
		Provider: "fake", Model: "m",
		InputPerMtok: 1, OutputPerMtok: 2, ReasoningPerMtok: 2,
	}})
	for _, tt := range []struct {
		name  string
		items int
		reps  int
		want  float64
	}{
		{name: "one item, one repeat", items: 1, reps: 1, want: 0.0376},
		{name: "two items, three repeats", items: 2, reps: 3, want: 0.2256},
		{name: "nothing to judge", items: 0, reps: 3, want: 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := evals.EstimateControlsJudge(prices, "fake", "m", tt.items, tt.reps, 3_600, 0)
			if math.Abs(got.TotalUSD-tt.want) > 1e-9 {
				t.Fatalf("estimate = %v, want %v", got.TotalUSD, tt.want)
			}
			if got.Calls != tt.items*tt.reps {
				t.Fatalf("calls = %d, want %d", got.Calls, tt.items*tt.reps)
			}
		})
	}
}

// TestEstimateControlsJudge_chargesEachReadingCall pins that the split rubric's
// estimate is not the single-call estimate: three reading calls are three more rows
// on the bill, and a cap set from the single-call figure would be reached early.
func TestEstimateControlsJudge_chargesEachReadingCall(t *testing.T) {
	prices := model.NewPriceTable([]config.PriceRow{{
		Provider: "fake", Model: "m",
		InputPerMtok: 1, OutputPerMtok: 2, ReasoningPerMtok: 2,
	}})
	for _, tt := range []struct {
		readingDims int
		wantCalls   int
	}{
		{readingDims: 0, wantCalls: 1},
		{readingDims: 1, wantCalls: 2},
		{readingDims: 3, wantCalls: 4},
	} {
		got := evals.EstimateControlsJudge(prices, "fake", "m", 1, 1, 3_600, tt.readingDims)
		// One main call plus one per reading dimension. Measured against the real set,
		// a run of 104 items is 416 calls, not 104: an estimate that counted only the
		// main call understated the bill by about two thirds.
		if got.Calls != tt.wantCalls {
			t.Fatalf("%d reading dimension(s): calls = %d, want %d",
				tt.readingDims, got.Calls, tt.wantCalls)
		}
	}
	single := evals.EstimateControlsJudge(prices, "fake", "m", 1, 1, 3_600, 0)
	split := evals.EstimateControlsJudge(prices, "fake", "m", 1, 1, 3_600, 3)
	if split.TotalUSD <= single.TotalUSD {
		t.Fatalf("split estimate %v is not above the single-call %v", split.TotalUSD, single.TotalUSD)
	}
	if split.Items != single.Items {
		t.Fatalf("items changed with the reading dimensions: %d vs %d", split.Items, single.Items)
	}
}

// TestEstimateGenerate_handComputed pins the rewrite estimate the same way.
//
// One call at 3,600 input characters bills $0.001 input, $0.0016 output and
// 15,000 reasoning tokens at $2/1e6 is $0.03, so $0.0326 a call.
func TestEstimateGenerate_handComputed(t *testing.T) {
	prices := model.NewPriceTable([]config.PriceRow{{
		Provider: "fake", Model: "m",
		InputPerMtok: 1, OutputPerMtok: 2, ReasoningPerMtok: 2,
	}})
	got := evals.EstimateGenerate(prices, "fake", "m", 14, 3, 3_600)
	want := 42 * 0.0326
	if math.Abs(got.TotalUSD-want) > 1e-9 {
		t.Fatalf("estimate = %v, want %v", got.TotalUSD, want)
	}
	if got.Calls != 42 {
		t.Fatalf("calls = %d, want 42", got.Calls)
	}
}

// TestEstimate_projectsWallClockFromAMeasuredLabel is the guard on the mistake that
// cost five hours: a cost estimate was read as a time estimate. The projection only
// appears when a label actually measured how long a call took.
func TestEstimate_projectsWallClockFromAMeasuredLabel(t *testing.T) {
	prices := model.NewPriceTable([]config.PriceRow{{
		Provider: "fake", Model: "m",
		InputPerMtok: 1, OutputPerMtok: 2, ReasoningPerMtok: 2,
	}})
	est := evals.EstimateControlsJudge(prices, "fake", "m", 104, 3, 3_600, 0)

	// Nothing measured yet: the estimate must say so rather than invent hours.
	if got := est.Hours(); got != 0 {
		t.Fatalf("hours = %v before any label measured a call, want 0", got)
	}
	if !strings.Contains(evals.DescribeCost(est), "wall clock unknown") {
		t.Fatalf("the estimate does not admit it has no time basis:\n%s", evals.DescribeCost(est))
	}

	// Measured at the baseline's real rate: 312 calls in 6h50m is 78.8s each.
	previous := evals.ControlResults{Label: "baseline", SecondsPerCall: 78.85}
	projected := est.ProjectTime(previous)
	wantHours := 312 * 78.85 / 3600
	if diff := projected.Hours() - wantHours; diff > 0.001 || diff < -0.001 {
		t.Fatalf("hours = %v, want %v", projected.Hours(), wantHours)
	}
	doc := evals.DescribeCost(projected)
	if !strings.Contains(doc, "hour(s) of wall clock") {
		t.Fatalf("the projection is not rendered:\n%s", doc)
	}
	if !strings.Contains(doc, `label "baseline"`) {
		t.Fatalf("the projection does not say what measured it:\n%s", doc)
	}
}

// TestEstimate_growsWithCallsNotWithTheTotalPrompt pins the defect a set total
// caused: the figure is computed per call and multiplied by the call count, so a
// total passed through it was multiplied by the item count twice. Measured on the
// real set, that turned about $0.07 into $1.02.
func TestEstimate_growsWithCallsNotWithTheTotalPrompt(t *testing.T) {
	prices := model.NewPriceTable([]config.PriceRow{{
		Provider: "fake", Model: "m",
		InputPerMtok: 1, OutputPerMtok: 2, ReasoningPerMtok: 2,
	}})
	const perItem = 3_600
	one := evals.EstimateGenerate(prices, "fake", "m", 1, 3, perItem)
	many := evals.EstimateGenerate(prices, "fake", "m", 14, 3, perItem)
	if math.Abs(many.TotalUSD-14*one.TotalUSD) > 1e-9 {
		t.Fatalf("fourteen originals cost %v, want fourteen times one (%v)", many.TotalUSD, 14*one.TotalUSD)
	}

	// Passing the whole set's characters as one item's is the mistake to avoid: the
	// helper divides by the item count first.
	total := 14 * perItem
	if got := evals.PerItemChars(total, 14); got != perItem {
		t.Fatalf("PerItemChars = %d, want %d", got, perItem)
	}
	if evals.PerItemChars(total, 0) != 0 {
		t.Fatal("zero items should give zero characters")
	}
}
