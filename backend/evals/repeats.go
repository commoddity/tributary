// Comparing several runs of the same configuration.
//
// A single run is a sample, not a value. Measured on this project: the same retrieval
// configuration run four times returned recall@5 in a range of 0.017, because the remote
// cross-encoder reranker orders the same passages slightly differently on each call. And a
// judged run varies further still, because generation is sampled.
//
// So a comparison is only honest when it reports two ranges and says whether they overlap.
// This file turns a set of saved reports into that statement, because doing it by hand is
// how a 0.017 difference gets reported as a finding.
package evals

import (
	"fmt"
	"sort"
	"strings"
)

// RunSample is one run's headline figures.
type RunSample struct {
	Name string `json:"name"`
	// Recall is recall@5.
	Recall float64 `json:"recall_at_5"`
	NDCG   float64 `json:"ndcg_at_10"`
	MRR    float64 `json:"mrr"`
	// Judged is the pass rate over judged dimensions, or zero when the run scored
	// retrieval only.
	Judged float64 `json:"judged"`
	// JudgedVerdicts is how many verdicts the rate was computed over.
	JudgedVerdicts int     `json:"judged_verdicts"`
	CostUSD        float64 `json:"cost_usd"`
}

// Range is the spread of one metric across samples.
type Range struct {
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
	Mean    float64 `json:"mean"`
	Samples int     `json:"samples"`
}

// Spread is the difference between the highest and lowest sample.
func (r Range) Spread() float64 { return r.Max - r.Min }

// Summary is several runs of one configuration.
type Summary struct {
	Label   string      `json:"label"`
	Samples []RunSample `json:"samples"`
	Recall  Range       `json:"recall_at_5"`
	NDCG    Range       `json:"ndcg_at_10"`
	MRR     Range       `json:"mrr"`
	Judged  Range       `json:"judged"`
	Cost    Range       `json:"cost_usd"`
}

// SampleOf extracts one report's headline figures.
//
// A report may be a retrieval run or a judged comparison run, and the two keep their results
// in different places. Both shapes are read so a comparison can mix them.
func SampleOf(name string, r Report) RunSample {
	out := RunSample{Name: name}
	if r.Retrieval != nil && r.Retrieval.Scores != nil {
		s := r.Retrieval.Scores
		out.Recall = s.Recall[5]
		out.NDCG = s.NDCG
		out.MRR = s.MRR
	}
	if r.Comparison != nil {
		for _, b := range r.Comparison.Baselines {
			pass, total := 0, 0
			for _, a := range b.Answers {
				for _, v := range a.Judgement.Verdicts {
					total++
					if v.Pass {
						pass++
					}
				}
			}
			if total > 0 {
				out.Judged = float64(pass) / float64(total)
				out.JudgedVerdicts += total
			}
			out.CostUSD += b.CostUSD
			// A baseline that also retrieved carries the retrieval figures, so a
			// judged run can report both.
			if out.Recall == 0 && b.Retrieves() {
				out.Recall = b.Recall[5]
				out.NDCG = b.NDCG
				out.MRR = b.MRR
			}
		}
	}
	out.CostUSD += r.TotalCostUSD
	return out
}

// Summarise computes the ranges for a group of samples.
func Summarise(label string, samples []RunSample) Summary {
	out := Summary{Label: label, Samples: samples}
	if len(samples) == 0 {
		return out
	}
	out.Recall = rangeOf(samples, func(s RunSample) float64 { return s.Recall })
	out.NDCG = rangeOf(samples, func(s RunSample) float64 { return s.NDCG })
	out.MRR = rangeOf(samples, func(s RunSample) float64 { return s.MRR })
	out.Judged = rangeOf(samples, func(s RunSample) float64 { return s.Judged })
	out.Cost = rangeOf(samples, func(s RunSample) float64 { return s.CostUSD })
	return out
}

func rangeOf(samples []RunSample, pick func(RunSample) float64) Range {
	out := Range{Min: pick(samples[0]), Max: pick(samples[0]), Samples: len(samples)}
	sum := 0.0
	for _, s := range samples {
		v := pick(s)
		if v < out.Min {
			out.Min = v
		}
		if v > out.Max {
			out.Max = v
		}
		sum += v
	}
	out.Mean = sum / float64(len(samples))
	return out
}

// Distinguishable reports whether two groups differ by more than their own spread.
//
// The test is deliberately crude and deliberately conservative: the gap between the group
// means must exceed the larger of the two spreads. A real significance test would need more
// samples than a handful of eval runs can afford, and the failure this guards against — a
// difference the size of the noise reported as a finding — is caught by a crude test.
//
// **A group of one run has no measured spread**, so its spread is zero and any difference
// would look distinguishable. That is the exact error this file exists to prevent, so a
// group with fewer than two runs can never be distinguished from anything: the answer is
// "not enough runs", not "different".
func Distinguishable(a, b Summary, metric func(Summary) Range) bool {
	ra, rb := metric(a), metric(b)
	if ra.Samples < 2 || rb.Samples < 2 {
		return false
	}
	gap := ra.Mean - rb.Mean
	if gap < 0 {
		gap = -gap
	}
	return gap > ra.Spread() && gap > rb.Spread()
}

// NeedsRepeat reports a group that cannot support any conclusion because it was run once.
func NeedsRepeat(s Summary, metric func(Summary) Range) bool {
	return metric(s).Samples < 2
}

// CompareMarkdown renders a comparison of groups, stating plainly whether the difference
// survives the noise.
func CompareMarkdown(groups []Summary, metricName string, metric func(Summary) Range) string {
	var b strings.Builder
	b.WriteString("## Comparison with repeats\n\n")
	fmt.Fprintf(&b, "Metric: %s. A group is one configuration run several times.\n\n", metricName)
	b.WriteString("| Configuration | Runs | Min | Max | Mean | Spread | Cost/run |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- | --- |\n")
	for _, g := range groups {
		r := metric(g)
		fmt.Fprintf(&b, "| %s | %d | %.3f | %.3f | %.3f | %.3f | $%.4f |\n",
			g.Label, r.Samples, r.Min, r.Max, r.Mean, r.Spread(), g.Cost.Mean)
	}
	b.WriteString("\n")
	for _, g := range groups {
		if NeedsRepeat(g, metric) {
			fmt.Fprintf(&b, "- **%s ran once.** One run is a sample, not a value: it cannot show a spread, "+
				"so no difference involving it can be called an effect. Run it at least twice more.\n", g.Label)
		}
	}
	for i := 0; i < len(groups); i++ {
		for j := i + 1; j < len(groups); j++ {
			if NeedsRepeat(groups[i], metric) || NeedsRepeat(groups[j], metric) {
				continue
			}
			if Distinguishable(groups[i], groups[j], metric) {
				fmt.Fprintf(&b, "- **%s vs %s: distinguishable.** The gap between the means is larger than either group's spread.\n",
					groups[i].Label, groups[j].Label)
				continue
			}
			fmt.Fprintf(&b, "- **%s vs %s: not distinguishable.** The difference is within the run-to-run spread; "+
				"more repeats or a larger set is needed before this can be called an effect.\n",
				groups[i].Label, groups[j].Label)
		}
	}
	return b.String()
}

// SortSamples orders samples by name so a rendered table never depends on input order.
func SortSamples(in []RunSample) {
	sort.SliceStable(in, func(i, j int) bool { return in[i].Name < in[j].Name })
}
