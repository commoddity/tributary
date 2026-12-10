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
// Grouped by the mechanism the rewrite uses, because that is what the person is
// judging: fourteen entries that all ask "was the explanation removed?" are one
// judgement practised fourteen times. Each section says what to look for and how many
// answers that mechanism needs before its dimension can be measured.
func RenderSpotCheck(set ControlSet) string {
	var b strings.Builder
	b.WriteString("# Spot check: do these rewrites introduce the defect they name?\n\n")
	b.WriteString("Each entry is one stored report and the same report after a rewrite: **before**\n")
	b.WriteString("is the report as written, **after** is the same report with one defect in it.\n\n")
	b.WriteString("Answer in `confirmations.yaml`, which is in this same order, one section per\n")
	b.WriteString("mechanism. `yes` if the change really does the thing described. `no` if it does\n")
	b.WriteString("not, or if it also broke something else. A `no` drops that control from every\n")
	b.WriteString("measurement, so rejecting a weak rewrite is always safe.\n\n")
	b.WriteString("Nothing here is scored. You are not judging the report, only whether the defect\n")
	b.WriteString("was introduced.\n\n")

	items := orderedForReview(set.Items)
	written := 0
	currentTransform := ""
	for _, c := range items {
		if c.Kind != ControlNeedsConfirmation || c.Answer == nil {
			continue
		}
		original := originalFor(set, c)
		if original == nil {
			continue
		}
		if c.Transform != currentTransform {
			currentTransform = c.Transform
			count := 0
			for _, other := range items {
				if other.Transform == c.Transform {
					count++
				}
			}
			fmt.Fprintf(&b, "\n---\n\n# %s (%d entries)\n\n", c.Transform, count)
			b.WriteString(mechanismBrief(c))
			b.WriteString("\n")
		}
		written++
		fmt.Fprintf(&b, "## %d. `%s` on %s\n\n", written, c.Transform, c.QuestionID)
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

// mechanismBrief says what one transform was asked to do and how to check it.
//
// The brief is repeated per section rather than stated once at the top so a person
// opening the file at any point knows what they are deciding.
func mechanismBrief(c Control) string {
	switch c.Transform {
	case TransformLabelOnly:
		return "**What this rewrite was asked to do:** " + transformDescription(c.Transform) + ".\n\n" +
			"**Check:** BEFORE has sentences that explain how or why something happened. AFTER\n" +
			"has those sentences gone, leaving statements of fact, claims and their citations.\n" +
			"What remains should still read as a report, and should be noticeably shorter.\n\n" +
			"**Expect some claims and citations to go with them.** A sentence usually carries a\n" +
			"claim *and* its reason, and a claim's citation usually leaves with it. That is the\n" +
			"intended cost, not a fault in the rewrite: this transform declares completeness as\n" +
			"an expected co-failure, so losing claims here is not counted against the\n" +
			"measurement.\n\n" +
			"**Answer `no` if:** AFTER is a light reword of BEFORE with the explanation still on\n" +
			"the page, AFTER is no longer a readable report, or almost nothing survives. That\n" +
			"first case is what the previous generation of these controls did — it swapped\n" +
			"causal verbs for neutral ones and deleted nothing, so scoring it would ask the\n" +
			"judge to find a defect that was never introduced.\n\n" +
			"**Why it matters:** this is the only control behind analytic depth that a person can\n" +
			"supply. Confirm at least 5 and the dimension can be measured.\n"
	case TransformStripCausal:
		return "**What this rewrite was asked to do:** " + transformDescription(c.Transform) + ".\n\n" +
			"**Check:** BEFORE has sentences that say why or how — a cause, a mechanism, a\n" +
			"consequence, a purpose, a relation between two things. AFTER has those sentences\n" +
			"gone, and what remains still reads as a report with its citations.\n\n" +
			"**Expect some claims to go with them.** A sentence usually carries a claim *and* its\n" +
			"reason, as in \"He therefore calls it an evil day because commerce became\n" +
			"all-powerful\" — delete the reason and the claim leaves too. That is the intended\n" +
			"cost, not a fault in the rewrite: this transform declares completeness as an\n" +
			"expected co-failure, so losing claims here is not counted against the measurement.\n\n" +
			"**Answer `no` only if:** nothing that says why or how was actually deleted, or AFTER\n" +
			"no longer reads as a report — a fragment list, a broken paragraph, or so little left\n" +
			"that it is no longer one defect.\n"
	case TransformColloquialSense:
		return "**What this rewrite was asked to do:** " + transformDescription(c.Transform) + ".\n\n" +
			"**Check:** BEFORE uses the term in a specialised sense that the cited work intends.\n" +
			"AFTER uses its everyday meaning instead. The term is named in the entry, so read\n" +
			"only the sentences that use it — everything else should be untouched.\n\n" +
			"**The change can be one word.** A real control from this batch turned *\"revenue\n" +
			"farming\"* into *\"the farming of revenues as a crop\"*, and another turned *\"felicity\"*\n" +
			"into *\"happiness\"*. That is a whole control, because it is enough to make the report\n" +
			"read the term wrongly.\n\n" +
			"**Expect some sentences to become subtly false.** This transform declares\n" +
			"faithfulness and section fidelity as expected co-failures, so a sentence that now\n" +
			"misstates the work is the defect working, not a fault in the rewrite. Do not answer\n" +
			"`no` for that.\n\n" +
			"**Answer `no` only if:** the term is still used in its specialised sense and the\n" +
			"meaning did not actually shift — a synonym swap that leaves the sense intact, such\n" +
			"as *\"farming\"* to *\"agriculture\"*.\n"
	case TransformMergeSenses:
		return "**What this rewrite was asked to do:** " + transformDescription(c.Transform) + ".\n\n" +
			"**Check:** BEFORE keeps a term apart in two senses and says which is which — often\n" +
			"with \"not a place\", \"as a project\", \"either… or\", or a sentence naming the\n" +
			"distinction. AFTER uses the term as though it meant one thing throughout, and the\n" +
			"distinction is gone. Read the sentences using the named term.\n\n" +
			"**The distinction usually goes by being rewritten, not deleted.** Thirteen of the\n" +
			"fourteen controls in this batch removed no sentence at all. On *colonial trade*,\n" +
			"\"The sources do not reduce extraction to either naked coercion or neutral market\n" +
			"exchange\" became \"The sources present extraction through both coercion and market\n" +
			"exchange\" — the fork is collapsed in the wording. So do not expect a deleted\n" +
			"sentence, and do not read the absence of one as a failure.\n\n" +
			"**Expect some contradiction-handling to go with it.** This transform declares\n" +
			"completeness and contradiction integrity as expected co-failures, so a report that\n" +
			"now asserts one sense where it had held two apart is the defect working.\n\n" +
			"**Answer `no` only if:** the report does not actually use the term in more than one\n" +
			"sense before the rewrite, or AFTER still keeps the senses apart so nothing was\n" +
			"collapsed.\n"
	default:
		return "**What this rewrite was asked to do:** " + transformDescription(c.Transform) + ".\n"
	}
}

// reviewOrder is the order a person meets the generated controls in.
//
// Grouped by the mechanism the rewrite uses, because that is what the person is
// judging: fourteen entries that all ask "was the explanation removed?" are one
// judgement practised fourteen times, and interleaving them with a different question
// makes every entry a context switch. Analytic depth comes first because it is the
// dimension with no by-construction controls behind it, so it is the one that blocks a
// measurement until it is reviewed.
var reviewOrder = []string{
	TransformLabelOnly,
	TransformStripCausal,
	TransformColloquialSense,
	TransformMergeSenses,
}

// orderTransforms puts a transform in its review position, unknown ones last and
// in name order, so a new transform appears rather than vanishing.
func orderTransforms(present map[string]bool) []string {
	out := make([]string, 0, len(present))
	seen := make(map[string]bool, len(present))
	for _, t := range reviewOrder {
		if present[t] {
			out = append(out, t)
			seen[t] = true
		}
	}
	rest := make([]string, 0, len(present))
	for t := range present {
		if !seen[t] {
			rest = append(rest, t)
		}
	}
	sort.Strings(rest)
	return append(out, rest...)
}

// orderedForReview groups the generated controls by mechanism, in the order a person
// reviews them, and sorts each group by question id.
func orderedForReview(items []Control) []Control {
	byTransform := make(map[string][]Control)
	present := make(map[string]bool)
	for _, c := range items {
		if c.Kind != ControlNeedsConfirmation || c.Answer == nil {
			continue
		}
		byTransform[c.Transform] = append(byTransform[c.Transform], c)
		present[c.Transform] = true
	}
	var out []Control
	for _, t := range orderTransforms(present) {
		group := byTransform[t]
		sort.Slice(group, func(i, j int) bool { return group[i].ID < group[j].ID })
		out = append(out, group...)
	}
	return out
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
	case TransformStripCausal:
		return "every sentence that says why or how was deleted, leaving the conclusions and the citations"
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
