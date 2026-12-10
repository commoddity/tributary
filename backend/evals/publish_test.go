package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// TestPublishGate is the guard between a report existing and a number being
// published as fact. Each rule here exists because publishing without it would make
// a claim the run did not earn.
func TestPublishGate(t *testing.T) {
	good := func() evals.Report {
		return evals.Report{
			Set:       "public-sample",
			StartedAt: "2026-12-07T00:00:00Z",
			Config: evals.RunConfig{
				JudgeModel: "a-judge", JudgePromptVersion: "v7", SetPathHash: "abc123",
			},
			Calibration: &evals.AgreementReport{
				AnswersCompared: 30, LabelledAnswers: 30, Overall: 0.9,
				Source: evals.SourceHuman,
				Dimensions: map[evals.Dimension]*evals.DimensionAgreement{
					evals.DimFaithfulness: {Compared: 30, Agreed: 27, Agreement: 0.9},
				},
			},
			Questions: []evals.Answer{{QuestionID: "q1", Kind: evals.KindLookup}},
		}
	}

	t.Run("a calibrated public report may be published", func(t *testing.T) {
		if err := evals.Publishable(good(), "backend/evals/sample/questions.yaml"); err != nil {
			t.Fatalf("a good report was refused: %v", err)
		}
	})

	t.Run("an uncalibrated report may not", func(t *testing.T) {
		r := good()
		r.Calibration = nil
		err := evals.Publishable(r, "backend/evals/sample/questions.yaml")
		if err == nil {
			t.Fatal("an uncalibrated report was accepted for publication")
		}
		if !strings.Contains(err.Error(), "calibrat") {
			t.Fatalf("error = %q", err)
		}
	})

	t.Run("a synthetic calibration may not be published as reliability", func(t *testing.T) {
		r := good()
		r.Calibration.Source = evals.SourceSynthetic
		err := evals.Publishable(r, "backend/evals/sample/questions.yaml")
		if err == nil {
			t.Fatal("a synthetic calibration was accepted for publication")
		}
		if !strings.Contains(err.Error(), "human") {
			t.Fatalf("error = %q, want it to say the labels are not human", err)
		}
	})

	t.Run("too few labels may not be published", func(t *testing.T) {
		r := good()
		r.Calibration.AnswersCompared = 5
		r.Calibration.LabelledAnswers = 5
		if err := evals.Publishable(r, "backend/evals/sample/questions.yaml"); err == nil {
			t.Fatal("a report calibrated on five answers was accepted; the intent asks for 30")
		}
	})

	t.Run("a report over a private set may not be published", func(t *testing.T) {
		r := good()
		err := evals.Publishable(r, "/home/operator/sets/private.yaml")
		if err == nil {
			t.Fatal("a report over a private set was accepted for publication")
		}
		if !strings.Contains(err.Error(), "public") {
			t.Fatalf("error = %q", err)
		}
	})

	t.Run("the judge must be named", func(t *testing.T) {
		r := good()
		r.Config.JudgeModel = ""
		if err := evals.Publishable(r, "backend/evals/sample/questions.yaml"); err == nil {
			t.Fatal("a report with no judge recorded was accepted")
		}
	})
}

// TestPublishGate_researchArmMustCarryJudgedAnswers is the honesty rule for the research arm.
//
// The arm used to count completion and never call a judge, so a dimension on it could only
// have come from a change that added the claim without measuring it. It now loads each
// finished job's report and judges it, so the rule is narrower: a dimension must have a
// judged answer under it, or it is a score nothing produced.
func TestPublishGate_researchArmMustCarryJudgedAnswers(t *testing.T) {
	r := evals.Report{
		Set: "public-sample", StartedAt: "2026-12-07T00:00:00Z",
		Config: evals.RunConfig{JudgeModel: "a-judge"},
		Calibration: &evals.AgreementReport{
			AnswersCompared: 30, LabelledAnswers: 30, Source: evals.SourceHuman,
		},
		Comparison: &evals.Comparison{Baselines: []evals.BaselineResult{
			{
				Baseline: evals.BaselineResearch,
				// Dimensions with no judged answer behind them: the score has no evidence.
				Dimensions: map[evals.Dimension]*evals.DimensionAgreement{
					evals.DimComprehensiveness: {Compared: 3, Agreed: 2},
				},
			},
		}},
	}
	if err := evals.Publishable(r, "backend/evals/sample/questions.yaml"); err == nil {
		t.Fatal("a research row with dimensions but no judged answer was accepted")
	}
}

// TestPublishGate_researchArmMayPublishAJudgedScore is the other half: the arm can now publish
// rubric scores, because it computes them from the report the job wrote. A gate that refused
// every research score would make the one path the product ships unpublishable.
func TestPublishGate_researchArmMayPublishAJudgedScore(t *testing.T) {
	r := evals.Report{
		Set: "public-sample", StartedAt: "2026-12-07T00:00:00Z",
		Config: evals.RunConfig{JudgeModel: "a-judge"},
		Calibration: &evals.AgreementReport{
			AnswersCompared: 30, LabelledAnswers: 30, Source: evals.SourceHuman,
		},
		Comparison: &evals.Comparison{Baselines: []evals.BaselineResult{
			{
				Baseline:  evals.BaselineResearch,
				Questions: 1,
				Dimensions: map[evals.Dimension]*evals.DimensionAgreement{
					evals.DimComprehensiveness: {Compared: 1, Agreed: 1},
				},
				Answers: []evals.Answer{{
					QuestionID: "q1",
					Text:       "A report [1].",
					Passages:   []evals.Passage{{Number: 1, Title: "A Work", Text: "Evidence."}},
					Judgement: evals.Judgement{Verdicts: []evals.Verdict{
						{Dimension: evals.DimComprehensiveness, Pass: true, Note: "covers the question"},
					}},
				}},
			},
		}},
	}
	if err := evals.Publishable(r, "backend/evals/sample/questions.yaml"); err != nil {
		t.Fatalf("a research arm with a judged report was refused publication: %v", err)
	}
}
