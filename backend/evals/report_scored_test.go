package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// TestReport_scoredQuestionsCountsComparisonAnswers checks that the headline count comes
// from every answer the report holds. The research arm judges inside the comparison, so a
// count of r.Questions printed "0 scored" directly above a real judged score.
func TestReport_scoredQuestionsCountsComparisonAnswers(t *testing.T) {
	r := evals.Report{
		Set: "research-rubric", StartedAt: "2026-12-09T00:00:00Z",
		Comparison: &evals.Comparison{
			Baselines: []evals.BaselineResult{{
				Baseline: evals.BaselineResearch,
				Answers: []evals.Answer{
					{QuestionID: "q1"}, {QuestionID: "q2"}, {QuestionID: "q3"},
				},
			}},
		},
	}
	r.Finish()

	md := r.Markdown()
	if !strings.Contains(md, "3 scored") {
		t.Errorf("report does not count the comparison's answers:\n%s", md)
	}
	if strings.Contains(md, "0 scored") {
		t.Errorf("report counts zero while holding three answers:\n%s", md)
	}
}

// TestReport_scoredQuestionsCountsEachQuestionOnce checks that a bare answer and a judged
// research answer for the same question is one scored question, not two.
func TestReport_scoredQuestionsCountsEachQuestionOnce(t *testing.T) {
	r := evals.Report{
		Set: "research-rubric", StartedAt: "2026-12-09T00:00:00Z",
		Questions: []evals.Answer{{QuestionID: "q1"}},
		Comparison: &evals.Comparison{
			Baselines: []evals.BaselineResult{{
				Baseline: evals.BaselineResearch,
				Answers:  []evals.Answer{{QuestionID: "q1"}, {QuestionID: "q2"}},
			}},
		},
	}
	r.Finish()

	if md := r.Markdown(); !strings.Contains(md, "2 scored") {
		t.Errorf("report does not count distinct questions across arms:\n%s", md)
	}
}
