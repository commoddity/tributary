// Agreement statistics for the judge.
package evals

import "math"

// Kappa is a chance-corrected agreement figure.
type Kappa struct {
	Value     float64   `json:"value"`
	Defined   bool      `json:"defined"`
	N         int       `json:"n"`
	PassRates []float64 `json:"pass_rates,omitempty"`
}

// CohenKappa compares two raters over paired verdicts.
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
func FleissKappa(items [][]bool) Kappa {
	if len(items) < 1 || len(items[0]) < 2 {
		return Kappa{}
	}
	counts := make(map[int]int, 4)
	for _, item := range items {
		counts[len(item)]++
	}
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
