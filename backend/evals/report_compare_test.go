package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// TestComparisonReport_sideBySide checks the shape a reader needs: one row per
// baseline, retrieval and judged scores in separate columns, so a baseline that
// retrieves well and answers badly is visible rather than averaged into one figure.
func TestComparisonReport_sideBySide(t *testing.T) {
	r := evals.Report{
		Set: "public-sample", StartedAt: "2026-12-07T00:00:00Z",
		Comparison: &evals.Comparison{
			Baselines: []evals.BaselineResult{
				{
					Baseline: evals.BaselineGrounded,
					Recall:   map[int]float64{5: 0.8, 10: 0.9, 20: 1},
					NDCG:     0.85, MRR: 0.7,
					Dimensions: map[evals.Dimension]*evals.DimensionAgreement{
						evals.DimFaithfulness: {Compared: 5, Agreed: 4, Agreement: 0.8},
					},
				},
				{
					Baseline: evals.BaselinePlainLLM,
					// No retrieval figures at all: an ungrounded baseline has no ranking.
					Dimensions: map[evals.Dimension]*evals.DimensionAgreement{
						evals.DimCompleteness: {Compared: 5, Agreed: 3, Agreement: 0.6},
					},
				},
			},
		},
	}
	md := r.Markdown()

	if !strings.Contains(md, "Comparison") {
		t.Fatalf("no comparison section:\n%s", md)
	}
	for _, want := range []string{"grounded", "plain_llm", "0.800", "0.850"} {
		if !strings.Contains(md, want) {
			t.Errorf("comparison does not show %q", want)
		}
	}
}

// TestComparisonReport_ungroundedHasNoRecallColumn is the fairness rule made
// visible: the plain baseline must not appear to score zero recall, because it was
// never asked to retrieve.
func TestComparisonReport_ungroundedHasNoRecallColumn(t *testing.T) {
	r := evals.Report{
		Set: "s", StartedAt: "2026-12-07T00:00:00Z",
		Comparison: &evals.Comparison{Baselines: []evals.BaselineResult{
			{Baseline: evals.BaselinePlainLLM, Dimensions: map[evals.Dimension]*evals.DimensionAgreement{
				evals.DimCompleteness: {Compared: 1, Agreed: 1, Agreement: 1},
			}},
		}},
	}
	md := r.Markdown()
	// The plain baseline's retrieval cells must be dashes, not zeroes: a 0.000 there
	// would read as measured failure when it was never asked to retrieve.
	for _, line := range strings.Split(md, "\n") {
		if strings.Contains(line, "| plain_llm |") {
			if !strings.HasPrefix(strings.TrimSpace(strings.Split(line, "|")[2]), " —") &&
				!strings.Contains(line, "— | — | —") {
				t.Fatalf("the plain baseline row shows a retrieval figure: %q", line)
			}
		}
	}
	if !strings.Contains(md, "no retrieval") {
		t.Errorf("comparison does not say the plain baseline retrieves nothing:\n%s", md)
	}
}

// TestComparisonReport_listsSkippedCells checks the honesty rule: a partial matrix
// names what did not run.
func TestComparisonReport_listsSkippedCells(t *testing.T) {
	r := evals.Report{
		Set: "s", StartedAt: "2026-12-07T00:00:00Z",
		Comparison: &evals.Comparison{
			Baselines: []evals.BaselineResult{{Baseline: evals.BaselineGrounded}},
			Skipped: []evals.SweepCell{
				{Variant: "p/b+default", Baseline: evals.BaselineResearch, Reason: "cost cap reached"},
			},
		},
	}
	md := r.Markdown()
	if !strings.Contains(md, "p/b+default") || !strings.Contains(md, "cost cap reached") {
		t.Errorf("comparison does not name the skipped cell:\n%s", md)
	}
}

// TestComparisonReport_ranksVariants checks that the ranking appears with its
// figure and its basis.
func TestComparisonReport_ranksVariants(t *testing.T) {
	r := evals.Report{
		Set: "s", StartedAt: "2026-12-07T00:00:00Z",
		Comparison: &evals.Comparison{
			Ranked: evals.RankVariants([]evals.VariantScore{
				{Name: "p/a+default", Quality: 0.8, CostUSD: 0.20},
				{Name: "p/b+default", Quality: 0.4, CostUSD: 0.20},
			}),
		},
	}
	md := r.Markdown()
	if !strings.Contains(md, "quality per dollar") && !strings.Contains(md, "Quality per dollar") {
		t.Errorf("comparison does not explain the ranking figure:\n%s", md)
	}
	if !strings.Contains(md, "4.00") {
		t.Errorf("comparison does not print the quality-per-dollar figure:\n%s", md)
	}
}

// TestComparisonReport_isDeterministic checks the byte-identical guarantee for a
// comparison report, which is the one an operator cites.
func TestComparisonReport_isDeterministic(t *testing.T) {
	build := func() evals.Report {
		return evals.Report{
			Set: "s", StartedAt: "2026-12-07T00:00:00Z",
			Comparison: &evals.Comparison{
				Baselines: []evals.BaselineResult{
					{Baseline: evals.BaselineResearch, Recall: map[int]float64{5: 1, 10: 1, 20: 1}, NDCG: 1, MRR: 1},
					{Baseline: evals.BaselineGrounded, Recall: map[int]float64{5: 0.5, 10: 0.5, 20: 0.5}, NDCG: 0.5, MRR: 0.5},
				},
				Ranked: evals.RankVariants([]evals.VariantScore{
					{Name: "a", Quality: 0.5, CostUSD: 0.1},
					{Name: "b", Quality: 0.5, CostUSD: 0.1},
				}),
			},
		}
	}
	first := build().Markdown()
	second := build().Markdown()
	if first != second {
		t.Fatal("two identical comparison reports differ")
	}
}
