package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

func passSet() evals.Set {
	return evals.Set{
		Name: "regression",
		Questions: []evals.Question{
			{ID: "q1", Question: "One?", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch},
		},
	}
}

func TestRegressionPass_refusesZeroCap(t *testing.T) {
	p := evals.RegressionPass{Set: passSet(), MaxCost: 0, Baselines: []evals.Baseline{evals.BaselineResearch}}
	if err := p.Validate(); err == nil {
		t.Fatal("a zero cost cap must be refused")
	}
}

func TestRegressionPass_refusesUnknownBaseline(t *testing.T) {
	p := evals.RegressionPass{Set: passSet(), MaxCost: 1, Baselines: []evals.Baseline{"nope"}}
	if err := p.Validate(); err == nil {
		t.Fatal("an unknown baseline must be refused")
	}
}

func TestRegressionPass_acceptsPositiveCap(t *testing.T) {
	p := evals.RegressionPass{Set: passSet(), MaxCost: 1, Baselines: []evals.Baseline{evals.BaselineResearch}}
	if err := p.Validate(); err != nil {
		t.Fatalf("valid pass refused: %v", err)
	}
}

func TestRegressionResult_reportsPartialAndCost(t *testing.T) {
	p := evals.RegressionPass{Set: passSet(), MaxCost: 0.5, Baselines: []evals.Baseline{evals.BaselineResearch}}
	res := evals.NewRegressionResult(p, 0.5, 1, 0, nil, nil)
	if res.Completed {
		t.Fatal("a capped pass must not report completed")
	}
	if res.Outcome != evals.OutcomeCapped {
		t.Fatalf("outcome = %q, want capped", res.Outcome)
	}
	if res.CostUSD != 0.5 {
		t.Fatalf("cost = %v, want 0.5", res.CostUSD)
	}
	if !strings.Contains(res.Summary(), "capped") || !strings.Contains(res.Summary(), "cost_usd") {
		t.Fatalf("summary = %q", res.Summary())
	}
}

func TestRegressionResult_completeOnlyWhenAllScored(t *testing.T) {
	p := evals.RegressionPass{Set: passSet(), MaxCost: 1, Baselines: []evals.Baseline{evals.BaselineResearch}}
	res := evals.NewRegressionResult(p, 0.2, 0, 1, nil, nil)
	if !res.Completed || res.Outcome != evals.OutcomeComplete {
		t.Fatalf("result = %+v, want complete", res)
	}
}
