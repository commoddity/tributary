package evals_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// TestCost_coversAFailedJudgeCall is the cap leak this test exists for: a judge
// call that fails still costs money, and a run that forgets it lets the cap
// overshoot by one judged attempt per failure. With a retry that is two.
func TestCost_coversAFailedJudgeCall(t *testing.T) {
	q := evals.Question{
		ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral,
		Mode: evals.ModeResearch, Question: "What is X?", Notes: "Y.",
	}
	partial := `{"verdicts":[{"dimension":"faithfulness","pass":true,"note":"x"}],"summary":"s"}`
	h := newHarness(t, harnessOpts{
		questions:     []evals.Question{q},
		judgeSequence: []string{partial, partial},
	})
	report, err := h.runner.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	ans := report.Questions[0]
	if ans.Err == "" {
		t.Fatal("expected a judge error")
	}
	// Both judge attempts billed tokens; the report must price both, or the cap
	// never sees the money.
	if ans.JudgeCost.InputTokens == 0 && ans.JudgeCost.OutputTokens == 0 {
		t.Fatal("a failed judge call recorded no usage, so the cap cannot see its cost")
	}
	if report.TotalCostUSD <= 0 {
		t.Fatalf("total cost = %v, want the failed judgement priced", report.TotalCostUSD)
	}
}

// TestCost_coversARetriedJudgeCall checks that a judgement which succeeds on the
// retry is billed for both attempts, not only the one that parsed.
func TestCost_coversARetriedJudgeCall(t *testing.T) {
	q := evals.Question{
		ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral,
		Mode: evals.ModeResearch, Question: "What is X?", Notes: "Y.",
	}
	partial := `{"verdicts":[{"dimension":"faithfulness","pass":true,"note":"x"}],"summary":"s"}`
	h := newHarness(t, harnessOpts{
		questions:     []evals.Question{q},
		judgeSequence: []string{partial, mainJudgeJSONFor(q)},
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
	// Each judge reply in the harness bills 500 input and 200 output tokens, so a
	// retried judgement bills twice that. Billing once would undercount the cap.
	if ans.JudgeCost.InputTokens != 1000 {
		t.Fatalf("judge input tokens = %d, want 1000 (both attempts priced)", ans.JudgeCost.InputTokens)
	}
	if ans.JudgeCost.OutputTokens != 400 {
		t.Fatalf("judge output tokens = %d, want 400 (both attempts priced)", ans.JudgeCost.OutputTokens)
	}
}
