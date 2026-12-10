package evals

import (
	"fmt"
	"sort"
	"strings"
)

// JudgeAgreement is how often a judge returns the same verdict for the same answer.
//
// This is the instrument's own noise floor, and it bounds every claim made with the instrument.
// A run whose scores differ by three points between configurations cannot be read as a finding
// if the judge itself re-scores one answer differently on half its dimensions.
type JudgeAgreement struct {
	Label string
	// Answers is how many distinct answers were re-scored.
	Answers int
	// Runs is how many times each answer was submitted.
	Runs int
	// Verdicts counts one dimension of one answer across the runs.
	Verdicts int
	// Unstable is verdicts that did not come back the same every time.
	Unstable int
	// Flipped counts dimensions where the majority pass/fail was not the original verdict.
	Flipped int
	// PerDimension is the share of runs agreeing with that dimension's modal verdict.
	PerDimension map[Dimension]float64
	// Errors is judge calls that failed outright, which are neither stable nor unstable.
	Errors int
	// ratings keeps each item's pass/fail sequence per dimension, so stability can be
	// stated as a chance-corrected Fleiss kappa rather than a raw share. A dimension
	// that passes on every run has 100% agreement and no measurable stability, and the
	// kappa is where that shows.
	ratings map[Dimension][][]bool
}

// Agreement is the share of verdicts that were identical across every run, 0..1.
func (a JudgeAgreement) Agreement() float64 {
	if a.Verdicts == 0 {
		return 0
	}
	return float64(a.Verdicts-a.Unstable) / float64(a.Verdicts)
}

// AddVerdict records one dimension's outcomes across the runs of one answer.
//
// A dimension that failed on some runs and passed on others is the finding: it means the same
// text and the same rubric produced a different judgement, so the judge is not a measuring
// instrument at that granularity.
func (a *JudgeAgreement) AddVerdict(d Dimension, passes []bool) {
	if len(passes) < 2 {
		return
	}
	a.Verdicts++
	passed := 0
	for _, p := range passes {
		if p {
			passed++
		}
	}
	// Unstable means not unanimous. A 2-1 split is as unstable as a 1-2 split for this purpose,
	// because either way a re-run could change the score.
	if passed != 0 && passed != len(passes) {
		a.Unstable++
	}
	modal := float64(max(passed, len(passes)-passed)) / float64(len(passes))
	if a.PerDimension == nil {
		a.PerDimension = make(map[Dimension]float64)
	}
	if prev, ok := a.PerDimension[d]; ok {
		a.PerDimension[d] = (prev + modal) / 2
	} else {
		a.PerDimension[d] = modal
	}
	if a.ratings == nil {
		a.ratings = make(map[Dimension][][]bool)
	}
	a.ratings[d] = append(a.ratings[d], append([]bool(nil), passes...))
}

// Kappa returns the chance-corrected stability of one dimension across its items.
//
// Raw agreement cannot separate a steady instrument from one that passes
// everything. A dimension whose every run passes reports 100% agreement and no
// measurable stability, which Defined false states.
func (a JudgeAgreement) Kappa(d Dimension) Kappa {
	return FleissKappa(a.ratings[d])
}

// RenderJudgeAgreement states the instrument's noise floor.
func RenderJudgeAgreement(a JudgeAgreement) string {
	var b strings.Builder
	b.WriteString("# Judge agreement: the instrument's own noise floor\n\n")
	fmt.Fprintf(&b, "- Run: `%s`\n", a.Label)
	fmt.Fprintf(&b, "- Answers re-scored: **%d**, each **%d** times\n", a.Answers, a.Runs)
	b.WriteString("- The same text, the same rubric, the same passages. Nothing changed between runs.\n\n")

	if a.Verdicts == 0 {
		b.WriteString("No verdicts were compared.\n")
		return b.String()
	}

	fmt.Fprintf(&b, "## Result\n\n**%.0f%% of verdicts were identical on every run** (%d of %d). ",
		100*a.Agreement(), a.Verdicts-a.Unstable, a.Verdicts)
	if a.Unstable == 0 {
		b.WriteString("Every dimension came back the same each time, so a score difference between " +
			"configurations is a difference in what was judged rather than in the judging.\n\n")
	} else {
		fmt.Fprintf(&b, "%d verdict(s) changed between runs of the same answer.\n\n", a.Unstable)
	}

	if len(a.PerDimension) > 0 {
		b.WriteString("### By dimension\n\n")
		b.WriteString("| Dimension | Agreement | Kappa |\n| --- | --- | --- |\n")
		dims := make([]Dimension, 0, len(a.PerDimension))
		for d := range a.PerDimension {
			dims = append(dims, d)
		}
		sort.Slice(dims, func(i, j int) bool { return a.PerDimension[dims[i]] < a.PerDimension[dims[j]] })
		for _, d := range dims {
			k := a.Kappa(d)
			kappa := NoVariation
			if k.Defined {
				kappa = fmt.Sprintf("%.2f", k.Value)
			}
			fmt.Fprintf(&b, "| %s | %.0f%% | %s |\n", DimensionLabel(d), 100*a.PerDimension[d], kappa)
		}
		b.WriteString("\nThe lowest rows are the dimensions a re-run is most likely to change, " +
			"so they are the ones to weight least in a small comparison.\n\n")
		b.WriteString("Kappa is agreement after subtracting what a constant verdict would earn by " +
			"chance. A dimension that passes on every run shows 100% agreement and no kappa, " +
			"because a verdict that never varies is not a measurement.\n\n")
	}

	b.WriteString("## How to use this number\n\n")
	b.WriteString("A difference between two configurations is only a finding if it is larger than " +
		"the variation this document measures. If the judge re-scores a tenth of its verdicts " +
		"differently when nothing changed, a three-point difference between two runs of eleven " +
		"questions is not distinguishable from re-rolling the judge.\n")
	return b.String()
}
