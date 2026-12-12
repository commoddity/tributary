// Cost safety. A model with no price row costs zero, and a run whose spend is
// always zero never reaches its cap. That failure is silent and the bill is real,
// so an unpriced model is a refusal to start rather than a warning.
package evals

import (
	"fmt"
	"sort"
	"strings"

	"github.com/commoddity/tributary/backend/model"
)

// ModelRef names one provider and model a run may call.
type ModelRef struct {
	Provider string
	Model    string
}

// UnpricedModels returns the provider/model keys in refs that have no price row,
// sorted and without duplicates so the message names each one once.
func UnpricedModels(prices model.PriceTable, refs []ModelRef) []string {
	seen := make(map[string]struct{}, len(refs))
	out := make([]string, 0, len(refs))
	for _, ref := range refs {
		key := model.Key(ref.Provider, ref.Model)
		if _, ok := prices.Lookup(ref.Provider, ref.Model); ok {
			continue
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

func RequireReasoningPrices(prices model.PriceTable, refs []ModelRef) error {
	seen := make(map[string]struct{}, len(refs))
	var unpriced []string
	for _, ref := range refs {
		key := model.Key(ref.Provider, ref.Model)
		row, ok := prices.Lookup(ref.Provider, ref.Model)
		if !ok {
			continue
		}
		if row.ReasoningPerMtok <= 0 || (row.OffPeak != nil && row.OffPeak.ReasoningPerMtok <= 0) {
			if _, dup := seen[key]; dup {
				continue
			}
			seen[key] = struct{}{}
			unpriced = append(unpriced, key)
		}
	}
	if len(unpriced) == 0 {
		return nil
	}
	sort.Strings(unpriced)
	return fmt.Errorf(
		"evals: %s price reasoning at zero, but the judge bills thousands of reasoning tokens per call; "+
			"add reasoning_per_mtok to each models.prices row (thinking-mode models bill reasoning as output)",
		strings.Join(unpriced, ", "))
}

// RequirePrices refuses a run whose models cannot be priced.
func RequirePrices(prices model.PriceTable, refs []ModelRef) error {
	missing := UnpricedModels(prices, refs)
	if len(missing) == 0 {
		return nil
	}
	return fmt.Errorf(
		"evals: no price for %s, so the cost cap could not be enforced; add a models.prices row for each",
		strings.Join(missing, ", "))
}
