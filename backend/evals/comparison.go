// Comparison reporting: one report holding several baselines and several variants.
//
// The layout is chosen so that a baseline which retrieves well and answers badly is
// visible as a row rather than hidden inside an average. Retrieval and judged scores
// are separate columns for that reason, and a baseline that does not retrieve shows
// no retrieval figures at all rather than a zero.
package evals

import (
	"fmt"
	"sort"
	"strings"
)

// BaselineResult is one baseline's outcome over a set.
type BaselineResult struct {
	Baseline Baseline `json:"baseline"`
	// Recall is keyed by cutoff. A baseline that does not retrieve leaves it empty,
	// which the report shows as "does not retrieve" rather than as zero.
	Recall map[int]float64 `json:"recall,omitempty"`
	NDCG   float64         `json:"ndcg_at_10,omitempty"`
	MRR    float64         `json:"mrr,omitempty"`
	// Dimensions is the judged pass rate per dimension, which is what a judged
	// comparison actually compares.
	Dimensions map[Dimension]*DimensionAgreement `json:"dimensions,omitempty"`
	CostUSD    float64                           `json:"cost_usd"`
	Questions  int                               `json:"questions"`
	// Answers holds each question's answer and verdicts. A comparison that kept only
	// per-dimension totals could not answer the question a low score raises: was the
	// gold retrieved, or did the model misuse what it got? Those are different fixes,
	// and telling them apart needs the answer beside its passages.
	Answers []Answer `json:"answers,omitempty"`
	// Notes carries anything the arm had to say about itself: that the web leg was
	// unreachable, that a question was skipped, and so on.
	Notes []string `json:"notes,omitempty"`
}

// Retrieves reports whether this baseline produces ranked ids.
func (b BaselineResult) Retrieves() bool { return len(b.Recall) > 0 }

// comparableDimensions returns the dimensions every baseline was scored on, in report order.
//
// A comparison may only compare what both arms measured. A grounded arm is scored on the
// citation dimensions and an ungrounded one is not, so pooling every verdict into one
// percentage compares two rubrics and produces a number that looks like a verdict on the
// system. With no shared dimension the result is empty: a table of one arm's own rubric
// would read as a comparison.
//
// A leveled dimension is skipped even when both arms scored it. The research arm scores
// analytic depth from quoted checks and the plain-model arm scores it as one verdict with
// no sources, so the two are different constructs behind one name; pooling them would
// compare the rubrics rather than the systems.
func (c *Comparison) comparableDimensions() []Dimension {
	if len(c.Baselines) < 2 {
		return nil
	}
	var shared []Dimension
	for _, d := range AllDimensions {
		if IsReadingDimension(d) {
			continue
		}
		present := 0
		for _, b := range c.Baselines {
			if got, ok := b.Dimensions[d]; ok && got.Compared > 0 {
				present++
			}
		}
		if present == len(c.Baselines) {
			shared = append(shared, d)
		}
	}
	return shared
}

// Comparison is a report's comparison section.
type Comparison struct {
	// Baselines is in the order they were requested, so a reader compares what they
	// asked for.
	Baselines []BaselineResult `json:"baselines"`
	// Ranked is the sweep's variants, best first.
	Ranked []VariantScore `json:"ranked,omitempty"`
	// Estimate is the matrix's cost before it ran, kept so the report can show
	// what was expected beside what was spent.
	Estimate *SweepEstimate `json:"estimate,omitempty"`
	// Skipped names every cell that did not run.
	Skipped []SweepCell `json:"skipped,omitempty"`
}

// writeMarkdown renders the comparison.
func (c *Comparison) writeMarkdown(b *strings.Builder) {
	if c == nil {
		return
	}
	b.WriteString("## Comparison\n\n")

	if c.Estimate != nil {
		fmt.Fprintf(b, "Estimated at $%.2f before the run (%d runs). %s\n\n",
			c.Estimate.TotalUSD, c.Estimate.Cells, c.Estimate.Basis)
	}

	if len(c.Baselines) > 0 {
		b.WriteString("### Baselines\n\n")
		b.WriteString("| Baseline | Recall@5 | Recall@10 | Recall@20 | nDCG@10 | MRR | Judged | Cost |\n")
		b.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- |\n")
		for _, r := range sortedBaselines(c.Baselines) {
			recall5, recall10, recall20 := "—", "—", "—"
			ndcg, mrr := "—", "—"
			if r.Retrieves() {
				recall5 = fmt.Sprintf("%.3f", r.Recall[5])
				recall10 = fmt.Sprintf("%.3f", r.Recall[10])
				recall20 = fmt.Sprintf("%.3f", r.Recall[20])
				ndcg = fmt.Sprintf("%.3f", r.NDCG)
				mrr = fmt.Sprintf("%.3f", r.MRR)
			}
			fmt.Fprintf(b, "| %s | %s | %s | %s | %s | %s | %s | $%.4f |\n",
				r.Baseline, recall5, recall10, recall20, ndcg, mrr, judgedSummary(r.Dimensions), r.CostUSD)
		}
		b.WriteString("\n")
		if anyUngrounded(c.Baselines) {
			b.WriteString("A baseline marked *no retrieval* answered without consulting the corpus. Its " +
				"retrieval columns are dashes rather than zeroes: it was never asked to retrieve, and a " +
				"zero there would read as a failure rather than as the design.\n\n")
		}

		// The judged column above pools every verdict, and the arms are not scored on the
		// same rubric: an ungrounded answer cannot fail a citation dimension it was never
		// given. So the pooled percentages are not comparable, and this table is the only
		// honest cross-arm figure. Without it a reader sees "79% of 140 vs 78% of 40" and
		// concludes the corpus adds nothing.
		if shared := c.comparableDimensions(); len(shared) > 0 {
			b.WriteString("#### Comparable on every baseline\n\n")
			header := make([]string, 0, len(c.Baselines)+1)
			header = append(header, "Dimension")
			for _, r := range sortedBaselines(c.Baselines) {
				header = append(header, string(r.Baseline))
			}
			fmt.Fprintf(b, "| %s |\n", strings.Join(header, " | "))
			rule := make([]string, len(header))
			for i := range rule {
				rule[i] = "---"
			}
			fmt.Fprintf(b, "| %s |\n", strings.Join(rule, " | "))

			arms := sortedBaselines(c.Baselines)
			for _, d := range shared {
				cells := make([]string, 0, len(arms)+1)
				cells = append(cells, DimensionLabel(d))
				for _, r := range arms {
					a := r.Dimensions[d]
					cells = append(cells, fmt.Sprintf("%d/%d = %.0f%%",
						a.Agreed, a.Compared, 100*float64(a.Agreed)/float64(a.Compared)))
				}
				fmt.Fprintf(b, "| %s |\n", strings.Join(cells, " | "))
			}
			b.WriteString("\n**Only these dimensions are comparable.** The judged column above pools " +
				"every verdict, and the arms are scored on different rubrics by design — an ungrounded " +
				"answer cannot fail to cite what it was never given. Totalling them compares two " +
				"different questionnaires, so the pooled figure is not a verdict on the system.\n\n")

			// Name what was excluded, so a reader can see the rubric difference rather than
			// wonder why the pooled percentages moved.
			excluded := make([]string, 0, len(AllDimensions))
			for _, d := range AllDimensions {
				if containsDimension(shared, d) {
					continue
				}
				scored := make([]string, 0, len(arms))
				for _, r := range arms {
					if a, ok := r.Dimensions[d]; ok && a.Compared > 0 {
						scored = append(scored, string(r.Baseline))
					}
				}
				if len(scored) > 0 {
					excluded = append(excluded, fmt.Sprintf("%s (only %s)",
						DimensionLabel(d), strings.Join(scored, ", ")))
				}
			}
			if len(excluded) > 0 {
				fmt.Fprintf(b, "Scored on some arms but not scored on all, so excluded: %s.\n\n",
					strings.Join(excluded, "; "))
			}
		}
		for _, r := range sortedBaselines(c.Baselines) {
			if len(r.Notes) > 0 {
				fmt.Fprintf(b, "- **%s:** %s\n", r.Baseline, strings.Join(r.Notes, "; "))
			}
		}
		b.WriteString("\n")
	}

	if len(c.Ranked) > 0 {
		b.WriteString("### Variants ranked by quality per dollar\n\n")
		b.WriteString("| Rank | Variant | Quality | Cost | Quality per dollar | Note |\n")
		b.WriteString("| --- | --- | --- | --- | --- | --- |\n")
		for i, v := range c.Ranked {
			note := ""
			switch {
			case v.CostUnknown:
				note = "cost not measured, so not ranked on price"
			case v.Quality == 0:
				note = "scored nothing"
			}
			fmt.Fprintf(b, "| %d | %s | %.3f | $%.4f | %.2f | %s |\n",
				i+1, v.Name, v.Quality, v.CostUSD, v.QualityPerDollar, note)
		}
		b.WriteString("\nQuality per dollar is the judged pass rate divided by the variant's cost over the " +
			"whole set. A variant whose cost was not measured is sorted below every priced one rather " +
			"than treated as free.\n\n")
	}

	// Per-question detail, which is what makes a low score diagnosable: an answer
	// judged against passages that do not contain the gold is a retrieval failure,
	// while one that had the gold and misused it is a generation failure. The two
	// need different fixes, and the score alone cannot tell them apart.
	for _, r := range sortedBaselines(c.Baselines) {
		if len(r.Answers) == 0 {
			continue
		}
		fmt.Fprintf(b, "### %s — per question\n\n", r.Baseline)
		b.WriteString("| Question | Passed | Passages | Failed dimensions |\n")
		b.WriteString("| --- | --- | --- | --- |\n")
		for _, a := range r.Answers {
			failed := make([]string, 0, len(a.Judgement.Verdicts))
			for _, v := range a.Judgement.Verdicts {
				if !v.Pass {
					failed = append(failed, string(v.Dimension))
				}
			}
			sort.Strings(failed)
			passed := fmt.Sprintf("%d/%d", a.Judgement.PassCount(), len(a.Judgement.Verdicts))
			failText := strings.Join(failed, ", ")
			if failText == "" {
				failText = "—"
			}
			errText := ""
			if a.Err != "" {
				errText = " (error: " + a.Err + ")"
			}
			if len(a.Ungrounded) > 0 {
				parts := make([]string, 0, len(a.Ungrounded))
				for _, u := range a.Ungrounded {
					parts = append(parts, u.String())
				}
				failText += " · **unsourced: " + strings.Join(parts, "; ") + "**"
			}
			fmt.Fprintf(b, "| %s | %s | %d | %s%s |\n",
				a.QuestionID, passed, len(a.Passages), failText, errText)
		}
		b.WriteString("\n")
	}

	if len(c.Skipped) > 0 {
		b.WriteString("### Did not run\n\n")
		b.WriteString("| Variant | Baseline | Reason |\n| --- | --- | --- |\n")
		for _, s := range c.Skipped {
			fmt.Fprintf(b, "| %s | %s | %s |\n", s.Variant, s.Baseline, s.Reason)
		}
		b.WriteString("\nA matrix that did not finish is reported as a matrix that did not finish.\n\n")
	}
}

// sortedBaselines orders rows research-first, because research is the product's
// primary arm, then the rest alphabetically.
func sortedBaselines(in []BaselineResult) []BaselineResult {
	out := append([]BaselineResult(nil), in...)
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := baselineRank(out[i].Baseline), baselineRank(out[j].Baseline)
		if ri != rj {
			return ri < rj
		}
		return out[i].Baseline < out[j].Baseline
	})
	return out
}

func baselineRank(b Baseline) int {
	switch b {
	case BaselineResearch:
		return 0
	case BaselineGrounded:
		return 1
	case BaselinePlainLLM:
		return 2
	}
	return 9
}

func anyUngrounded(in []BaselineResult) bool {
	for _, r := range in {
		if r.Baseline.Ungrounded() {
			return true
		}
	}
	return false
}

// containsDimension reports whether dims holds d.
func containsDimension(dims []Dimension, d Dimension) bool {
	for _, got := range dims {
		if got == d {
			return true
		}
	}
	return false
}

// judgedSummary renders the judged dimensions as one cell, naming a dimension that
// failed outright rather than averaging the rest into a single figure.
func judgedSummary(dims map[Dimension]*DimensionAgreement) string {
	if len(dims) == 0 {
		return "—"
	}
	total, agreed := 0, 0
	keys := make([]Dimension, 0, len(dims))
	for d := range dims {
		keys = append(keys, d)
	}
	sort.Slice(keys, func(i, j int) bool { return dimensionRank(keys[i]) < dimensionRank(keys[j]) })
	for _, d := range keys {
		total += dims[d].Compared
		agreed += dims[d].Agreed
	}
	if total == 0 {
		return "—"
	}
	return fmt.Sprintf("%.0f%% of %d verdicts", 100*float64(agreed)/float64(total), total)
}
