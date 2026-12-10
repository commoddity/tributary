package usage_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/usage"
)

func priceTable() model.PriceTable {
	return model.NewPriceTable([]config.PriceRow{
		{Provider: "deepseek", Model: "flash", InputPerMtok: 0.14, OutputPerMtok: 0.28},
	})
}

func TestPromptTokens(t *testing.T) {
	tests := []struct {
		name  string
		bytes int
		want  int
	}{
		{name: "empty", bytes: 0, want: 0},
		{name: "one byte still costs a token", bytes: 1, want: 1},
		{name: "four bytes", bytes: 4, want: 1},
		{name: "five bytes rounds up", bytes: 5, want: 2},
		{name: "a kilobyte", bytes: 1024, want: 256},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := usage.PromptTokens(tt.bytes); got != tt.want {
				t.Fatalf("PromptTokens(%d) = %d, want %d", tt.bytes, got, tt.want)
			}
		})
	}
}

func TestEstimate(t *testing.T) {
	tests := []struct {
		name        string
		prices      model.PriceTable
		maxOutput   int
		promptBytes int
		want        float64
	}{
		{
			name:        "input plus a full output budget",
			prices:      priceTable(),
			maxOutput:   1000,
			promptBytes: 4000,
			// 1000 input tokens * 0.14/Mtok + 1000 output * 0.28/Mtok
			want: 1000*0.14/1e6 + 1000*0.28/1e6,
		},
		{
			name:        "no prompt still reserves the output budget",
			prices:      priceTable(),
			maxOutput:   1000,
			promptBytes: 0,
			want:        1000 * 0.28 / 1e6,
		},
		{
			name:        "an empty table estimates zero",
			prices:      model.NewPriceTable(nil),
			maxOutput:   1000,
			promptBytes: 4000,
			want:        0,
		},
		{
			// A zero table, which a caller gets by not configuring prices at all, must
			// not panic or price anything.
			name:        "a zero table estimates zero",
			prices:      model.PriceTable{},
			maxOutput:   1000,
			promptBytes: 4000,
			want:        0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := usage.Estimator{Prices: tt.prices, MaxOutput: tt.maxOutput}
			got := e.Estimate(tt.promptBytes, "deepseek", "flash")
			if diff := got - tt.want; diff > 1e-12 || diff < -1e-12 {
				t.Fatalf("Estimate = %v, want %v", got, tt.want)
			}
		})
	}
}
