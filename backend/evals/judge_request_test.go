package evals_test

import (
	"context"
	"sync"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
)

type recordingCaller struct {
	mu       sync.Mutex
	requests []model.GenerateRequest
	reply    string
}

func (c *recordingCaller) Generate(_ context.Context, _ string, req model.GenerateRequest) (model.GenerateResponse, error) {
	c.mu.Lock()
	c.requests = append(c.requests, req)
	c.mu.Unlock()
	return model.GenerateResponse{Text: c.reply, Provider: "fake", Model: "fake"}, nil
}

func (c *recordingCaller) Stream(context.Context, string, model.GenerateRequest) (model.Stream, error) {
	return nil, nil
}

func TestTheMainJudgeDoesNotThinkAndBoundsItsOutput(t *testing.T) {
	caller := &recordingCaller{reply: `{"verdicts":[]}`}
	chain := &model.Chain{
		Utility: []model.Hop{{Provider: "fake", Model: "fake", Caller: caller}},
	}
	runner := evals.NewRunner(evals.Options{
		Chain: chain,
		Set:   evals.Set{Name: "t", Questions: []evals.Question{{ID: "q1", Question: "q"}}},
	})
	runner.JudgeAnswer(context.Background(), evals.Question{ID: "q1", Question: "q"},
		evals.Answer{QuestionID: "q1", Text: "an answer with enough words to judge"}, false)

	if len(caller.requests) == 0 {
		t.Fatal("the judge made no call")
	}
	got := caller.requests[0]
	if !got.NoThinking {
		t.Fatal("the judge must disable thinking: a provider that thinks spends the output budget before answering and the run stalls")
	}
	if got.MaxTokens <= 0 {
		t.Fatal("the judge must bound its output")
	}
}
