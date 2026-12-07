package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// TestReport_calibrationSection checks that a judged report shows agreement, and
// that a report with no labels says so instead of printing zero agreement.
func TestReport_calibrationSection(t *testing.T) {
	base := func(cal *evals.AgreementReport) evals.Report {
		return evals.Report{
			Set: "public-sample", StartedAt: "2026-12-07T00:00:00Z",
			Config: evals.RunConfig{
				JudgeProvider: "a-provider", JudgeModel: "a-judge",
				JudgeRole: "utility", JudgePromptVersion: "v7",
			},
			Calibration: cal,
		}
	}

	t.Run("with labels", func(t *testing.T) {
		md := base(&evals.AgreementReport{
			AnswersCompared: 3, LabelledAnswers: 3, Overall: 0.75,
			Dimensions: map[evals.Dimension]*evals.DimensionAgreement{
				evals.DimFaithfulness: {Compared: 3, Agreed: 3, Agreement: 1},
				evals.DimSectionFidelity: {
					Compared: 3, Agreed: 1, Agreement: 0.333, LowerConfidence: true,
				},
			},
		}).Markdown()

		for _, want := range []string{"Calibration", "Faithfulness", "Section fidelity", "lower confidence"} {
			if !strings.Contains(md, want) {
				t.Errorf("report does not mention %q", want)
			}
		}
		// Faithfulness is the dependable one and must not be flagged.
		if strings.Contains(md, "Faithfulness** — lower confidence") {
			t.Error("faithfulness must not be flagged as lower confidence")
		}
	})

	t.Run("without labels", func(t *testing.T) {
		md := base(nil).Markdown()
		if !strings.Contains(md, "No human labels") && !strings.Contains(md, "not calibrated") {
			t.Errorf("report does not say calibration is absent:\n%s", md)
		}
		if strings.Contains(md, "0% agreement") {
			t.Error("an unlabelled report must not print zero agreement")
		}
	})

	t.Run("labels that matched nothing", func(t *testing.T) {
		md := base(&evals.AgreementReport{
			AnswersCompared: 0, LabelledAnswers: 2,
			UnmatchedLabels: []string{"q1", "q2"},
		}).Markdown()
		if !strings.Contains(md, "q1") {
			t.Errorf("report does not name the unmatched labels:\n%s", md)
		}
	})
}

// TestReport_judgeConfig checks the reproducibility record: a judged score names
// the judge that produced it.
func TestReport_judgeConfig(t *testing.T) {
	r := evals.Report{
		Set: "public-sample", StartedAt: "2026-12-07T00:00:00Z",
		Config: evals.RunConfig{
			JudgeProvider: "a-provider", JudgeModel: "a-judge",
			JudgeRole: "utility", JudgePromptVersion: "v7",
		},
	}
	md := r.Markdown()
	for _, want := range []string{"a-judge", "a-provider", "utility", "v7"} {
		if !strings.Contains(md, want) {
			t.Errorf("report does not record %q", want)
		}
	}
}

// TestReport_retriedJudgements checks that a run where the judge needed a retry
// says so: a number produced by an unstable judge should be read with care.
func TestReport_retriedJudgements(t *testing.T) {
	r := evals.Report{
		Set: "public-sample", StartedAt: "2026-12-07T00:00:00Z",
		Questions: []evals.Answer{
			{QuestionID: "q1", Kind: evals.KindLookup, JudgementAttempts: 2},
			{QuestionID: "q2", Kind: evals.KindLookup, JudgementAttempts: 1},
		},
	}
	r.Finish()
	md := r.Markdown()
	if !strings.Contains(md, "retr") {
		t.Errorf("report does not mention the retried judgement:\n%s", md)
	}
	if r.RetriedJudgements != 1 {
		t.Fatalf("retried = %d, want 1", r.RetriedJudgements)
	}
}
