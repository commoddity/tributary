package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
)

// TestJudgementRetryOnce pins the retry rule: a malformed reply is retried once
// and, if still malformed, recorded as an error naming the missing dimension.
//
// No provider error is retried here. A provider failure is already the chain's to
// fall over, and retrying it in the runner would double a delay and hide which
// layer failed.
func TestJudgementRetryOnce(t *testing.T) {
	q := evals.Question{
		ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral,
		Mode: evals.ModeResearch, Question: "What is X?", Notes: "It must say Y.",
	}
	partial := `{"verdicts":[{"dimension":"faithfulness","pass":true,"note":"x"}],"summary":"s"}`

	t.Run("a valid answer is not retried", func(t *testing.T) {
		h := newHarness(t, harnessOpts{questions: []evals.Question{q}})
		report, err := h.runner.Run(t.Context())
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		if report.Questions[0].JudgementAttempts != 1 {
			t.Fatalf("attempts = %d, want 1", report.Questions[0].JudgementAttempts)
		}
	})

	t.Run("a malformed answer is retried once then recorded as an error", func(t *testing.T) {
		h := newHarness(t, harnessOpts{
			questions: []evals.Question{q},
			// Both judge replies are malformed.
			judgeSequence: []string{partial, partial},
		})
		report, err := h.runner.Run(t.Context())
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		ans := report.Questions[0]
		if ans.Err == "" {
			t.Fatal("a malformed judgement must be recorded as an error")
		}
		if !strings.Contains(ans.Err, "did not score") {
			t.Fatalf("error = %q", ans.Err)
		}
		if ans.JudgementAttempts != 2 {
			t.Fatalf("attempts = %d, want 2 (one retry)", ans.JudgementAttempts)
		}
		if len(ans.Judgement.Verdicts) != 0 {
			t.Fatalf("verdicts = %d, want none for a failed judgement", len(ans.Judgement.Verdicts))
		}
	})

	t.Run("a malformed answer that is valid on the retry is accepted", func(t *testing.T) {
		// First judge reply malformed, second complete.
		h := newHarness(t, harnessOpts{
			questions: []evals.Question{q},
			judgeSequence: []string{
				partial,
				judgeJSONFor(q),
			},
		})
		report, err := h.runner.Run(t.Context())
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		ans := report.Questions[0]
		if ans.Err != "" {
			t.Fatalf("answer error: %s", ans.Err)
		}
		if ans.JudgementAttempts != 2 {
			t.Fatalf("attempts = %d, want 2", ans.JudgementAttempts)
		}
		if !ans.Judgement.PassedFor(q) {
			t.Fatalf("judgement did not pass: %+v", ans.Judgement)
		}
	})

	t.Run("a provider error is not retried here", func(t *testing.T) {
		retried := evals.ShouldRetryJudgement(model.GenerateRequest{}, errProvider{})
		if retried {
			t.Fatal("a provider error must not be retried in the runner")
		}
		if !evals.ShouldRetryJudgement(model.GenerateRequest{}, errParse{}) {
			t.Fatal("a parse error must be retried once")
		}
	})
}

type errProvider struct{}

func (errProvider) Error() string { return "provider failed" }

type errParse struct{}

func (errParse) Error() string { return "evals: judge did not score \"faithfulness\"" }

// judgeJSONFor builds a complete judgement for one question.
func judgeJSONFor(q evals.Question) string {
	dims := evals.JudgeDimensionsFor(q)
	parts := make([]string, 0, len(dims))
	for _, d := range dims {
		parts = append(parts, `{"dimension":"`+string(d)+`","pass":true,"note":"ok"}`)
	}
	return `{"verdicts":[` + strings.Join(parts, ",") + `],"summary":"s"}`
}
