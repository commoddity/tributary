package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// researchReport builds a report whose answers live under a comparison baseline, which is the
// shape the research arm produces: it judges inside the comparison rather than through Runner.
func researchReport(texts ...string) evals.Report {
	answers := make([]evals.Answer, 0, len(texts))
	for i, text := range texts {
		answers = append(answers, evals.Answer{
			QuestionID: "q" + string(rune('1'+i)),
			Question:   "Why does the pattern persist?",
			Text:       text,
			Judgement: evals.Judgement{Verdicts: []evals.Verdict{{
				Dimension: evals.DimComprehensiveness, Pass: true, Note: "it answers the question",
			}}},
		})
	}
	return evals.Report{
		Set: "research-rubric", StartedAt: "2026-12-09T00:00:00Z",
		Comparison: &evals.Comparison{Baselines: []evals.BaselineResult{{
			Baseline: evals.BaselineResearch, Answers: answers,
		}}},
	}
}

// TestReaderReview_includesResearchAnswers is the regression for a document that said
// "Answers: 0" above a run holding twelve.
//
// The research arm writes its answers under Comparison.Baselines[].Answers, and this document
// read only r.Questions. A reviewer opening it would have found nothing to review, which is a
// worse failure than a low score: it silently reports that the run produced no output.
func TestReaderReview_includesResearchAnswers(t *testing.T) {
	r := researchReport("The pattern persists because of the relation between the two.",
		"A second answer, also long enough to be reviewed by a person reading this document.")

	doc := evals.ReaderReviewDoc(evals.ReaderReviewSettings{Report: r})

	if strings.Contains(doc, "Answers: **0**") || strings.Contains(doc, "Answers: 0") {
		t.Fatalf("the review document reports zero answers for a run holding two:\n%s", doc)
	}
	if !strings.Contains(doc, "Answers: **2**") && !strings.Contains(doc, "Answers: 2") {
		t.Errorf("the review document does not state the two answers:\n%s", doc)
	}
	if !strings.Contains(doc, "The pattern persists because") {
		t.Error("the review document does not print the first answer")
	}
}

// TestContactSheet_includesResearchAnswers checks the same source for the labelling sheet.
func TestContactSheet_includesResearchAnswers(t *testing.T) {
	r := researchReport("An answer with enough text that a person has something to judge.")

	doc := evals.LabelSheet(r, evals.ResearchLabelDimensions(), 0)
	if !strings.Contains(doc, "An answer with enough text") {
		t.Fatalf("the labelling sheet omitted the research answer:\n%s", doc)
	}
}
