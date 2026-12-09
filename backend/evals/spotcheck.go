// The spot-check sheet.
//
// A generated control is only evidence once somebody confirms the rewrite really
// introduced the defect it was asked for. The sheet shows each change as before and
// after, one control at a time, and asks a yes/no question. It never states a verdict
// or a score: a person who has seen the rubric's answer would confirm the rubric
// rather than read the text.
package evals

import (
	"fmt"
	"sort"
	"strings"
)

// RenderSpotCheck writes the review sheet for a control set.
//
// Entries are ordered so that reading from the top gives at least
// ValidationMinControls for each reading dimension before repeating one, because a
// reviewer who stops early should still have covered every dimension.
func RenderSpotCheck(set ControlSet) string {
	var b strings.Builder
	b.WriteString("# Spot check: do these rewrites introduce the defect they name?\n\n")
	b.WriteString("Each entry is one stored report and the same report after a rewrite. Read the\n")
	b.WriteString("question, then before and after. Answer the question at the end of the entry in\n")
	b.WriteString("`confirmations.yaml`: `yes` if the change really does the thing described, `no` if\n")
	b.WriteString("it does not, or if it also broke something else.\n\n")
	b.WriteString("Nothing here is scored. A rewrite a person rejects is dropped from the measurements.\n\n")

	items := orderedForReview(set.Items)
	written := 0
	for _, c := range items {
		if c.Kind != ControlNeedsConfirmation || c.Answer == nil {
			continue
		}
		original := originalFor(set, c)
		if original == nil {
			continue
		}
		written++
		fmt.Fprintf(&b, "## %d. `%s` on %s\n\n", written, c.Transform, c.QuestionID)
		fmt.Fprintf(&b, "- Transform: %s\n", transformDescription(c.Transform))
		fmt.Fprintf(&b, "- Dimension it is aimed at: %s\n", dimensionNames(c.Targets))
		if c.Term != "" {
			fmt.Fprintf(&b, "- Term the rewrite chose: %s\n", c.Term)
		}
		fmt.Fprintf(&b, "\n**Question.** %s\n\n", questionOf(set, c.QuestionID))
		b.WriteString(blockDiff(*original, *c.Answer))
		b.WriteString("\n**Does this change break ")
		b.WriteString(dimensionNames(c.Targets))
		b.WriteString(" as described? yes or no.**\n\n")
	}
	if written == 0 {
		b.WriteString("No generated control is awaiting review. Only the deterministic transforms\n")
		b.WriteString("were built, and those need no confirmation because code introduced the defect.\n")
	}
	return b.String()
}

// orderedForReview interleaves the generated controls by target dimension, so an
// early stop covers every dimension rather than the first one alphabetically.
func orderedForReview(items []Control) []Control {
	byDimension := make(map[Dimension][]Control)
	var order []Dimension
	for _, c := range items {
		if c.Kind != ControlNeedsConfirmation || c.Answer == nil || len(c.Targets) == 0 {
			continue
		}
		d := c.Targets[0]
		if _, ok := byDimension[d]; !ok {
			order = append(order, d)
		}
		byDimension[d] = append(byDimension[d], c)
	}
	for _, d := range order {
		sort.Slice(byDimension[d], func(i, j int) bool {
			return byDimension[d][i].ID < byDimension[d][j].ID
		})
	}
	var out []Control
	for round := 0; ; round++ {
		added := false
		for _, d := range order {
			if round < len(byDimension[d]) {
				out = append(out, byDimension[d][round])
				added = true
			}
		}
		if !added {
			return out
		}
	}
}

// originalFor finds the stored answer a control was built from, by question id.
func originalFor(set ControlSet, c Control) *Answer {
	for i := range set.Originals {
		if set.Originals[i].QuestionID == c.QuestionID {
			return &set.Originals[i]
		}
	}
	return nil
}

func questionOf(set ControlSet, id string) string {
	for _, q := range set.Questions {
		if q.ID == id {
			return strings.TrimSpace(q.Question)
		}
	}
	return id
}

func dimensionNames(dims []Dimension) string {
	out := make([]string, 0, len(dims))
	for _, d := range dims {
		out = append(out, DimensionLabel(d))
	}
	return strings.Join(out, ", ")
}

// transformDescription says in plain words what a rewrite was asked to do.
func transformDescription(transform string) string {
	switch transform {
	case TransformLabelOnly:
		return "every explanation of how or why was removed, leaving the conclusions and the citations"
	case TransformColloquialSense:
		return "one technical term was rewritten to carry its everyday meaning"
	case TransformMergeSenses:
		return "a term the report kept apart in two senses is used as if it meant one thing"
	default:
		return transform
	}
}

// blockDiff prints the blocks that changed, before and after, in reading order.
func blockDiff(before, after Answer) string {
	if before.Report == nil || after.Report == nil {
		return "_No report to compare._\n"
	}
	var b strings.Builder
	writeDiff := func(label, oldText, newText string) {
		if strings.TrimSpace(oldText) == strings.TrimSpace(newText) {
			return
		}
		fmt.Fprintf(&b, "**%s — before**\n\n> %s\n\n", label, oneLine(oldText))
		fmt.Fprintf(&b, "**%s — after**\n\n> %s\n\n", label, oneLine(newText))
	}
	writeDiff("Summary", before.Report.Summary, after.Report.Summary)
	for i := range before.Report.Sections {
		if i >= len(after.Report.Sections) {
			break
		}
		for j := range before.Report.Sections[i].Blocks {
			if j >= len(after.Report.Sections[i].Blocks) {
				break
			}
			writeDiff(before.Report.Sections[i].Title,
				before.Report.Sections[i].Blocks[j].Text,
				after.Report.Sections[i].Blocks[j].Text)
		}
	}
	for i := range before.Report.Synthesis {
		if i >= len(after.Report.Synthesis) {
			break
		}
		writeDiff("Synthesis", before.Report.Synthesis[i].Text, after.Report.Synthesis[i].Text)
	}
	if b.Len() == 0 {
		b.WriteString("_No block changed. Treat this control as rejected._\n\n")
	}
	return b.String()
}

// oneLine flattens a paragraph so a quoted diff stays inside one Markdown block.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
