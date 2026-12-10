package evals_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
)

// pricingTable prices "fake/m" at $1 per million input tokens and $2 per million
// output tokens, so an answer's bill is its token count in plain numbers.
func pricingTable() model.PriceTable {
	return model.NewPriceTable([]config.PriceRow{{
		Provider: "fake", Model: "m", InputPerMtok: 1, OutputPerMtok: 2,
	}})
}

// TestCost_pricesJudgeUsageAtTheModelThatJudged is the cap leak this test exists
// for: a research answer carries no provider or model of its own, because a job
// wrote it, so pricing the judge bill at the answer's model silently priced it at
// nothing.
func TestCost_pricesJudgeUsageAtTheModelThatJudged(t *testing.T) {
	prices := pricingTable()
	million := model.Usage{InputTokens: 1_000_000}

	tests := []struct {
		name string
		a    evals.Answer
		want float64
	}{
		{
			name: "the judge's own model prices the judge bill",
			a:    evals.Answer{JudgeCost: million, JudgeProvider: "fake", JudgeModel: "m"},
			want: 1.0,
		},
		{
			name: "an answer with no judge model falls back to its own model",
			a:    evals.Answer{JudgeCost: million, Provider: "fake", Model: "m"},
			want: 1.0,
		},
		{
			name: "neither set prices nothing, which is the defect",
			a:    evals.Answer{JudgeCost: million},
			want: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := evals.Cost(tt.a, prices); got != tt.want {
				t.Fatalf("Cost = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestJudgeAnswer_recordsTheJudgeModel pins that a judged answer names what
// judged it, so a stored report can say which model produced its scores and the
// bill can be priced at that model rather than at the writer's.
func TestJudgeAnswer_recordsTheJudgeModel(t *testing.T) {
	q := q1()
	steps := []model.FakeStep{{
		Text: judgeJSON(), Provider: "fake", Model: "m",
		Usage: model.Usage{InputTokens: 500, OutputTokens: 200},
	}}
	// One reply per reading dimension follows the main call, with zero usage so the
	// point of this test stays the judge's identity rather than the bill.
	for _, d := range evals.ReadingDimensionsFor(q) {
		steps = append(steps, model.FakeStep{
			Text: readingVerdictForTest(q, d), Provider: "fake", Model: "m",
		})
	}
	rec := &model.MemRecorder{}
	chain := &model.Chain{
		Chat:     []model.Hop{{Provider: "fake", Caller: model.FakeCaller{Fake: model.NewFake(steps, rec)}}},
		Recorder: rec,
	}
	r := evals.NewRunner(evals.Options{
		Chain:     chain,
		Prompts:   prompts.Loader{},
		Prices:    pricingTable(),
		JudgeRole: model.RoleChat,
	})

	got := r.JudgeAnswer(t.Context(), q, evals.Answer{
		QuestionID: "q1",
		Text:       "An answer that is long enough to be accepted [1].",
		Passages:   []evals.Passage{{Number: 1, Title: "A", Text: "A passage."}},
	}, false)
	if got.Err != "" {
		t.Fatalf("answer error: %s", got.Err)
	}
	if got.JudgeProvider != "fake" || got.JudgeModel != "m" {
		t.Fatalf("judge = %q/%q, want fake/m", got.JudgeProvider, got.JudgeModel)
	}
	if cost := evals.Cost(got, pricingTable()); cost <= 0 {
		t.Fatalf("cost = %v, want the judge call priced", cost)
	}
}

// TestPerClaimPass_isPriced pins that the per-claim calls reach the judge bill.
// Each call was billed and thrown away, so a report showed a judge cost that
// omitted every claim check it paid for.
func TestPerClaimPass_isPriced(t *testing.T) {
	h := newHarness(t, harnessOpts{
		questions:    []evals.Question{q1()},
		claimReplies: []string{`{"verdict":"inference","note":"n"}`},
	})
	report, err := h.runner.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	ans := report.Questions[0]
	if ans.Err != "" {
		t.Fatalf("answer error: %s", ans.Err)
	}
	// One judge reply bills 500/200; one claim reply bills the same again.
	if ans.JudgeCost.InputTokens != 1000 {
		t.Fatalf("judge input tokens = %d, want 1000 (the claim call billed too)", ans.JudgeCost.InputTokens)
	}
	if ans.JudgeCost.OutputTokens != 400 {
		t.Fatalf("judge output tokens = %d, want 400 (the claim call billed too)", ans.JudgeCost.OutputTokens)
	}
}

// TestReport_judgeOfNamesTheJudgeThatJudged reads the judge off the answers a
// comparison stored under its baselines, which is where the research arm's
// judgements live.
func TestReport_judgeOfNamesTheJudgeThatJudged(t *testing.T) {
	report := evals.Report{Comparison: &evals.Comparison{Baselines: []evals.BaselineResult{{
		Baseline: evals.BaselineResearch,
		Answers: []evals.Answer{
			{QuestionID: "a"},
			{QuestionID: "b", JudgeProvider: "fake", JudgeModel: "m"},
		},
	}}}}
	provider, name := report.JudgeOf()
	if provider != "fake" || name != "m" {
		t.Fatalf("JudgeOf = %q/%q, want fake/m", provider, name)
	}

	if provider, name := (evals.Report{}).JudgeOf(); provider != "" || name != "" {
		t.Fatalf("empty report JudgeOf = %q/%q, want empty", provider, name)
	}
}
