package evals

import (
	"strings"
	"testing"
)

func fakeVocabAnswer(id string, pass int, total int, concepts ...PlanConcept) VocabAnswer {
	verdicts := make([]Verdict, 0, total)
	for i := 0; i < total; i++ {
		verdicts = append(verdicts, Verdict{Dimension: Dimension("d"), Pass: i < pass})
	}
	return VocabAnswer{
		Answer: Answer{QuestionID: id, Judgement: Judgement{Verdicts: verdicts}},
		Plan:   concepts,
	}
}

func TestCompareVocabularyPairsAndReportsInconclusiveOnSmallSample(t *testing.T) {
	base := VocabRun{Label: "empty", CostUSD: 0.10, Answers: []VocabAnswer{
		fakeVocabAnswer("q1", 2, 4, PlanConcept{Term: "Zephyr", Sense: "mild wind"}),
		fakeVocabAnswer("q2", 2, 4, PlanConcept{Term: "Zephyr", Sense: "mild wind"}),
	}}
	seeded := VocabRun{Label: "seeded", CostUSD: 0.12, Answers: []VocabAnswer{
		fakeVocabAnswer("q1", 4, 4, PlanConcept{Term: "Zephyr", Sense: "mild wind"}, PlanConcept{Term: "Zephyr", Sense: "strong wind"}),
		fakeVocabAnswer("q2", 2, 4, PlanConcept{Term: "Zephyr", Sense: "mild wind"}),
	}}
	c := CompareVocabulary(base, seeded, 5)
	if c.PairedCount != 2 {
		t.Fatalf("paired = %d, want 2", c.PairedCount)
	}
	if !strings.HasPrefix(c.Verdict, "inconclusive") {
		t.Fatalf("small sample verdict = %q, want inconclusive", c.Verdict)
	}
	if c.PlanChanges != 1 {
		t.Fatalf("plan changes = %d, want 1", c.PlanChanges)
	}
	if !c.Common[0].PlanChanged || c.Common[1].PlanChanged {
		t.Fatalf("plan change flags = %+v", c.Common)
	}
	if c.SeededPass-c.BaselinePass != 2 {
		t.Fatalf("delta = %d, want 2", c.SeededPass-c.BaselinePass)
	}
}

func TestCompareVocabularyReportsBetterOnSufficientNonOverlappingSample(t *testing.T) {
	answers := func(seeded bool) []VocabAnswer {
		out := make([]VocabAnswer, 0, 6)
		for i := 0; i < 6; i++ {
			pass := 2
			if seeded {
				pass = 3
			}
			out = append(out, fakeVocabAnswer("q"+string(rune('a'+i)), pass, 4, PlanConcept{Term: "Zephyr", Sense: "mild wind"}))
		}
		return out
	}
	c := CompareVocabulary(VocabRun{Label: "empty", Answers: answers(false)}, VocabRun{Label: "seeded", Answers: answers(true)}, 5)
	if !strings.HasPrefix(c.Verdict, "better") {
		t.Fatalf("verdict = %q, want better", c.Verdict)
	}
}

func TestCompareVocabularyReportsInconclusiveOnZeroDelta(t *testing.T) {
	answers := func() []VocabAnswer {
		out := make([]VocabAnswer, 0, 6)
		for i := 0; i < 6; i++ {
			out = append(out, fakeVocabAnswer("q"+string(rune('a'+i)), 2, 4))
		}
		return out
	}
	c := CompareVocabulary(VocabRun{Label: "empty", Answers: answers()}, VocabRun{Label: "seeded", Answers: answers()}, 5)
	if !strings.HasPrefix(c.Verdict, "inconclusive") {
		t.Fatalf("verdict = %q, want inconclusive", c.Verdict)
	}
}

func TestCompareVocabularySkipsUnpairedAndErroredQuestions(t *testing.T) {
	base := VocabRun{Label: "empty", Answers: []VocabAnswer{
		fakeVocabAnswer("q1", 2, 4),
		fakeVocabAnswer("q2", 2, 4),
	}}
	errored := fakeVocabAnswer("q2", 4, 4)
	errored.Err = "boom"
	seeded := VocabRun{Label: "seeded", Answers: []VocabAnswer{
		fakeVocabAnswer("q1", 3, 4),
		errored,
		fakeVocabAnswer("q3", 4, 4),
	}}
	c := CompareVocabulary(base, seeded, 1)
	if c.PairedCount != 1 {
		t.Fatalf("paired = %d, want 1", c.PairedCount)
	}
	if len(c.Common) != 1 || c.Common[0].QuestionID != "q1" {
		t.Fatalf("common = %+v", c.Common)
	}
}

func TestRenderVocabComparisonShowsVerdictAndCosts(t *testing.T) {
	c := CompareVocabulary(
		VocabRun{Label: "empty", CostUSD: 0.10, Answers: []VocabAnswer{fakeVocabAnswer("q1", 1, 4)}},
		VocabRun{Label: "seeded", CostUSD: 0.20, Answers: []VocabAnswer{fakeVocabAnswer("q1", 2, 4)}},
		5,
	)
	out := RenderVocabComparison(c)
	for _, want := range []string{"inconclusive", "empty", "seeded", "$0.1000", "$0.2000", "q1", "1/4", "2/4"} {
		if !strings.Contains(out, want) {
			t.Fatalf("render missing %q:\n%s", want, out)
		}
	}
}
