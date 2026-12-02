package model

import (
	"fmt"

	"github.com/commoddity/tributary/internal/config"
)

// PriceTable maps provider/model ids to per-million token USD rates.
type PriceTable map[string]config.PriceRow

// Cost is computed spend for one Usage snapshot.
type Cost struct {
	USD float64
}

// Key returns the lookup key for a provider and model id.
func Key(provider, model string) string {
	return fmt.Sprintf("%s/%s", provider, model)
}

// WithCost returns zero cost when no row exists.
func (u Usage) WithCost(table PriceTable, provider, model string) Cost {
	row, ok := table[Key(provider, model)]
	if !ok {
		return Cost{}
	}
	million := 1_000_000.0
	usd := float64(u.InputTokens)*row.InputPerMtok/million +
		float64(u.OutputTokens)*row.OutputPerMtok/million +
		float64(u.ReasoningTokens)*row.ReasoningPerMtok/million +
		float64(u.CachedInputTokens)*row.CachedInputPerMtok/million
	return Cost{USD: usd}
}

// NewPriceTable builds a table from validated config rows.
func NewPriceTable(rows []config.PriceRow) PriceTable {
	out := make(PriceTable, len(rows))
	for _, row := range rows {
		out[Key(row.Provider, row.Model)] = row
	}
	return out
}
