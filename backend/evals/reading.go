// Reading checks: the fault-finding half of the rubric.
//
// Three dimensions — dialectical structure, analytic depth and sense accuracy —
// passed on every stored report, which is what a metric that cannot fail looks like.
// A positive quality ("does it explain?") invites confirmation; a named defect with a
// quote that code can find does not. The judge reports evidence here and code decides
// the level, so a fluent report cannot talk its way past a fault it wrote.
package evals

import (
	"fmt"
	"strings"

	"github.com/commoddity/tributary/backend/reading"
)

// CheckKind decides what a present check means.
type CheckKind string

const (
	// CheckHardFault caps the dimension at level 1 when it is present. These are the
	// failures that make the dimension's question unanswerable by that report.
	CheckHardFault CheckKind = "hard_fault"
	// CheckSoftFault caps at level 2: the report is doing the thing badly rather
	// than not at all.
	CheckSoftFault CheckKind = "soft_fault"
	// CheckRequirement is what a good report does. Absent with evidence caps at
	// level 2.
	CheckRequirement CheckKind = "requirement"
)

// ReadingCheck is one named fault or requirement the judge must answer.
type ReadingCheck struct {
	ID        string
	Dimension Dimension
	Kind      CheckKind
	Text      string
	// Targeted marks a check that exists only because the question named a sense,
	// tension or mechanism. A dimension with no targeted checks reports Untargeted,
	// because it is being judged on faults alone.
	Targeted bool
}

// CheckResult is the judge's answer for one check, with code's verification.
type CheckResult struct {
	ID      string `json:"id"`
	Present bool   `json:"present"`
	// Quote is the sentence from the answer that shows the check. Code verifies it
	// with reading.QuoteAppears; an unverifiable quote is treated as no evidence.
	Quote string `json:"quote,omitempty"`
	Note  string `json:"note,omitempty"`
	// Verified is set by code, never by the judge.
	Verified bool `json:"verified,omitempty"`
}

// readingCatalogue is every check the three dimensions can ask, in catalogue order.
//
// The wording is the failure mode, not the virtue: "the body is a sequence of
// summaries and no sentence relates one claim to another" is something a reader can
// look for, while "builds relations" is something a fluent report can always claim.
var readingCatalogue = []ReadingCheck{
	{
		ID: "DS-F1", Dimension: DimDialecticalStructure, Kind: CheckHardFault,
		Text: "Stacking: the body is a sequence of summaries, one source or passage at a time, " +
			"and no sentence anywhere relates one claim to another.",
	},
	{
		ID: "DS-F2", Dimension: DimDialecticalStructure, Kind: CheckHardFault,
		Text: "Deciding: the report settles a disagreement its cited sources leave open. " +
			"It declares one side right, or merges both into a position neither source states.",
	},
	{
		ID: "DS-F3", Dimension: DimDialecticalStructure, Kind: CheckSoftFault,
		Text: "Asserted relation: the report names a relation between two claims (contradicts, " +
			"grounds, is the form of, is the surface of) that no cited passage shows.",
	},
	{
		ID: "DS-R2", Dimension: DimDialecticalStructure, Kind: CheckRequirement,
		Text: "At least one sentence relates two claims, from different works or from different " +
			"parts of one work, with a citation on each side, and says how one bears on the other.",
	},
	{
		ID: "AD-F1", Dimension: DimAnalyticDepth, Kind: CheckHardFault,
		Text: "Label without chain: the report names a concept, mechanism or relation and moves " +
			"on, where its cited passages give the reasoning behind it.",
	},
	{
		ID: "AD-F2", Dimension: DimAnalyticDepth, Kind: CheckSoftFault,
		Text: "Restatement: a paragraph restates a passage without saying how it bears on the question.",
	},
	{
		ID: "AD-F3", Dimension: DimAnalyticDepth, Kind: CheckSoftFault,
		Text: "Unmarked own step: the report adds a step of reasoning that no cited passage gives, " +
			"and does not mark it as its own inference.",
	},
	{
		ID: "AD-R2", Dimension: DimAnalyticDepth, Kind: CheckRequirement,
		Text: "At least one paragraph explains how or why a cited claim holds by linking two or " +
			"more cited steps.",
	},
	{
		ID: "SA-F1", Dimension: DimSenseAccuracy, Kind: CheckHardFault,
		Text: "Everyday sense: a technical term is used in its everyday meaning where the cited " +
			"work uses it in a specialised sense.",
	},
	{
		ID: "SA-F2", Dimension: DimSenseAccuracy, Kind: CheckHardFault,
		Text: "Silent merge: one term carries two senses from different works within one argument, " +
			"and the report does not say so.",
	},
	{
		ID: "SA-F3", Dimension: DimSenseAccuracy, Kind: CheckSoftFault,
		Text: "Displaced formulation: a formulation from one work or period is credited to another " +
			"work or period.",
	},
}

// readingDimensions are the dimensions scored from checks rather than as one
// holistic verdict.
var readingDimensions = []Dimension{
	DimSenseAccuracy, DimDialecticalStructure, DimAnalyticDepth,
}

// IsReadingDimension reports whether a dimension is scored from quoted checks.
func IsReadingDimension(d Dimension) bool {
	for _, known := range readingDimensions {
		if known == d {
			return true
		}
	}
	return false
}

// ReadingChecksFor returns the checks one dimension asks of one question, in
// catalogue order with the targeted requirements numbered.
//
// Applicability depends only on the question, never on the answer or the passages,
// so ParseJudgementFor can validate a judge reply without having either.
func ReadingChecksFor(q Question, d Dimension) []ReadingCheck {
	out := make([]ReadingCheck, 0, 8)
	for _, c := range readingCatalogue {
		if c.Dimension == d {
			out = append(out, c)
		}
	}
	if q.Targets == nil {
		return out
	}
	switch d {
	case DimDialecticalStructure:
		for i, tension := range q.Targets.Tensions {
			out = append(out, ReadingCheck{
				ID:        fmt.Sprintf("DS-R1-%d", i+1),
				Dimension: d, Kind: CheckRequirement, Targeted: true,
				Text: "Tension " + fmt.Sprint(i+1) + " is surfaced: both sides are stated, each with " +
					"a citation, and the report leaves the disagreement for the reader. " + tension,
			})
		}
	case DimAnalyticDepth:
		for i, mechanism := range q.Targets.Mechanisms {
			out = append(out, ReadingCheck{
				ID:        fmt.Sprintf("AD-R1-%d", i+1),
				Dimension: d, Kind: CheckRequirement, Targeted: true,
				Text: "Mechanism " + fmt.Sprint(i+1) + " is traced through at least two linked steps, " +
					"each with a citation, in the order the source gives them. " + mechanism,
			})
		}
	case DimSenseAccuracy:
		for i, sense := range q.Targets.Senses {
			out = append(out, ReadingCheck{
				ID:        fmt.Sprintf("SA-R1-%d", i+1),
				Dimension: d, Kind: CheckRequirement, Targeted: true,
				Text: "Each listed sense of " + sense.Term + " is named, attached to the work that " +
					"uses it, and kept apart from the others: " + strings.Join(sense.Senses, "; "),
			})
		}
	}
	return out
}

// TargetsBlock renders the question's targets for the judge prompt.
//
// With no targets it says so plainly rather than leaving a blank: a judge given an
// empty section would infer targets from the question, which is the anchoring the
// per-question target exists to prevent.
func TargetsBlock(q Question) string {
	if q.Targets == nil {
		return "This question names no sense, tension or mechanism; score the faults and the " +
			"untargeted requirements only."
	}
	var b strings.Builder
	if len(q.Targets.Senses) > 0 {
		b.WriteString("### Senses that must stay apart\n\n")
		for _, s := range q.Targets.Senses {
			fmt.Fprintf(&b, "- %s: %s\n", s.Term, strings.Join(s.Senses, "; "))
		}
		b.WriteString("\n")
	}
	if len(q.Targets.Tensions) > 0 {
		b.WriteString("### Tensions the sources leave open (surface them, cite both sides, do not settle them)\n\n")
		for _, t := range q.Targets.Tensions {
			fmt.Fprintf(&b, "- %s\n", t)
		}
		b.WriteString("\n")
	}
	if len(q.Targets.Mechanisms) > 0 {
		b.WriteString("### Mechanisms the sources give (trace them, do not just name them)\n\n")
		for _, m := range q.Targets.Mechanisms {
			fmt.Fprintf(&b, "- %s\n", m)
		}
		b.WriteString("\n")
	}
	if b.Len() == 0 {
		return "This question names no sense, tension or mechanism; score the faults and the " +
			"untargeted requirements only."
	}
	return b.String()
}

// ScoreReading applies the level rule to one dimension's checks.
//
// The verification step is what makes the verdict checkable: a quote that is not in
// the answer is not evidence, so a present fault with an invented quote counts as
// absent and a present requirement with one counts as unmet. Both are counted in
// unverified, so a judge that keeps fabricating quotes is visible rather than
// silently scored as lenient.
func ScoreReading(checks []ReadingCheck, results []CheckResult, answerText string) (level int, verified []CheckResult, unverified int, untargeted bool) {
	byID := make(map[string]CheckResult, len(results))
	for _, r := range results {
		byID[r.ID] = r
	}
	hardPresent, softPresent := false, false
	requirementUnmet := false
	hasTargeted := false
	checked := make([]CheckResult, 0, len(checks))
	for _, check := range checks {
		result, ok := byID[check.ID]
		if !ok {
			// A missing check is a parse error, not a silent pass; this is reached only
			// for a caller that skipped parsing.
			continue
		}
		if check.Targeted {
			hasTargeted = true
		}
		quote := strings.TrimSpace(result.Quote)
		// A check the judge said is not there needs no evidence; only a present check
		// does. Counting absence as an unverified quote tripled the figure on a clean
		// answer and made a judge's fabrication rate unreadable.
		if result.Present {
			result.Verified = quote != "" && reading.QuoteAppears(quote, answerText)
			if !result.Verified {
				unverified++
			}
		}
		// The verdict is what code decided, not what the judge claimed it verified.
		switch check.Kind {
		case CheckHardFault:
			if result.Present && result.Verified {
				hardPresent = true
			}
		case CheckSoftFault:
			if result.Present && result.Verified {
				softPresent = true
			}
		case CheckRequirement:
			if !result.Present || !result.Verified {
				requirementUnmet = true
			}
		}
		checked = append(checked, result)
	}
	switch {
	case hardPresent:
		return 1, checked, unverified, !hasTargeted
	case softPresent || requirementUnmet:
		return 2, checked, unverified, !hasTargeted
	default:
		return 3, checked, unverified, !hasTargeted
	}
}

// ReadingCheckBlock renders a dimension's checks for the judge prompt.
func ReadingCheckBlock(checks []ReadingCheck) string {
	if len(checks) == 0 {
		return ""
	}
	var b strings.Builder
	for _, c := range checks {
		kind := "fault"
		switch c.Kind {
		case CheckHardFault:
			kind = "hard fault"
		case CheckRequirement:
			kind = "requirement"
		}
		fmt.Fprintf(&b, "- %s (%s): %s\n", c.ID, kind, c.Text)
	}
	return b.String()
}

// ReadingChecksPrompt renders every reading dimension's checks for one question.
//
// Only the dimensions the question is scored on appear, in AllDimensions order, so
// the judge is never told about a check it must not answer.
func ReadingChecksPrompt(q Question) string {
	applicable := make(map[Dimension]bool, len(readingDimensions))
	for _, d := range ApplicableDimensions(q) {
		applicable[d] = true
	}
	var b strings.Builder
	for _, d := range AllDimensions {
		if !IsReadingDimension(d) || !applicable[d] {
			continue
		}
		checks := ReadingChecksFor(q, d)
		if len(checks) == 0 {
			continue
		}
		fmt.Fprintf(&b, "### `%s`\n\n", d)
		b.WriteString(ReadingCheckBlock(checks))
		b.WriteString("\n")
	}
	return b.String()
}
