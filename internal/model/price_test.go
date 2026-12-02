package model

import (
	"testing"

	"github.com/commoddity/tributary/internal/config"
)

func TestUsage_withCost(t *testing.T) {
	table := NewPriceTable([]config.PriceRow{
		{Provider: "p", Model: "m", InputPerMtok: 1, OutputPerMtok: 2},
	})
	u := Usage{InputTokens: 1_000_000, OutputTokens: 500_000}
	cost := u.WithCost(table, "p", "m")
	if cost.USD != 2.0 {
		t.Fatalf("usd=%v", cost.USD)
	}
	if u.WithCost(table, "x", "y").USD != 0 {
		t.Fatal("missing row should be zero")
	}
}
