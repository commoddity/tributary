package evals_test

import (
	"math"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// near compares two kappa figures, since both are ratios of hand-computable
// fractions and float division will not land exactly.
func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// TestCohenKappa uses hand-computed values: with one pair in four disagreeing and
// each rater passing half, chance agreement is 0.5, so kappa is 0.5. Perfect
// disagreement is -1, not 0.
func TestCohenKappa(t *testing.T) {
	tests := []struct {
		name    string
		a, b    []bool
		want    float64
		defined bool
	}{
		{
			name: "half agree, chance 0.5",
			a:    []bool{true, true, false, false},
			b:    []bool{true, false, false, false},
			want: 0.5, defined: true,
		},
		{
			name: "never agree gives minus one",
			a:    []bool{true, false},
			b:    []bool{false, true},
			want: -1, defined: true,
		},
		{
			name: "every rating the same is undefined",
			a:    []bool{true, true, true},
			b:    []bool{true, true, true},
		},
		{
			name: "empty input is undefined",
		},
		{
			name: "unequal lengths are undefined",
			a:    []bool{true},
			b:    []bool{true, false},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := evals.CohenKappa(tt.a, tt.b)
			if got.Defined != tt.defined {
				t.Fatalf("defined = %v, want %v", got.Defined, tt.defined)
			}
			if !tt.defined {
				return
			}
			if !near(got.Value, tt.want) {
				t.Fatalf("kappa = %v, want %v", got.Value, tt.want)
			}
		})
	}
}

// TestFleissKappa uses the hand-computed case from the plan: three raters over
// three items, P-bar 7/9 and expected agreement 41/81, so kappa is 0.55.
func TestFleissKappa(t *testing.T) {
	tests := []struct {
		name    string
		items   [][]bool
		want    float64
		defined bool
	}{
		{
			name: "three raters over three items",
			items: [][]bool{
				{true, true, true},
				{false, false, false},
				{true, true, false},
			},
			want: 0.55, defined: true,
		},
		{
			name: "unanimous items are undefined",
			items: [][]bool{
				{true, true, true},
				{true, true, true},
			},
		},
		{
			name:  "a single rater cannot agree",
			items: [][]bool{{true}, {false}},
		},
		{
			// A few items that lost a repeat are dropped and the modal rating count
			// is pooled. Measured on the baseline controls, five judge errors out of
			// 104 items otherwise left every dimension's stability undefined.
			name: "an item with a missing repeat is dropped, not fatal",
			items: [][]bool{
				{true, true, true},
				{false, false, false},
				{true, true, false},
				{false, false},
			},
			want: 0.55, defined: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := evals.FleissKappa(tt.items)
			if got.Defined != tt.defined {
				t.Fatalf("defined = %v, want %v", got.Defined, tt.defined)
			}
			if !tt.defined {
				return
			}
			if !near(got.Value, tt.want) {
				t.Fatalf("kappa = %v, want %v", got.Value, tt.want)
			}
		})
	}
}

// TestAgreement_reportsKappaAndPassRates is the finding the raw percentage hid: a
// dimension both sides always pass has 100% agreement and no measurable
// reliability, while a dimension that varies gets a real kappa.
func TestAgreement_reportsKappaAndPassRates(t *testing.T) {
	human := map[string]evals.Judgement{
		"a": {Verdicts: []evals.Verdict{
			{Dimension: evals.DimFaithfulness, Pass: true, Note: "n"},
			{Dimension: evals.DimAnalyticDepth, Pass: true, Note: "n"},
		}},
		"b": {Verdicts: []evals.Verdict{
			{Dimension: evals.DimFaithfulness, Pass: false, Note: "n"},
			{Dimension: evals.DimAnalyticDepth, Pass: true, Note: "n"},
		}},
	}
	judge := map[string]evals.Judgement{
		"a": {Verdicts: []evals.Verdict{
			{Dimension: evals.DimFaithfulness, Pass: true, Note: "n"},
			{Dimension: evals.DimAnalyticDepth, Pass: true, Note: "n"},
		}},
		"b": {Verdicts: []evals.Verdict{
			{Dimension: evals.DimFaithfulness, Pass: true, Note: "n"},
			{Dimension: evals.DimAnalyticDepth, Pass: true, Note: "n"},
		}},
	}
	rep := evals.Agreement(human, judge)

	// Faithfulness: one agreement in two, and each side passes one of two, so
	// chance agreement is 0.5 and kappa is 0.
	f := rep.Dimensions[evals.DimFaithfulness]
	if f == nil {
		t.Fatal("faithfulness missing from the comparison")
	}
	if !f.KappaDefined {
		t.Fatal("faithfulness kappa is undefined, but its verdicts varied")
	}
	if !near(f.Kappa, 0) {
		t.Fatalf("faithfulness kappa = %v, want 0", f.Kappa)
	}
	if !near(f.HumanPassRate, 0.5) || !near(f.JudgePassRate, 1) {
		t.Fatalf("pass rates = %v/%v, want 0.5/1", f.HumanPassRate, f.JudgePassRate)
	}

	// Analytic depth: every rating true, so agreement is 100% and kappa cannot be
	// computed. Reporting it as perfect would be the saturated-metric defect.
	d := rep.Dimensions[evals.DimAnalyticDepth]
	if d == nil {
		t.Fatal("analytic depth missing from the comparison")
	}
	if d.KappaDefined {
		t.Fatalf("analytic depth kappa = %v, want undefined with no variation", d.Kappa)
	}
	if !near(d.Agreement, 1) {
		t.Fatalf("analytic depth raw agreement = %v, want 1", d.Agreement)
	}
}

// TestRenderJudgeAgreement_saysWhenADimensionNeverVaries pins the text a reader
// sees: a dimension with one verdict across every run has no measurable stability,
// and the report says that instead of printing a figure.
func TestRenderJudgeAgreement_saysWhenADimensionNeverVaries(t *testing.T) {
	var a evals.JudgeAgreement
	a.AddVerdict(evals.DimAnalyticDepth, []bool{true, true, true})
	a.AddVerdict(evals.DimFaithfulness, []bool{true, false, true})

	doc := evals.RenderJudgeAgreement(a)
	if !strings.Contains(doc, evals.NoVariation) {
		t.Fatalf("report does not print %q:\n%s", evals.NoVariation, doc)
	}
	if !strings.Contains(doc, "Faithfulness") {
		t.Fatalf("report omits a dimension that varied:\n%s", doc)
	}
}
