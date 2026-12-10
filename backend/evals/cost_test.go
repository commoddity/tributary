package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
)

// TestUnpricedModels is the guard against the most expensive possible bug in a
// paid feature: a model with no price row costs nothing, so the cap never fires
// and a run that should have stopped keeps spending.
func TestUnpricedModels(t *testing.T) {
	prices := model.NewPriceTable([]config.PriceRow{
		{Provider: "known", Model: "cheap", InputPerMtok: 1, OutputPerMtok: 2},
	})
	tests := []struct {
		name string
		hops []evals.ModelRef
		want []string
	}{
		{
			name: "every model priced",
			hops: []evals.ModelRef{{Provider: "known", Model: "cheap"}},
			want: nil,
		},
		{
			name: "one model unpriced",
			hops: []evals.ModelRef{{Provider: "known", Model: "cheap"}, {Provider: "other", Model: "pricey"}},
			want: []string{"other/pricey"},
		},
		{
			name: "several unpriced, sorted and deduplicated",
			hops: []evals.ModelRef{
				{Provider: "z", Model: "m"}, {Provider: "a", Model: "m"}, {Provider: "z", Model: "m"},
			},
			want: []string{"a/m", "z/m"},
		},
		{
			name: "no models at all",
			hops: nil,
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := evals.UnpricedModels(prices, tt.hops)
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Fatalf("unpriced = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestRequirePrices checks that the runner refuses to start rather than running
// for free, and that the error names every unpriced model so one fix is one edit.
func TestRequirePrices(t *testing.T) {
	prices := model.NewPriceTable(nil)
	err := evals.RequirePrices(prices, []evals.ModelRef{{Provider: "a", Model: "m"}, {Provider: "b", Model: "n"}})
	if err == nil {
		t.Fatal("expected an error when no model is priced")
	}
	for _, want := range []string{"a/m", "b/n", "price"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q does not mention %q", err, want)
		}
	}
	if err := evals.RequirePrices(prices, nil); err != nil {
		t.Fatalf("no models should need no prices: %v", err)
	}
}

// TestRequireReasoningPrices is the guard on a cap that looked healthy: a judge
// emits thousands of reasoning tokens per call, and a price row without a
// reasoning rate prices all of them at zero. Measured on stored research judge
// calls, about 70% of each call's billable tokens were reasoning.
func TestRequireReasoningPrices(t *testing.T) {
	priced := func(reasoning float64) model.PriceTable {
		return model.NewPriceTable([]config.PriceRow{{
			Provider: "fake", Model: "m",
			InputPerMtok: 1, OutputPerMtok: 2, ReasoningPerMtok: reasoning,
		}})
	}
	tests := []struct {
		name    string
		prices  model.PriceTable
		refs    []evals.ModelRef
		wantErr []string
	}{
		{
			name:   "a reasoning rate passes",
			prices: priced(0.28),
			refs:   []evals.ModelRef{{Provider: "fake", Model: "m"}},
		},
		{
			name:    "no reasoning rate is refused, naming the model and the key",
			prices:  priced(0),
			refs:    []evals.ModelRef{{Provider: "fake", Model: "m"}},
			wantErr: []string{"fake/m", "reasoning_per_mtok"},
		},
		{
			name:   "a model with no row at all is left to RequirePrices",
			prices: priced(0.28),
			refs:   []evals.ModelRef{{Provider: "other", Model: "n"}},
		},
		{
			name:    "a duplicated unpriced model is named once",
			prices:  priced(0),
			refs:    []evals.ModelRef{{Provider: "fake", Model: "m"}, {Provider: "fake", Model: "m"}},
			wantErr: []string{"fake/m"},
		},
		{
			name:   "no models at all",
			prices: priced(0),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := evals.RequireReasoningPrices(tt.prices, tt.refs)
			if len(tt.wantErr) == 0 {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("expected an error")
			}
			for _, want := range tt.wantErr {
				if !strings.Contains(err.Error(), want) {
					t.Fatalf("error %q does not mention %q", err, want)
				}
			}
			if strings.Count(err.Error(), "fake/m") != 1 {
				t.Fatalf("error names fake/m %d times, want once: %q", strings.Count(err.Error(), "fake/m"), err)
			}
		})
	}
}
