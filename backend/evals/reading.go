// Reading checks: the fault-finding half of the rubric.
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
var readingCatalogue = []ReadingCheck{
	{
		ID: "DS-F1", Dimension: DimDialecticalStructure, Kind: CheckHardFault,
		Text: "Stacking: the body is organised source by source (or passage by passage), " +
			"each section summarising one work, and no sentence relates two claims from different works. " +
			"Fault this when there is no cross-work relation anywhere, even if sentences within a section " +
			"connect claims from different parts of that one work.",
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
			"parts of one work, cites both sides in that sentence, and says how one bears on the other.",
	},
	{
		ID: "AD-F1", Dimension: DimAnalyticDepth, Kind: CheckHardFault,
		Text: "No chain anywhere: no paragraph in the report traces the reasoning a cited passage " +
			"gives, so concepts, mechanisms and relations are named and dropped. This is a property " +
			"of the whole report: one sentence that states what a cited passage says, and cites it, " +
			"is not this fault even when it does not re-narrate the passage's reasoning.",
	},
	{
		ID: "AD-F2", Dimension: DimAnalyticDepth, Kind: CheckSoftFault,
		Text: "Restatement: a paragraph restates a passage without saying how it bears on the question.",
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
			"and the report does not say so. This fault is about the term's senses only; it does " +
			"not fire when a report breaks its argument or omits a relation between claims, which " +
			"belongs to another dimension.",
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

// SenseTargetsBlock renders only the sense targets for the sense-accuracy reading
// call. Tensions and mechanisms belong to other dimensions, so leaving them in
// makes a missing relation read as a sense failure.
func SenseTargetsBlock(q Question) string {
	if q.Targets == nil || len(q.Targets.Senses) == 0 {
		return "This question names no sense distinction; score the sense faults only."
	}
	var b strings.Builder
	b.WriteString("### Senses that must stay apart\n\n")
	for _, s := range q.Targets.Senses {
		fmt.Fprintf(&b, "- %s: %s\n", s.Term, strings.Join(s.Senses, "; "))
	}
	return b.String()
}

// ScoreReading applies the level rule to one dimension's checks.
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
			continue
		}
		if check.Targeted {
			hasTargeted = true
		}
		quote := strings.TrimSpace(result.Quote)
		if result.Present {
			result.Verified = quote != "" && reading.QuoteAppears(quote, answerText)
			if !result.Verified {
				unverified++
			}
		}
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
