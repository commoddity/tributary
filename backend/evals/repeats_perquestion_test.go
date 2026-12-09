package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// TestCompare_showsPerQuestionSpread checks that a pooled rate cannot hide an unstable
// question.
//
// Measured overnight: five identical runs of five questions. The pooled judged spread was
// 0.217, which read as "the system is unstable". Per question, four were stable (one verdict
// apart) and one swung 7 of 15 dimensions. Pooled, the unstable question is invisible; the
// per-question table is what says which question to look at.
func TestCompare_showsPerQuestionSpread(t *testing.T) {
	samples := []evals.RunSample{
		{Name: "run-1", Judged: 0.55, JudgedVerdicts: 15,
			PerQuestion: map[string]float64{"q-stable": 15.0 / 15, "q-unstable": 8.0 / 15}},
		{Name: "run-2", Judged: 1.00, JudgedVerdicts: 15,
			PerQuestion: map[string]float64{"q-stable": 15.0 / 15, "q-unstable": 15.0 / 15}},
		{Name: "run-3", Judged: 0.53, JudgedVerdicts: 15,
			PerQuestion: map[string]float64{"q-stable": 14.0 / 15, "q-unstable": 8.0 / 15}},
	}
	group := evals.Summarise("research", samples)
	md := evals.CompareMarkdown([]evals.Summary{group, group}, "judged",
		func(s evals.Summary) evals.Range { return s.Judged })

	if !strings.Contains(md, "q-unstable") {
		t.Fatalf("the comparison does not name the unstable question:\n%s", md)
	}
	if !strings.Contains(md, "Per question") && !strings.Contains(md, "per question") {
		t.Errorf("the comparison has no per-question section:\n%s", md)
	}
}

// TestCompare_perQuestionShowsEveryGroupsQuestions is the regression for a silent omission:
// the table used to read its question list from the first group only, so a question measured
// by a later configuration was dropped without a trace.
func TestCompare_perQuestionShowsEveryGroupsQuestions(t *testing.T) {
	a := evals.Summarise("research", []evals.RunSample{
		{Name: "r1", Judged: 0.8, JudgedVerdicts: 15, PerQuestion: map[string]float64{"q1": 0.9}},
		{Name: "r2", Judged: 0.8, JudgedVerdicts: 15, PerQuestion: map[string]float64{"q1": 1.0}},
	})
	b := evals.Summarise("plain", []evals.RunSample{
		{Name: "r1", Judged: 0.6, JudgedVerdicts: 15, PerQuestion: map[string]float64{
			"q1": 0.5, "q-only-in-second": 0.4,
		}},
		{Name: "r2", Judged: 0.6, JudgedVerdicts: 15, PerQuestion: map[string]float64{
			"q1": 0.6, "q-only-in-second": 0.8,
		}},
	})
	md := evals.CompareMarkdown([]evals.Summary{a, b}, "judged",
		func(s evals.Summary) evals.Range { return s.Judged })

	if !strings.Contains(md, "q-only-in-second") {
		t.Fatalf("a question present only in the second group was dropped:\n%s", md)
	}
	if !strings.Contains(md, "q1") {
		t.Errorf("the shared question is missing:\n%s", md)
	}
}

// TestCompare_perQuestionNeedsRepeats stops a single run claiming a per-question spread. One
// run has no spread, and printing 0.000 beside a question would say it is perfectly stable.
func TestCompare_perQuestionNeedsRepeats(t *testing.T) {
	group := evals.Summarise("research", []evals.RunSample{
		{Name: "run-1", Judged: 0.8, JudgedVerdicts: 15,
			PerQuestion: map[string]float64{"q1": 0.9}},
	})
	md := evals.CompareMarkdown([]evals.Summary{group, group}, "judged",
		func(s evals.Summary) evals.Range { return s.Judged })

	if strings.Contains(md, "| q1 |") {
		t.Fatalf("a single run reported a per-question spread:\n%s", md)
	}
}
