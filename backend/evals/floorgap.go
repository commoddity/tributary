// The gap between a dimension's number and its target.
//
// A floor says whether you slipped. It does not say what to do about it. This file
// answers the second question from stored evidence: which controls the judge passed
// that it should have failed, and which named check it answered "absent" on each.
//
// That is the difference between "improve dialectics" and "DS-F2 came back absent on
// a report that settles a disagreement", and only the second is actionable.
package evals

import (
	"fmt"
	"sort"
	"strings"
)

// GapItem is one control the judge did not catch.
type GapItem struct {
	// Transform is the defect that was introduced. It names the transformation rather
	// than the question, because a private question id must not appear in a report.
	Transform string
	// Kind is whether code introduced the defect or a person confirmed a rewrite.
	Kind ValidationKind
	// Verdicts is the judge's verdict per repeat on the targeted dimension.
	Verdicts []bool
	// MissedChecks are the check ids the judge answered "absent", which the defect was
	// expected to trigger. These are the lines to edit.
	MissedChecks []string
	// ExpectedCheck is the single check the transformation was built to trigger. It is
	// the specific line to tighten: a report can honestly clear DS-F1 while failing to
	// settle nothing, and only DS-F2 is the miss.
	ExpectedCheck string
}

// Caught reports whether the modal verdict failed the dimension.
func (g GapItem) Caught() bool {
	passes := 0
	for _, p := range g.Verdicts {
		if p {
			passes++
		}
	}
	// A tie counts as missed, matching SummariseControls: an instrument that splits
	// evenly has not detected the defect.
	return passes*2 < len(g.Verdicts)
}

// expectedCheckFor names the check a transformation exists to trigger.
//
// This is the mapping that turns a miss into an instruction. Without it the gap lists
// every check the judge answered absent, and a report that is honestly not stacked
// contributes DS-F1 to the list even though nothing was missed there.
func expectedCheckFor(transform string) string {
	switch transform {
	case TransformStackBySource:
		return "DS-F1"
	case TransformDecideContradiction:
		return "DS-F2"
	case TransformLabelOnly, TransformStripCausal:
		return "AD-F1"
	case TransformColloquialSense:
		return "SA-F1"
	case TransformMergeSenses:
		return "SA-F2"
	default:
		// misattribute_citation and the future citation controls target a dimension
		// scored without checks, so there is no check id to name.
		return ""
	}
}

// GapReport is one dimension's distance from its target.
type GapReport struct {
	Dimension Dimension
	// Measured is the sensitivity this label produced for the dimension.
	Measured float64
	Floor    *float64
	Target   *float64
	Controls int
	Detected int
	Items    []GapItem
	// Blocked is set when the dimension is unvalidated, so no target is meaningful
	// and the listed items are diagnostic rather than a to-do list.
	Blocked bool
	Reason  string
	// HasCheckEvidence says whether the label recorded per-check verdicts at all. A
	// label judged before the reading checks existed (eval_judge v7) carries only a
	// pass or fail, so no check id can be named and the render must not imply one.
	HasCheckEvidence bool
}

// Gap lists the controls one dimension passed that it should have failed.
//
// The controls are the ones aimed at the dimension, from the classes that carry
// evidence: by-construction always, and person-confirmed rewrites. An unreviewed
// rewrite is excluded because nobody has said it is worse, so counting it as a miss
// would ask the judge to detect a defect that may not exist. confirmations is the
// person's yes/no file, which is what makes a generated control evidence.
func (f Floor) Gap(set ControlSet, results ControlResults, confirmations map[string]string, d Dimension) GapReport {
	out := GapReport{Dimension: d}
	record, ok := f.Dimension(d)
	if !ok {
		out.Reason = "the floor does not record this dimension"
		return out
	}
	out.Floor = record.Instrument.MinSensitivity
	if record.Target != nil {
		target := record.Target.Sensitivity
		out.Target = &target
	}
	if !record.Instrument.Validated() {
		out.Blocked = true
		out.Reason = record.Instrument.Status
	}

	validation := validationFor(results, d)
	if validation == nil {
		out.Reason = "the label recorded no figure for this dimension"
		return out
	}
	out.Measured = bestSensitivity(*validation)

	byID := make(map[string]Control, len(set.Items))
	for _, c := range set.Items {
		byID[c.ID] = c
	}
	verdicts := modalVerdicts(results.Results)
	absent := absentChecksByItem(results.Results, d)
	out.HasCheckEvidence = hasCheckEvidence(results.Results, d)

	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		c := byID[id]
		if !targetsDimension(c, d) {
			continue
		}
		// Only by-construction controls and confirmed rewrites count, matching what
		// the validation figure was computed from.
		kind := confirmKind(c, confirmations)
		if kind == ValidationUnreviewed {
			continue
		}
		reps, ok := verdicts[id]
		if !ok {
			continue
		}
		fv, ok := reps[d]
		if !ok {
			continue
		}
		out.Controls++
		item := GapItem{
			Transform:     c.Transform,
			Kind:          kind,
			Verdicts:      fv.sequence,
			MissedChecks:  absent[id],
			ExpectedCheck: expectedCheckFor(c.Transform),
		}
		if item.Caught() {
			out.Detected++
			continue
		}
		out.Items = append(out.Items, item)
	}
	return out
}

// absentChecksByItem maps an item id to the check ids the judge answered "absent"
// for one dimension, across its repeats.
//
// The checks live inside each verdict, so they are read from the raw results rather
// than from the reduced pass/fail the modal verdict keeps. Scoped to one dimension:
// a dialectical control says nothing about the sense-accuracy checks on the same
// report, and reporting them together would point an editor at the wrong file.
func absentChecksByItem(results []ControlResult, d Dimension) map[string][]string {
	sets := make(map[string]map[string]bool)
	for _, r := range results {
		if r.Err != "" {
			continue
		}
		for _, v := range r.Judgement.Verdicts {
			if v.Dimension != d {
				continue
			}
			for _, c := range v.Checks {
				if c.Present {
					continue
				}
				if sets[r.ItemID] == nil {
					sets[r.ItemID] = make(map[string]bool)
				}
				sets[r.ItemID][c.ID] = true
			}
		}
	}
	out := make(map[string][]string, len(sets))
	for id, ids := range sets {
		list := make([]string, 0, len(ids))
		for check := range ids {
			list = append(list, check)
		}
		sort.Strings(list)
		out[id] = list
	}
	return out
}

// hasCheckEvidence reports whether any verdict for a dimension carried checks.
//
// A v7 label answered a reading dimension with one pass and no checks, so a gap built
// from it can name the transformation that slipped but not the check that missed it.
func hasCheckEvidence(results []ControlResult, d Dimension) bool {
	for _, r := range results {
		if r.Err != "" {
			continue
		}
		for _, v := range r.Judgement.Verdicts {
			if v.Dimension == d && len(v.Checks) > 0 {
				return true
			}
		}
	}
	return false
}

// validationFor returns one dimension's validation from a label.
func validationFor(results ControlResults, d Dimension) *DimensionValidation {
	for i := range results.Validation {
		if results.Validation[i].Dimension == d {
			return &results.Validation[i]
		}
	}
	return nil
}

// RenderGap writes one dimension's gap, naming the checks to edit.
func RenderGap(g GapReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s   %.2f measured", g.Dimension, g.Measured)
	if g.Target != nil {
		fmt.Fprintf(&b, "   %.2f target   gap %.2f", *g.Target, *g.Target-g.Measured)
	}
	if g.Floor != nil {
		fmt.Fprintf(&b, "   floor %.2f", *g.Floor)
	}
	b.WriteString("\n")
	fmt.Fprintf(&b, "  %d usable control(s), %d detected, %d missed\n", g.Controls, g.Detected, len(g.Items))
	if g.Blocked {
		fmt.Fprintf(&b, "\n  BLOCKED: %s\n  The misses below are diagnostic: they show what the check does not see,\n"+
			"  not a list of things to fix.\n", g.Reason)
	}
	if g.Reason != "" && !g.Blocked {
		fmt.Fprintf(&b, "  %s\n", g.Reason)
	}
	if len(g.Items) == 0 {
		b.WriteString("  nothing was missed at this label\n")
		return b.String()
	}
	b.WriteString("\n")
	counts := make(map[string]int, 4)
	var order []string
	for _, item := range g.Items {
		fmt.Fprintf(&b, "  missed  %-22s %s  reps: %s", item.Transform, item.Kind, verdictsText(item.Verdicts))
		switch {
		case !g.HasCheckEvidence:
			// The label predates the checks. Naming a check id here would claim the
			// judge recorded something it never did.
		case item.ExpectedCheck != "":
			fmt.Fprintf(&b, "   %s was not triggered", item.ExpectedCheck)
			if counts[item.ExpectedCheck] == 0 {
				order = append(order, item.ExpectedCheck)
			}
			counts[item.ExpectedCheck]++
		case len(item.MissedChecks) > 0:
			fmt.Fprintf(&b, "   %s answered absent", strings.Join(item.MissedChecks, ", "))
			for _, id := range item.MissedChecks {
				if counts[id] == 0 {
					order = append(order, id)
				}
				counts[id]++
			}
		}
		b.WriteString("\n")
	}
	if len(order) > 0 {
		sort.Slice(order, func(i, j int) bool {
			if counts[order[i]] != counts[order[j]] {
				return counts[order[i]] > counts[order[j]]
			}
			return order[i] < order[j]
		})
		parts := make([]string, 0, len(order))
		for _, id := range order {
			parts = append(parts, fmt.Sprintf("%s (%d)", id, counts[id]))
		}
		fmt.Fprintf(&b, "\n  => tightening %s is the shortest path to the target. The check asks for a\n"+
			"     sentence the report does not contain, so look at what it accepts as evidence.\n",
			strings.Join(parts, ", "))
		return b.String()
	}
	fmt.Fprintf(&b, "\n  => the judge passed these reports without recording which check it saw as absent.\n"+
		"     A label judged before the reading checks existed carries no per-check evidence.\n")
	return b.String()
}

// verdictsText renders one item's verdicts per repeat.
func verdictsText(vs []bool) string {
	parts := make([]string, 0, len(vs))
	for _, v := range vs {
		if v {
			parts = append(parts, "pass")
			continue
		}
		parts = append(parts, "fail")
	}
	return strings.Join(parts, ", ")
}
