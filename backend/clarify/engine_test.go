package clarify

import (
	"context"
	"errors"
	"testing"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
)

// chainModel is one hop the engine can call.
type chainModel struct {
	text   string
	prompt string
	calls  int
}

func (m *chainModel) Generate(_ context.Context, _ string, req model.GenerateRequest) (model.GenerateResponse, error) {
	m.calls++
	if len(req.Messages) > 0 {
		m.prompt = req.Messages[0].Content
	}
	return model.GenerateResponse{Text: m.text, Provider: "fake", Model: "fake"}, nil
}

func (m *chainModel) Stream(context.Context, string, model.GenerateRequest) (model.Stream, error) {
	return nil, errors.New("stream is not used here")
}

// TestEngineAnswerSearchesTheWholeCorpus is the claim the grounded evaluation baseline
// rests on: `Answer` is the corpus-wide form, so a judged score there describes a path
// the product still offers rather than a deleted one. It must search with no document
// filter and still verify what it prints.
func TestEngineAnswerSearchesTheWholeCorpus(t *testing.T) {
	var got search.SearchRequest
	retriever := &search.FakeRetriever{
		SearchFn: func(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
			got = req
			return search.SearchResponse{Hits: []search.Hit{{ChunkIDs: []int64{1}, Score: 1, DocumentID: 9}}}, nil
		},
		ExpandFn: func(context.Context, int64) (reading.Unit, error) {
			return reading.Unit{ChunkID: 1, Text: "Alpha bravo delta."}, nil
		},
	}
	m := &chainModel{text: `Answer [1] "Alpha bravo delta."`}
	eng := NewEngine(retriever, nil, nil, 4)
	eng.Chain = &model.Chain{
		Chat: []model.Hop{{Provider: "fake", Model: "fake", Caller: m}},
	}
	var tokens, cites int
	err := eng.Answer(context.Background(), "what does alpha mean", search.SearchRequest{}, func(ev Event) error {
		switch ev.Type {
		case EventToken:
			tokens++
		case EventCitation:
			cites++
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Answer: %v", err)
	}
	if got.Query != "what does alpha mean" {
		t.Fatalf("query = %q", got.Query)
	}
	if len(got.DocumentIDs) != 0 {
		t.Fatalf("the corpus-wide form was confined to %v", got.DocumentIDs)
	}
	if tokens == 0 || cites != 1 {
		t.Fatalf("tokens = %d, citations = %d; want a streamed, cited answer", tokens, cites)
	}
}
