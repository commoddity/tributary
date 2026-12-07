package evals_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// TestRankVariants covers the arithmetic that decides a default component: a
// variant's quality divided by what it cost, with the edge cases that make a naive
// implementation divide by zero or reorder unpredictably.
func TestRankVariants(t *testing.T) {
	tests := []struct {
		name    string
		in      []evals.VariantScore
		want    []string
		mustNot []string
	}{
		{
			name: "best quality per dollar wins even at lower quality",
			in: []evals.VariantScore{
				{Name: "expensive-accurate", Quality: 0.9, CostUSD: 0.90},
				{Name: "cheap-good-enough", Quality: 0.5, CostUSD: 0.05},
			},
			want: []string{"cheap-good-enough", "expensive-accurate"},
		},
		{
			name: "a tie is broken by name so two runs agree",
			in: []evals.VariantScore{
				{Name: "b-variant", Quality: 0.5, CostUSD: 0.10},
				{Name: "a-variant", Quality: 0.5, CostUSD: 0.10},
			},
			want: []string{"a-variant", "b-variant"},
		},
		{
			name: "zero quality ranks last regardless of cost",
			in: []evals.VariantScore{
				{Name: "free-and-wrong", Quality: 0, CostUSD: 0},
				{Name: "costly-and-right", Quality: 0.8, CostUSD: 0.80},
			},
			want: []string{"costly-and-right", "free-and-wrong"},
		},
		{
			// Zero cost with real quality is an unmeasured cost, not a free variant.
			// See TestRankVariants_zeroCostIsNotAPriceWinner for why.
			name: "an unpriced variant sorts after a priced one",
			in: []evals.VariantScore{
				{Name: "priced", Quality: 0.9, CostUSD: 0.30},
				{Name: "unpriced", Quality: 0.9, CostUSD: 0},
			},
			want: []string{"priced", "unpriced"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := evals.RankVariants(tt.in)
			if len(got) != len(tt.want) {
				t.Fatalf("ranked %d variants, want %d", len(got), len(tt.want))
			}
			for i, name := range tt.want {
				if got[i].Name != name {
					t.Fatalf("rank %d = %q, want %q (full order: %v)", i, got[i].Name, name, namesOf(got))
				}
			}
		})
	}
}

// TestRankVariants_zeroCostIsNotAPriceWinner records a deliberate choice: a variant
// with no recorded cost is not treated as free. An unpriced run has unknown cost, and
// ranking it first would recommend exactly the configuration whose spend nobody
// measured.
func TestRankVariants_zeroCostIsNotAPriceWinner(t *testing.T) {
	ranked := evals.RankVariants([]evals.VariantScore{
		{Name: "unpriced", Quality: 0.5, CostUSD: 0},
		{Name: "priced", Quality: 0.5, CostUSD: 0.10},
	})
	if ranked[0].Name != "priced" {
		t.Fatalf("an unpriced variant outranked a priced one with the same quality: %v", namesOf(ranked))
	}
	if !ranked[len(ranked)-1].CostUnknown {
		t.Fatal("an unpriced variant must be marked cost unknown")
	}
}

// TestRankVariants_qualityPerDollar is the exact figure a report prints.
func TestRankVariants_qualityPerDollar(t *testing.T) {
	ranked := evals.RankVariants([]evals.VariantScore{
		{Name: "a", Quality: 0.8, CostUSD: 0.20},
		{Name: "b", Quality: 0.4, CostUSD: 0.20},
	})
	if ranked[0].Name != "a" {
		t.Fatalf("order = %v, want a first", namesOf(ranked))
	}
	// 0.8 / 0.2 = 4.0 quality per dollar.
	if got := ranked[0].QualityPerDollar; got != 4.0 {
		t.Fatalf("quality per dollar = %v, want 4", got)
	}
	if got := ranked[1].QualityPerDollar; got != 2.0 {
		t.Fatalf("quality per dollar = %v, want 2", got)
	}
}

func namesOf(v []evals.VariantScore) []string {
	out := make([]string, len(v))
	for i := range v {
		out[i] = v[i].Name
	}
	return out
}
