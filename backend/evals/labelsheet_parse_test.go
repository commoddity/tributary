package evals

import (
	"strings"
	"testing"
)

func filledSheet() string {
	return `# Answer labelling sheet

## 1. q1

**Question.** What happened?

**The answer.**

> The agency acted in 2026.

**Your verdict.**

- Faithfulness: PASS — the passage states the year and the actor.
- Citation precision: FAIL — the marker points at a passage about something else.

## 2. q2

**Question.** Why?

**Your verdict.**

- Faithfulness: FAIL — no passage states the cause given.
- Citation precision: PASS — the single citation bears on the claim.

---
`
}

// TestParseFilledSheet reads a completed sheet into labels.
func TestParseFilledSheet(t *testing.T) {
	labels, problems, err := ParseFilledSheet(filledSheet())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
	if len(labels.Answers) != 2 {
		t.Fatalf("answers = %d, want 2", len(labels.Answers))
	}
	if labels.Source != SourceHuman {
		t.Errorf("source = %q, want human: a filled sheet is a person's verdicts", labels.Source)
	}
	a := labels.Answers[0]
	if a.QuestionID != "q1" || len(a.Verdicts) != 2 {
		t.Fatalf("first answer = %+v", a)
	}
	if !a.Verdicts[0].Pass || a.Verdicts[1].Pass {
		t.Errorf("verdicts = %+v", a.Verdicts)
	}
	if !strings.Contains(a.Verdicts[0].Note, "states the year") {
		t.Errorf("the reason was not kept: %q", a.Verdicts[0].Note)
	}
}

// TestParseFilledSheet_reportsAnUnfinishedSheet is the rule that stops a half-done sheet
// from becoming calibration. A blank verdict is not a pass and not a fail; it is a task
// still to do, and the caller must be told rather than given a file that silently drops it.
func TestParseFilledSheet_reportsAnUnfinishedSheet(t *testing.T) {
	sheet := strings.Replace(filledSheet(),
		"- Citation precision: FAIL — the marker points at a passage about something else.",
		"- Citation precision: PASS or FAIL — (your reason, in your own words)", 1)
	labels, problems, err := ParseFilledSheet(sheet)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(labels.Answers) != 2 {
		t.Fatalf("an unfinished sheet should still parse: %d answers", len(labels.Answers))
	}
	if len(problems) != 1 {
		t.Fatalf("problems = %v, want one unfinished verdict", problems)
	}
	if !strings.Contains(problems[0], "q1") {
		t.Errorf("the problem does not name the question: %q", problems[0])
	}
	// One verdict on that answer, not two: the unfinished one is absent, not defaulted.
	if got := len(labels.Answers[0].Verdicts); got != 1 {
		t.Errorf("verdicts on q1 = %d, want 1", got)
	}
}

// TestParseFilledSheet_requiresAReason records that a bare PASS is not a label. The reason
// is what makes agreement comparable: a verdict without one cannot be checked against the
// judge's reasoning to see whether the two are measuring the same thing.
func TestParseFilledSheet_requiresAReason(t *testing.T) {
	sheet := strings.Replace(filledSheet(),
		"- Faithfulness: PASS — the passage states the year and the actor.",
		"- Faithfulness: PASS", 1)
	_, problems, err := ParseFilledSheet(sheet)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(problems) == 0 {
		t.Fatal("a verdict with no reason was accepted")
	}
	if !strings.Contains(problems[0], "reason") {
		t.Errorf("problem = %q, want it to name the missing reason", problems[0])
	}
}

// TestParseFilledSheet_catchesAnUnknownDimension keeps a hand-edited sheet honest.
func TestParseFilledSheet_catchesAnUnknownDimension(t *testing.T) {
	sheet := strings.Replace(filledSheet(), "- Faithfulness:", "- Vibes:", 1)
	_, problems, err := ParseFilledSheet(sheet)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(problems) == 0 {
		t.Fatal("an unknown dimension was accepted")
	}
}
