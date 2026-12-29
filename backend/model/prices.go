package model

import (
	"fmt"
	"sort"
	"strings"

	"github.com/commoddity/tributary/backend/config"
)

// ModelRef names one configured hop so startup can refuse it when unpriced.
type ModelRef struct {
	Provider string
	Model    string
	Kind     string
}

// RequirePrices refuses a configured chain hop that has no models.prices row.
//
// A fake provider is skipped: a development stack runs on the scripted model and
// has no price sheet. Every other hop that spends money must be priced, or the
// monthly cap never sees that spend.
func RequirePrices(prices PriceTable, refs []ModelRef) error {
	var missing []string
	seen := make(map[string]struct{}, len(refs))
	for _, ref := range refs {
		if strings.EqualFold(strings.TrimSpace(ref.Kind), "fake") {
			continue
		}
		key := Key(ref.Provider, ref.Model)
		if _, ok := prices.Lookup(ref.Provider, ref.Model); ok {
			continue
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		missing = append(missing, key)
	}
	if len(missing) == 0 {
		return nil
	}
	sort.Strings(missing)
	return fmt.Errorf(
		"model: no price for %s, so the monthly cap could not see its spend; add a models.prices row for each",
		strings.Join(missing, ", "))
}

// ChainRefs returns the hops a config's chains name, so startup can price them.
func ChainRefs(chat, utility, judge []config.ChainEntry, providers map[string]config.ProviderConfig) []ModelRef {
	out := make([]ModelRef, 0, len(chat)+len(utility)+len(judge))
	for _, entries := range [][]config.ChainEntry{chat, utility, judge} {
		for _, entry := range entries {
			kind := providers[entry.Provider].Kind
			out = append(out, ModelRef{Provider: entry.Provider, Model: entry.Model, Kind: kind})
		}
	}
	return out
}
