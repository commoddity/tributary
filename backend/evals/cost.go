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

// RequireReasoningPrices refuses a run whose models bill reasoning tokens at
// zero.
//
// A judge emits thousands of reasoning tokens per call — measured at about 17,400
// against 760 output tokens on stored research judgements — so a price row with
// only input and output rates leaves roughly 70% of each call's billable tokens
// unpriced. The cap then reads a fraction of the bill and never fires. A model
// with no row at all is RequirePrices' to refuse, so it is skipped here.
func RequireReasoningPrices(prices model.PriceTable, refs []ModelRef) error {
	seen := make(map[string]struct{}, len(refs))
	var unpriced []string
	for _, ref := range refs {
		key := model.Key(ref.Provider, ref.Model)
		row, ok := prices.Lookup(ref.Provider, ref.Model)
		if !ok {
			continue
		}
		// Both sheets must price reasoning: a run that starts in one window and ends in
		// the other would otherwise have half its bill invisible to the cap.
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
		// The provider is not named because the same advice holds for every vendor:
		// thinking-mode providers bill reasoning as output, so a row without a
		// reasoning rate hides most of a judge call from the cap.
		"evals: %s price reasoning at zero, but the judge bills thousands of reasoning tokens per call; "+
			"add reasoning_per_mtok to each models.prices row (thinking-mode models bill reasoning as output)",
		strings.Join(unpriced, ", "))
}

// RequirePrices refuses a run whose models cannot be priced.
//
// The cap is only meaningful if spend is measured, and spend is only measured if
// every call has a rate. Naming each unpriced model turns one fix into one edit
// to the config rather than a hunt through the code.
func RequirePrices(prices model.PriceTable, refs []ModelRef) error {
	missing := UnpricedModels(prices, refs)
	if len(missing) == 0 {
		return nil
	}
	return fmt.Errorf(
		"evals: no price for %s, so the cost cap could not be enforced; add a models.prices row for each",
		strings.Join(missing, ", "))
}
