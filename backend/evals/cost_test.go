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
