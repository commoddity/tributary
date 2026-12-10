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
	// PerQuestion is each question's pass rate, so a pooled figure cannot hide a question
	// that swings while the rest are stable. Measured overnight: a pooled spread of 0.217
	// concealed four stable questions and one that moved 7 of 15 dimensions.
	PerQuestion map[string]float64 `json:"per_question,omitempty"`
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
	// PerQuestion is each question's pass rate across the runs, keyed by question id.
	PerQuestion map[string]Range `json:"per_question,omitempty"`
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
			per := make(map[string]float64, len(b.Answers))
			for _, a := range b.Answers {
				qPass, qTotal := 0, 0
				for _, v := range a.Judgement.Verdicts {
					total++
					qTotal++
					if v.Pass {
						pass++
						qPass++
					}
				}
				if qTotal > 0 {
					per[a.QuestionID] = float64(qPass) / float64(qTotal)
				}
			}
			if total > 0 {
				out.Judged = float64(pass) / float64(total)
				out.JudgedVerdicts += total
			}
			if len(per) > 0 {
				out.PerQuestion = per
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
	out.PerQuestion = perQuestionRanges(samples)
	return out
}

// perQuestionRanges summarises each question across the group, keeping only questions that
// appear in at least two runs. A question seen once has no spread, and printing 0.000 beside
// it would claim it is perfectly stable.
func perQuestionRanges(samples []RunSample) map[string]Range {
	byQuestion := make(map[string][]float64)
	for _, s := range samples {
		for q, rate := range s.PerQuestion {
			byQuestion[q] = append(byQuestion[q], rate)
		}
	}
	out := make(map[string]Range, len(byQuestion))
	for q, rates := range byQuestion {
		if len(rates) < 2 {
			continue
		}
		r := Range{Min: rates[0], Max: rates[0], Samples: len(rates)}
		sum := 0.0
		for _, v := range rates {
			if v < r.Min {
				r.Min = v
			}
			if v > r.Max {
				r.Max = v
			}
			sum += v
		}
		r.Mean = sum / float64(len(rates))
		out[q] = r
	}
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
// The test is crude and conservative on purpose: the gap between the group means must
// exceed the larger spread. A real significance test needs more samples than a handful of
// eval runs can afford, and this still catches the failure it guards against — a difference
// the size of the noise reported as a finding.
//
// **A group of one run has no measured spread**, so its spread is zero and any difference
// would look distinguishable. That is the exact error this file exists to prevent, so fewer
// than two runs means "not enough runs", not "different".
func Distinguishable(a, b Summary, metric func(Summary) Range) bool {
	return distinguishableRanges(metric(a), metric(b))
}

// NeedsRepeat reports a group that cannot support any conclusion because it was run once.
func NeedsRepeat(s Summary, metric func(Summary) Range) bool {
	return metric(s).Samples < 2
}

// distinguishableRanges is the comparison itself, on figures already computed. The rule lives
// here and nowhere else: CompareMarkdown has the ranges in hand and must not restate it.
func distinguishableRanges(a, b Range) bool {
	if a.Samples < 2 || b.Samples < 2 {
		return false
	}
	gap := a.Mean - b.Mean
	if gap < 0 {
		gap = -gap
	}
	return gap > a.Spread() && gap > b.Spread()
}

// groupView is one group's figures, computed once.
type groupView struct {
	label       string
	rng         Range
	cost        float64
	needsRepeat bool
}

// viewGroups reads every group's metric a single time.
//
// The pairwise report below asks the same questions about the same group n-1 times, and
// metric() walks every sample on each call. Reading once keeps that work linear instead of
// quadratic; the pair loop itself stays quadratic because it emits one line per pair, and a
// map cannot change that — there are n(n-1)/2 findings to write.
func viewGroups(groups []Summary, metric func(Summary) Range) []groupView {
	views := make([]groupView, len(groups))
	for i, g := range groups {
		r := metric(g)
		views[i] = groupView{label: g.Label, rng: r, cost: g.Cost.Mean, needsRepeat: r.Samples < 2}
	}
	return views
}

// CompareMarkdown renders a comparison of groups, stating plainly whether the difference
// survives the noise.
func CompareMarkdown(groups []Summary, metricName string, metric func(Summary) Range) string {
	var b strings.Builder
	views := viewGroups(groups, metric)

	b.WriteString("## Comparison with repeats\n\n")
	fmt.Fprintf(&b, "Metric: %s. A group is one configuration run several times.\n\n", metricName)
	b.WriteString("| Configuration | Runs | Min | Max | Mean | Spread | Cost/run |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- | --- |\n")
	for _, v := range views {
		fmt.Fprintf(&b, "| %s | %d | %.3f | %.3f | %.3f | %.3f | $%.4f |\n",
			v.label, v.rng.Samples, v.rng.Min, v.rng.Max, v.rng.Mean, v.rng.Spread(), v.cost)
	}
	b.WriteString("\n")
	for _, v := range views {
		if v.needsRepeat {
			fmt.Fprintf(&b, "- **%s ran once.** One run is a sample, not a value: it cannot show a spread, "+
				"so no difference involving it can be called an effect. Run it at least twice more.\n", v.label)
		}
	}
	// One line per pair, and a pair is a finding: three configurations make three comparisons,
	// not a summary of them. So this stays pairwise — n(n-1)/2 is the table's contract, and a
	// map on pairs would only trade an ordered read for an unordered one. The figures are
	// already computed by viewGroups, so each comparison is a few float operations.
	for i, a := range views {
		for _, other := range views[i+1:] {
			if a.needsRepeat || other.needsRepeat {
				continue
			}
			if distinguishableRanges(a.rng, other.rng) {
				fmt.Fprintf(&b, "- **%s vs %s: distinguishable.** The gap between the means is larger than either group's spread.\n",
					a.label, other.label)
				continue
			}
			fmt.Fprintf(&b, "- **%s vs %s: not distinguishable.** The difference is within the run-to-run spread; "+
				"more repeats or a larger set is needed before this can be called an effect.\n",
				a.label, other.label)
		}
	}
	writePerQuestion(&b, groups)
	return b.String()
}

// questionNames is the union of every group's questions, sorted.
//
// The union matters: reading only the first group dropped a question that a later
// configuration had measured, so the table silently showed fewer questions than the run held.
func questionNames(groups []Summary) []string {
	seen := make(map[string]struct{})
	for _, g := range groups {
		for q := range g.PerQuestion {
			seen[q] = struct{}{}
		}
	}
	names := make([]string, 0, len(seen))
	for q := range seen {
		names = append(names, q)
	}
	sort.Strings(names)
	return names
}

// writePerQuestion prints each question's spread across the repeats.
//
// A pooled rate answers "is the system stable", which is the wrong question: measured
// overnight, four questions held within one verdict and one moved seven, and the pooled
// number reported only that something was unstable. This table says which.
func writePerQuestion(b *strings.Builder, groups []Summary) {
	if len(groups) == 0 {
		return
	}
	names := questionNames(groups)
	if len(names) == 0 {
		return
	}

	b.WriteString("\n### Per question\n\n")
	b.WriteString("A pooled rate hides which question moves. This is the same data read one question at a time.\n\n")
	b.WriteString("| Question |")
	for _, g := range groups {
		fmt.Fprintf(b, " %s min–max |", g.Label)
	}
	b.WriteString(" Spread |\n| --- |")
	for range groups {
		b.WriteString(" --- |")
	}
	b.WriteString(" --- |\n")
	for _, q := range names {
		fmt.Fprintf(b, "| %s |", q)
		worst := 0.0
		// One cell per group is the table's contract, so this walk is output-bound; the
		// per-group lookup is a map read and cannot be made cheaper.
		for _, g := range groups {
			r, ok := g.PerQuestion[q]
			if !ok {
				b.WriteString(" — |")
				continue
			}
			fmt.Fprintf(b, " %.0f–%.0f%% |", 100*r.Min, 100*r.Max)
			if sp := r.Spread(); sp > worst {
				worst = sp
			}
		}
		fmt.Fprintf(b, " %.0f pt |\n", 100*worst)
	}
	b.WriteString("\n")
}

// SortSamples orders samples by name so a rendered table never depends on input order.
func SortSamples(in []RunSample) {
	sort.SliceStable(in, func(i, j int) bool { return in[i].Name < in[j].Name })
}
