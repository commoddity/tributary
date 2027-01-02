package evals_test

import (
	"context"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
)

type mainVoteCaller struct {
	faithfulness []bool
	mainCalls    int
	seeds        []int64
}

func (c *mainVoteCaller) Generate(_ context.Context, _ string, req model.GenerateRequest) (model.GenerateResponse, error) {
	if !strings.Contains(req.Messages[0].Content, "Dimensions to score") {
		q := readingQuestion()
		return model.GenerateResponse{Text: readingVerdictForTest(q, evals.DimDialecticalStructure),
			Provider: "fake", Model: "m"}, nil
	}
	if req.Seed != nil {
		c.seeds = append(c.seeds, *req.Seed)
	}
	idx := c.mainCalls
	c.mainCalls++
	pass := true
	if idx < len(c.faithfulness) {
		pass = c.faithfulness[idx]
	}
	q := evals.Question{Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch}
	verdicts := make([]string, 0, 16)
	for _, d := range evals.MainJudgeDimensionsFor(q) {
		p := true
		if d == evals.DimFaithfulness {
			p = pass
		}
		verdicts = append(verdicts, `{"dimension":"`+string(d)+`","pass":`+boolJSON(p)+`,"note":"ok"}`)
	}
	return model.GenerateResponse{
		Text:     `{"verdicts":[` + strings.Join(verdicts, ",") + `],"summary":"s"}`,
		Provider: "fake", Model: "m",
	}, nil
}

func (c *mainVoteCaller) Stream(context.Context, string, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

func TestMainJudge_majorityVotesAndVariesSeeds(t *testing.T) {
	caller := &mainVoteCaller{faithfulness: []bool{false, true, true}}
	chain := &model.Chain{
		Chat: []model.Hop{{Provider: "fake", Model: "m", Caller: caller}},
	}
	var loader prompts.Loader
	r := evals.NewRunner(evals.Options{
		Chain:      chain,
		Prompts:    loader,
		JudgeRole:  model.RoleChat,
		JudgeVotes: 3,
	})
	q := evals.Question{
		ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral,
		Mode: evals.ModeResearch, Question: "What is X?", Notes: "Y.",
	}
	a := evals.Answer{QuestionID: q.ID, Text: answerText}
	ans := r.JudgeAnswerWith(t.Context(), q, a, evals.JudgeOptions{})
	if ans.Err != "" {
		t.Fatalf("JudgeAnswerWith error: %s", ans.Err)
	}
	if caller.mainCalls != 3 {
		t.Fatalf("main judge calls = %d, want 3 votes", caller.mainCalls)
	}
	if len(caller.seeds) != 3 {
		t.Fatalf("seeds = %v, want one per vote", caller.seeds)
	}
	if caller.seeds[0] == caller.seeds[1] || caller.seeds[1] == caller.seeds[2] {
		t.Fatalf("seeds = %v, want each vote to carry a distinct seed", caller.seeds)
	}
	for _, v := range ans.Judgement.Verdicts {
		if v.Dimension == evals.DimFaithfulness && !v.Pass {
			t.Fatal("majority pass was not carried on faithfulness")
		}
	}
}
