package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

func comparisonReport(baselineCost float64) evals.Report {
	return evals.Report{
		Comparison: &evals.Comparison{
			Baselines: []evals.BaselineResult{
				{Baseline: evals.BaselineResearch, CostUSD: baselineCost, Questions: 1},
			},
		},
	}
}

func TestAComparisonReportPrintsItsArmsCost(t *testing.T) {
	r := comparisonReport(0.5)
	r.Finish()

	if r.TotalCostUSD != 0.5 {
		t.Fatalf("total_cost_usd = %v, want the baseline's recorded spend", r.TotalCostUSD)
	}
	if strings.Contains(r.Markdown(), "Cost: $0.0000") {
		t.Fatal("the markdown printed $0.0000 while a baseline recorded spend")
	}
	if !strings.Contains(r.Markdown(), "Cost: $0.5000") {
		t.Fatalf("markdown does not print the recorded cost:\n%s", r.Markdown())
	}
}

func TestAComparisonReportSumsEveryArm(t *testing.T) {
	r := evals.Report{Comparison: &evals.Comparison{
		Baselines: []evals.BaselineResult{
			{Baseline: evals.BaselineResearch, CostUSD: 0.25},
			{Baseline: evals.BaselineGrounded, CostUSD: 0.75},
		},
	}}
	r.Finish()
	if r.TotalCostUSD != 1.0 {
		t.Fatalf("total_cost_usd = %v, want 1.0", r.TotalCostUSD)
	}
}

func TestARunnerReportKeepsItsOwnTotal(t *testing.T) {
	r := evals.Report{TotalCostUSD: 2.5, Questions: []evals.Answer{{QuestionID: "q1"}}}
	r.Finish()
	if r.TotalCostUSD != 2.5 {
		t.Fatalf("total_cost_usd = %v, want the runner's own 2.5 untouched", r.TotalCostUSD)
	}
}
