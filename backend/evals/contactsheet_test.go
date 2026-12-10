package evals

import (
	"strings"
	"testing"
)

func sampleReport() Report {
	return Report{
		Set: "s",
		QuestionSet: []Question{{
			ID: "q1", Question: "What happened?", Notes: "It must name the year and the actor.",
		}},
		Questions: []Answer{{
			QuestionID: "q1",
			Question:   "What happened?",
			Text:       "The agency acted in 2026 [1].",
			Passages:   []Passage{{Number: 1, Title: "A Source", Text: "The agency acted in 2026."}},
			Judgement: Judgement{Verdicts: []Verdict{
				{Dimension: DimFaithfulness, Pass: false, Note: "UNIQUE-JUDGE-REASON"},
				{Dimension: DimCitationPrecision, Pass: true, Note: "UNIQUE-PRECISION-REASON"},
			}},
		}},
	}
}

// TestLabelSheet_cannotLeakTheJudgement is the anchoring guarantee, and it is the reason
// this is two files rather than one.
//
// A person can ignore an instruction not to peek. They cannot read a verdict that is not
// in the file they have open. So the sheet must contain the question, the standard, the
// answer and the passages, and no verdict, no reason and no pass rate.
func TestLabelSheet_cannotLeakTheJudgement(t *testing.T) {
	sheet := LabelSheet(sampleReport(), DefaultLabelDimensions(), 30)

	for _, forbidden := range []string{"UNIQUE-JUDGE-REASON", "UNIQUE-PRECISION-REASON"} {
		if strings.Contains(sheet, forbidden) {
			t.Fatalf("the sheet contains a judge reason: %q", forbidden)
		}
	}
	for _, word := range []string{"PASS —", "**PASS**", "**FAIL**"} {
		if strings.Contains(sheet, word) {
			t.Errorf("the sheet contains a judge verdict marker: %q", word)
		}
	}
	// It must contain what a person needs.
	for _, want := range []string{"What happened?", "It must name the year", "The agency acted", "Your verdict"} {
		if !strings.Contains(sheet, want) {
			t.Errorf("the sheet is missing %q", want)
		}
	}
}

// TestJudgeVerdictsDoc_holdsTheJudgement checks the companion file does carry the verdicts,
// so the comparison is possible after the person has finished.
func TestJudgeVerdictsDoc_holdsTheJudgement(t *testing.T) {
	doc := JudgeVerdictsDoc(sampleReport(), DefaultLabelDimensions(), 30)
	for _, want := range []string{"UNIQUE-JUDGE-REASON", "UNIQUE-PRECISION-REASON", "FAIL", "PASS"} {
		if !strings.Contains(doc, want) {
			t.Errorf("the verdicts file is missing %q", want)
		}
	}
	if strings.Contains(doc, "Your verdict") {
		t.Error("the verdicts file must not ask for a verdict")
	}
}

// TestLabelSheet_leavesABlankVerdictPerDimension checks the sheet asks for exactly the
// dimensions chosen, so a person is not handed the whole rubric.
func TestLabelSheet_leavesABlankVerdictPerDimension(t *testing.T) {
	sheet := LabelSheet(sampleReport(), []Dimension{DimFaithfulness}, 30)
	if strings.Count(sheet, "PASS or FAIL") != 1 {
		t.Fatalf("expected one blank verdict, got %d", strings.Count(sheet, "PASS or FAIL"))
	}
	if strings.Contains(sheet, "Citation precision: PASS or FAIL") {
		t.Error("a dimension outside the requested set was asked for")
	}
}

// TestLabelSheet_limitIsHonoured keeps the task to a size a person will finish.
func TestLabelSheet_limitIsHonoured(t *testing.T) {
	r := sampleReport()
	r.Questions = append(r.Questions, Answer{QuestionID: "q2", Text: "another"})
	if got := strings.Count(LabelSheet(r, DefaultLabelDimensions(), 1), "## 1. "); got != 1 {
		t.Fatalf("limit not honoured: %d headings", got)
	}
	if strings.Contains(LabelSheet(r, DefaultLabelDimensions(), 1), "## 2. ") {
		t.Fatal("limit not honoured: a second answer was included")
	}
}

// TestLabelSheet_readsAComparisonRun is the defect that produced an empty sheet.
//
// A comparison run stores its answers under the baseline that produced them, so a sheet
// reading only the top-level list came out with zero answers — which looks like a task with
// nothing to do rather than a bug.
func TestLabelSheet_readsAComparisonRun(t *testing.T) {
	r := Report{
		Set:         "s",
		QuestionSet: []Question{{ID: "q1", Question: "What happened?", Notes: "It must name the year."}},
		Comparison: &Comparison{Baselines: []BaselineResult{{
			Baseline: BaselineGrounded,
			Answers: []Answer{{
				QuestionID: "q1",
				Text:       "The agency acted in 2026 [1].",
				Passages:   []Passage{{Number: 1, Title: "A Source", Text: "The agency acted in 2026."}},
				Judgement:  Judgement{Verdicts: []Verdict{{Dimension: DimFaithfulness, Pass: true, Note: "ok"}}},
			}},
		}}},
	}
	sheet := LabelSheet(r, DefaultLabelDimensions(), 30)
	if !strings.Contains(sheet, "Answers to judge: **1**") {
		t.Fatalf("the sheet did not read the comparison's answers:\n%s", sheet)
	}
	if !strings.Contains(sheet, "The agency acted") {
		t.Error("the sheet does not contain the answer text")
	}
}
