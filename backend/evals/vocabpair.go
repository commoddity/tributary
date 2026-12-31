package evals

import (
	"fmt"
	"sort"
	"strings"
)

// PlanConcept is one concept a question's plan contained.
type PlanConcept struct {
	Term  string `json:"term"`
	Sense string `json:"sense,omitempty"`
}

// VocabAnswer is one judged answer plus the plan concepts its run produced.
type VocabAnswer struct {
	Answer
	Plan []PlanConcept `json:"plan_concepts,omitempty"`
}

// VocabRun is one arm of a paired vocabulary comparison.
type VocabRun struct {
	Label   string
	Answers []VocabAnswer
	CostUSD float64
}

// VocabQuestionDelta is one question's paired figures.
type VocabQuestionDelta struct {
	QuestionID    string
	BaselinePass  int
	SeededPass    int
	BaselineTotal int
	SeededTotal   int
	PlanChanged   bool
}

// VocabComparison is the paired result of an empty-vocabulary arm against a
// seeded one.
type VocabComparison struct {
	Baseline      VocabRun
	Seeded        VocabRun
	Common        []VocabQuestionDelta
	PairedCount   int
	BaselinePass  int
	SeededPass    int
	TotalVerdicts int
	PlanChanges   int
	MinPaired     int
	Verdict       string
}

// DefaultMinPaired is the paired sample size below which a report is
// inconclusive.
const DefaultMinPaired = 5

// CompareVocabulary pairs two arms by question id and decides whether the
// measured difference can be called an effect.
func CompareVocabulary(baseline, seeded VocabRun, minPaired int) VocabComparison {
	if minPaired <= 0 {
		minPaired = DefaultMinPaired
	}
	c := VocabComparison{Baseline: baseline, Seeded: seeded, MinPaired: minPaired}
	baseByID := make(map[string]VocabAnswer, len(baseline.Answers))
	for _, a := range baseline.Answers {
		if a.Err != "" {
			continue
		}
		baseByID[a.QuestionID] = a
	}
	seededByID := make(map[string]VocabAnswer, len(seeded.Answers))
	for _, a := range seeded.Answers {
		if a.Err != "" {
			continue
		}
		seededByID[a.QuestionID] = a
	}
	ids := make([]string, 0, len(baseByID))
	for id := range baseByID {
		if _, ok := seededByID[id]; ok {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		b := baseByID[id]
		s := seededByID[id]
		d := VocabQuestionDelta{
			QuestionID:    id,
			BaselinePass:  b.Judgement.PassCount(),
			BaselineTotal: len(b.Judgement.Verdicts),
			SeededPass:    s.Judgement.PassCount(),
			SeededTotal:   len(s.Judgement.Verdicts),
			PlanChanged:   planChanged(b.Plan, s.Plan),
		}
		if d.PlanChanged {
			c.PlanChanges++
		}
		c.Common = append(c.Common, d)
		c.PairedCount++
		c.BaselinePass += d.BaselinePass
		c.SeededPass += d.SeededPass
		c.TotalVerdicts += d.BaselineTotal
	}
	c.Verdict = vocabVerdict(c)
	return c
}

func planChanged(baseline, seeded []PlanConcept) bool {
	if len(baseline) == 0 && len(seeded) == 0 {
		return false
	}
	if len(baseline) != len(seeded) {
		return true
	}
	a := sortedConceptKeys(baseline)
	b := sortedConceptKeys(seeded)
	for i := range a {
		if a[i] != b[i] {
			return true
		}
	}
	return false
}

func sortedConceptKeys(concepts []PlanConcept) []string {
	out := make([]string, 0, len(concepts))
	for _, c := range concepts {
		out = append(out, strings.ToLower(strings.TrimSpace(c.Term))+"\x00"+strings.ToLower(strings.TrimSpace(c.Sense)))
	}
	sort.Strings(out)
	return out
}

func vocabVerdict(c VocabComparison) string {
	if c.PairedCount < c.MinPaired {
		return fmt.Sprintf("inconclusive: %d paired questions is below the minimum of %d", c.PairedCount, c.MinPaired)
	}
	delta := c.SeededPass - c.BaselinePass
	if delta == 0 {
		return "inconclusive: the seeded arm passed the same number of verdicts as the baseline"
	}
	if delta < 0 {
		return fmt.Sprintf("worse: seeded passed %d fewer verdicts of %d", -delta, c.TotalVerdicts)
	}
	return fmt.Sprintf("better: seeded passed %d more verdicts of %d", delta, c.TotalVerdicts)
}

// RenderVocabComparison prints the paired table, per-question plan changes,
// costs and the verdict.
func RenderVocabComparison(c VocabComparison) string {
	var b strings.Builder
	b.WriteString("# Paired vocabulary comparison\n\n")
	fmt.Fprintf(&b, "- Baseline: %s ($%.4f)\n", c.Baseline.Label, c.Baseline.CostUSD)
	fmt.Fprintf(&b, "- Seeded: %s ($%.4f)\n", c.Seeded.Label, c.Seeded.CostUSD)
	fmt.Fprintf(&b, "- Paired questions: %d (minimum %d)\n", c.PairedCount, c.MinPaired)
	fmt.Fprintf(&b, "- Passed verdicts: baseline %d, seeded %d, of %d\n", c.BaselinePass, c.SeededPass, c.TotalVerdicts)
	fmt.Fprintf(&b, "- Questions whose plan concepts changed: %d\n\n", c.PlanChanges)
	b.WriteString("## Verdict\n\n")
	b.WriteString(c.Verdict)
	b.WriteString("\n\n")
	if len(c.Common) == 0 {
		b.WriteString("No question appeared in both arms, so no comparison was made.\n")
		return b.String()
	}
	b.WriteString("## Per question\n\n")
	b.WriteString("| Question | Baseline passed | Seeded passed | Plan changed |\n")
	b.WriteString("| --- | --- | --- | --- |\n")
	for _, q := range c.Common {
		fmt.Fprintf(&b, "| %s | %d/%d | %d/%d | %t |\n",
			q.QuestionID, q.BaselinePass, q.BaselineTotal, q.SeededPass, q.SeededTotal, q.PlanChanged)
	}
	return b.String()
}
