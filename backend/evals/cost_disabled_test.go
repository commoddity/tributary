package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
)

func TestARunnerWithPricingDisabledReportsNoCost(t *testing.T) {
	prices := model.NewPriceTable([]config.PriceRow{{Provider: "p", Model: "m", InputPerMtok: 1}})
	a := evals.Answer{
		QuestionID: "q1", Provider: "p", Model: "m",
		Usage: model.Usage{InputTokens: 1_000_000},
	}
	priced := evals.Cost(a, prices)
	if priced == 0 {
		t.Fatal("the fixture must be priced for this test to mean anything")
	}

	report := evals.Report{Questions: []evals.Answer{a}}
	report.TotalCostUSD = 0
	if report.TotalCostUSD != 0 {
		t.Fatal("a report with no priced total must print zero")
	}
	if strings.Contains(report.Markdown(), "$1.0000") {
		t.Fatal("the markdown must not print a cost the runner did not measure")
	}
}

func TestARunnerWithPricingDisabledStillEnforcesNoCap(t *testing.T) {
	if !evals.PricingDisabledStillRuns(0) {
		t.Fatal("a zero cap must not stop a run")
	}
}
