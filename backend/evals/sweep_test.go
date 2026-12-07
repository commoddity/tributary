package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// TestSweepMatrix_shape checks that a model list and a reranker list produce one
// variant per pair, and that the matrix is ordered deterministically.
func TestSweepMatrix_shape(t *testing.T) {
	got := evals.SweepMatrix(
		[]evals.ComponentRef{{Provider: "p", Model: "a"}, {Provider: "p", Model: "b"}},
		[]string{"none", "r1"},
	)
	if len(got) != 4 {
		t.Fatalf("variants = %d, want 4", len(got))
	}
	want := []string{"p/a+none", "p/a+r1", "p/b+none", "p/b+r1"}
	for i, name := range want {
		if got[i].Name != name {
			t.Fatalf("variant %d = %q, want %q", i, got[i].Name, name)
		}
	}
}

// TestSweepMatrix_noRerankerListIsOneVariant records that an empty list means the
// configured reranker, not zero variants.
func TestSweepMatrix_noRerankerListIsOneVariant(t *testing.T) {
	got := evals.SweepMatrix([]evals.ComponentRef{{Provider: "p", Model: "a"}}, nil)
	if len(got) != 1 {
		t.Fatalf("variants = %d, want 1", len(got))
	}
	if got[0].Reranker != "" {
		t.Fatalf("reranker = %q, want the configured one", got[0].Reranker)
	}
}

// TestSweepEstimate_pricesTheWholeMatrix is the guard that matters: a sweep
// multiplies spend, so the estimate must cover every cell before the first call. An
// estimate that priced one variant would let an operator approve four.
func TestSweepEstimate_pricesTheWholeMatrix(t *testing.T) {
	matrix := evals.SweepMatrix(
		[]evals.ComponentRef{{Provider: "p", Model: "a"}, {Provider: "p", Model: "b"}},
		[]string{"none", "r1"},
	)
	est := evals.EstimateSweep(evals.SweepRequest{
		Matrix:    matrix,
		Baselines: []evals.Baseline{evals.BaselineGrounded},
		Questions: 10,
		CostEach:  0.05,
		Basis:     "measured: one grounded answer on this set averaged $0.05",
	})
	// 4 variants × 1 baseline × 10 questions × $0.05 = $2.00.
	if got := est.TotalUSD; got != 2.0 {
		t.Fatalf("total = %v, want 2", got)
	}
	if est.Cells != 40 {
		t.Fatalf("cells = %d, want 40", est.Cells)
	}
	if !strings.Contains(est.Basis, "measured") {
		t.Fatalf("estimate does not say how it was reached: %q", est.Basis)
	}
}

// TestSweepEstimate_researchCostsMore records that the research arm is priced as a
// job rather than as one generation, because it is a plan and a harvest per
// question.
func TestSweepEstimate_researchCostsMore(t *testing.T) {
	matrix := evals.SweepMatrix([]evals.ComponentRef{{Provider: "p", Model: "a"}}, nil)
	cheap := evals.EstimateSweep(evals.SweepRequest{
		Matrix: matrix, Baselines: []evals.Baseline{evals.BaselineGrounded},
		Questions: 10, CostEach: 0.01,
	})
	expensive := evals.EstimateSweep(evals.SweepRequest{
		Matrix: matrix, Baselines: []evals.Baseline{evals.BaselineResearch},
		Questions: 10, CostEach: 0.01,
	})
	if expensive.TotalUSD <= cheap.TotalUSD {
		t.Fatalf("research estimate %v is not above grounded %v", expensive.TotalUSD, cheap.TotalUSD)
	}
}

// TestSweepEstimate_overCapIsRefused checks the refusal: an estimate above the cap
// stops the run before the first call, rather than part-way through the matrix.
func TestSweepEstimate_overCapIsRefused(t *testing.T) {
	est := evals.EstimateSweep(evals.SweepRequest{
		Matrix:    evals.SweepMatrix([]evals.ComponentRef{{Provider: "p", Model: "a"}}, nil),
		Baselines: []evals.Baseline{evals.BaselineResearch},
		Questions: 50, CostEach: 0.10,
	})
	if err := est.WithinCap(1.00); err == nil {
		t.Fatalf("an estimate of %v was accepted against a $1 cap", est.TotalUSD)
	}
	if err := est.WithinCap(100); err != nil {
		t.Fatalf("an affordable estimate was refused: %v", err)
	}
}

// TestSweepPlan_namesSkippedCells records that a capped matrix says which cells did
// not run. A report listing four variants where two were skipped is a lie.
func TestSweepPlan_namesSkippedCells(t *testing.T) {
	matrix := evals.SweepMatrix(
		[]evals.ComponentRef{{Provider: "p", Model: "a"}, {Provider: "p", Model: "b"}},
		nil,
	)
	plan := evals.NewSweepPlan(matrix, []evals.Baseline{evals.BaselineGrounded}, 10)
	// Run the first cell only.
	plan.MarkRun(matrix[0], evals.BaselineGrounded, 10)
	plan.MarkSkipped(matrix[1], evals.BaselineGrounded, "cost cap reached")

	skipped := plan.Skipped()
	if len(skipped) != 1 || skipped[0].Variant != "p/b+default" {
		t.Fatalf("skipped = %+v", skipped)
	}
	if !strings.Contains(skipped[0].Reason, "cap") {
		t.Fatalf("skip reason = %q", skipped[0].Reason)
	}
}
