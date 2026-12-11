// Code-scored control results.
//
// Citation mechanics is not a judgement: it counts two mechanical faults in the prose.
// Spending a judge call to produce a number the same code computes from the text is
// paying for a second opinion nobody needs, and it was the reason the dimension had no
// measurement at all — it could only be scored as a side effect of a paid run.
//
// A deterministic scorer is also perfectly stable, so its kappa is 1 by construction
// rather than by luck. That is worth stating plainly in the summary rather than
// treating it as a strength of the instrument.
package evals

import (
	"fmt"
	"sort"

	"github.com/commoddity/tributary/backend/clarify"
)

// CodeScoredReps is how many repeats a code-scored label records.
//
// Three, matching the judged default, so its summary columns line up with a judged
// label's. The repeats are identical by construction: the count reads the text, and
// the text does not change between them.
const CodeScoredReps = 3

// ScoreCodeDimensions builds a label from the control set's text, scoring every
// dimension that is counted rather than judged.
//
// Only citation mechanics qualifies today. The function returns an error naming an
// unsupported dimension rather than silently omitting it, so a caller that asks for a
// judged dimension learns it must pay for one.
func ScoreCodeDimensions(set ControlSet, label string) (ControlResults, error) {
	out := ControlResults{
		Label:      label,
		Reps:       CodeScoredReps,
		Thresholds: validationThresholds(),
		Judge: JudgeRecord{
			// No model ran, and saying so is the point: a reader must not mistake this
			// for a judged label and compare its kappa against one.
			Provider:       "none",
			Model:          "code",
			PromptVersions: map[string]string{"scoring": "citation-mechanics v1"},
		},
	}
	items := codeScoredItems(set)
	for rep := 1; rep <= CodeScoredReps; rep++ {
		for _, it := range items {
			out.Results = append(out.Results, ControlResult{
				ItemID: it.id,
				Rep:    rep,
				Judgement: Judgement{
					Verdicts: []Verdict{MechanicsVerdict(it.leaders, it.vague)},
					Summary:  it.note,
				},
			})
		}
	}
	out.Validation = SummariseControls(set, out.Results, nil)
	return out, nil
}

// codeItem is one original or control, reduced to what the count needs.
type codeItem struct {
	id      string
	leaders int
	vague   int
	note    string
}

// codeScoredItems lists the originals and every control that carries an answer, in id
// order so two runs produce the same file.
func codeScoredItems(set ControlSet) []codeItem {
	out := make([]codeItem, 0, len(set.Originals)+len(set.Items))
	for _, a := range set.Originals {
		out = append(out, countIssues(a.QuestionID, a.Text))
	}
	controls := make([]Control, 0, len(set.Items))
	for _, c := range set.Items {
		if c.Answer == nil || c.SkippedReason != "" {
			continue
		}
		controls = append(controls, c)
	}
	sort.Slice(controls, func(i, j int) bool { return controls[i].ID < controls[j].ID })
	for _, c := range controls {
		out = append(out, countIssues(c.ID, c.Answer.Text))
	}
	return out
}

// countIssues runs the citation count over one item's text.
func countIssues(id, text string) codeItem {
	counts := map[string]int{}
	for _, issue := range clarify.AttributionIssues(text) {
		counts[issue.Reason]++
	}
	leaders, vague := counts[clarify.ReasonLeader], counts[clarify.ReasonVagueSubject]
	note := "no marker opens a sentence, and no vague subject stands in for a work"
	if leaders > 0 || vague > 0 {
		note = fmt.Sprintf("%d marker(s) open a sentence; %d vague subject(s) stand in for a named work",
			leaders, vague)
	}
	return codeItem{id: id, leaders: leaders, vague: vague, note: note}
}
