// Agreement statistics for the judge.
//
// Raw percent agreement cannot tell a measuring instrument from a lenient one: a
// judge that passes everything agrees with a person who passes everything, and it
// agrees with itself on every re-run. Kappa subtracts the agreement that a constant
// verdict would earn anyway, so a saturated dimension reports that it never varies
// rather than a reassuring 100%.
package evals

import "math"

// Kappa is a chance-corrected agreement figure.
//
// Defined is false when the expected agreement is 1: with every rating the same,
// kappa's denominator is zero and the number is undefined rather than perfect. A
// caller must print that case as "no variation: cannot assess", because a dimension
// on which nothing ever fails is not a dimension.
type Kappa struct {
	Value     float64   `json:"value"`
	Defined   bool      `json:"defined"`
	N         int       `json:"n"`
	PassRates []float64 `json:"pass_rates,omitempty"`
}

// CohenKappa compares two raters over paired verdicts.
//
// The inputs are two sequences of the same item, so a[i] and b[i] are the same
// answer. Unequal lengths are a caller bug and report undefined rather than a
// figure computed from a misaligned pair.
func CohenKappa(a, b []bool) Kappa {
	if len(a) == 0 || len(a) != len(b) {
		return Kappa{}
	}
	n := len(a)
	agree := 0
	trueA, trueB := 0, 0
	for i := range a {
		if a[i] {
			trueA++
		}
		if b[i] {
			trueB++
		}
		if a[i] == b[i] {
			agree++
		}
	}
	pa := float64(trueA) / float64(n)
	pb := float64(trueB) / float64(n)
	pe := pa*pb + (1-pa)*(1-pb)
	out := Kappa{N: n, PassRates: []float64{pa, pb}}
	if pe >= 1 {
		return out
	}
	out.Value = (float64(agree)/float64(n) - pe) / (1 - pe)
	out.Defined = true
	return out
}

// FleissKappa measures agreement across raters on a fixed set of items.
//
// Fleiss's formula needs every item rated the same number of times, because the
// chance agreement one item contributes depends on that count. Rather than refusing
// the whole pool when a few items lost a repeat, the items rated the modal number of
// times are pooled and the rest are dropped: measured on the baseline controls, five
// judge errors out of 104 items otherwise left every dimension's stability undefined.
// N reports how many items were used, so a reader can see what was dropped.
func FleissKappa(items [][]bool) Kappa {
	if len(items) < 1 || len(items[0]) < 2 {
		return Kappa{}
	}
	counts := make(map[int]int, 4)
	for _, item := range items {
		counts[len(item)]++
	}
	// The modal rating count that is at least two; ties break towards the larger, so
	// a complete run is never mistaken for a partial one.
	best, bestN := 0, 0
	for k, v := range counts {
		if k < 2 {
			continue
		}
		if v > bestN || (v == bestN && k > best) {
			best, bestN = k, v
		}
	}
	if best == 0 {
		return Kappa{N: len(items)}
	}
	kept := make([][]bool, 0, bestN)
	for _, item := range items {
		if len(item) == best {
			kept = append(kept, item)
		}
	}
	items = kept
	n := best
	total := 0
	trueTotal := 0
	sumP := 0.0
	// Counts must be keyed deterministically, so a two-category problem uses its
	// own slots instead of a map.
	for _, item := range items {
		t := 0
		for _, v := range item {
			if v {
				t++
			}
		}
		f := n - t
		total += n
		trueTotal += t
		sumP += (float64(t*t) + float64(f*f) - float64(n)) / float64(n*(n-1))
	}
	itemsN := float64(len(items))
	pBar := sumP / itemsN
	pt := float64(trueTotal) / float64(total)
	pf := 1 - pt
	pe := pt*pt + pf*pf
	out := Kappa{N: len(items), PassRates: []float64{pt}}
	if pe >= 1 || math.IsNaN(pBar) {
		return out
	}
	out.Value = (pBar - pe) / (1 - pe)
	out.Defined = true
	return out
}

// NoVariation is the text a report shows in place of a kappa that could not be
// computed. It states the finding rather than hiding it: a dimension nobody ever
// fails has not been measured.
const NoVariation = "no variation: cannot assess"
