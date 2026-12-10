package main

import (
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// TestJudgedPassRate is the single quality figure a sweep ranking compares.
func TestJudgedPassRate(t *testing.T) {
	tests := []struct {
		name string
		dims map[evals.Dimension]*evals.DimensionAgreement
		want float64
	}{
		{
			name: "all pass",
			dims: map[evals.Dimension]*evals.DimensionAgreement{
				evals.DimFaithfulness: {Compared: 2, Agreed: 2},
				evals.DimCompleteness: {Compared: 3, Agreed: 3},
			},
			want: 1,
		},
		{
			name: "half pass across dimensions",
			dims: map[evals.Dimension]*evals.DimensionAgreement{
				evals.DimFaithfulness: {Compared: 4, Agreed: 1},
			},
			want: 0.25,
		},
		{
			// Nothing judged is not a perfect score: an unmeasured variant must rank
			// last, not first.
			name: "nothing judged",
			dims: nil,
			want: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := judgedPassRate(tt.dims); got != tt.want {
				t.Fatalf("pass rate = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestSweepMatrix_coversEveryPair pins the shape the CLI's sweep relies on: two
// models and two rerankers are four variants, not two.
func TestSweepMatrix_coversEveryPair(t *testing.T) {
	matrix := evals.SweepMatrix(
		[]evals.ComponentRef{{Provider: "p", Model: "one"}, {Provider: "p", Model: "two"}},
		[]string{"none", "r1"},
	)
	if len(matrix) != 4 {
		t.Fatalf("variants = %d, want 4", len(matrix))
	}
	seen := make(map[string]bool, len(matrix))
	for _, v := range matrix {
		seen[v.Name] = true
	}
	for _, want := range []string{"p/one+none", "p/one+r1", "p/two+none", "p/two+r1"} {
		if !seen[want] {
			t.Errorf("variant %q is missing from %v", want, seen)
		}
	}
}
