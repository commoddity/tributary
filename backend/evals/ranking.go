// Ranking variants by quality per cost.
//
// The figure exists to make a component choice defensible: a report can say that a
// model bought four units of score per dollar and another bought two, rather than
// that one felt better. Two choices are deliberate and recorded here because a naive
// implementation would make the opposite one.
package evals

import "sort"

// VariantScore is one configuration's measured quality and cost.
type VariantScore struct {
	// Name identifies the variant in a report, for example a model id or a
	// model-plus-reranker pair.
	Name string `json:"name"`
	// Quality is the aggregate a report compares on: the fraction of judged
	// dimensions that passed, optionally blended with retrieval recall. It is a
	// number in [0, 1].
	Quality float64 `json:"quality"`
	// CostUSD is what the variant cost over the whole set.
	CostUSD float64 `json:"cost_usd"`
	// CostUnknown marks a variant whose spend was never measured.
	CostUnknown bool `json:"cost_unknown,omitempty"`
	// QualityPerDollar is Quality divided by CostUSD. Zero when the cost is unknown
	// or the variant scored nothing.
	QualityPerDollar float64 `json:"quality_per_dollar"`
}

// RankVariants orders variants best-first by quality per dollar.
//
// The rules, in order:
//
//  1. A variant with no recorded cost is not treated as free. Its spend was not
//     measured, and ranking it first would recommend exactly the configuration
//     nobody priced. It sorts after every priced variant with a non-zero score.
//  2. A variant that scored nothing sorts last regardless of cost: free and wrong is
//     still wrong.
//  3. Otherwise compare quality per dollar, descending.
//  4. Ties break on name ascending, so two runs over the same numbers agree.
//
// The input is not modified; the result is a new slice.
func RankVariants(in []VariantScore) []VariantScore {
	out := append([]VariantScore(nil), in...)
	for i := range out {
		switch {
		case out[i].CostUSD > 0:
			out[i].QualityPerDollar = out[i].Quality / out[i].CostUSD
			out[i].CostUnknown = false
		case out[i].CostUSD == 0 && out[i].Quality == 0:
			// Nothing measured. Leave both figures at zero; it sorts last.
			out[i].QualityPerDollar = 0
			out[i].CostUnknown = false
		default:
			// Real quality with no cost recorded: the cost is unknown, not zero.
			out[i].QualityPerDollar = 0
			out[i].CostUnknown = true
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		// A variant that scored nothing is last, whatever else is true of it.
		aZero, bZero := a.Quality == 0, b.Quality == 0
		if aZero != bZero {
			return bZero
		}
		// An unpriced variant with a real score never outranks a priced one.
		if a.CostUnknown != b.CostUnknown {
			return b.CostUnknown
		}
		if a.QualityPerDollar != b.QualityPerDollar {
			return a.QualityPerDollar > b.QualityPerDollar
		}
		return a.Name < b.Name
	})
	return out
}
