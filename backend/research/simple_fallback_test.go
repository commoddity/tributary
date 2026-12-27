package research

import (
	"context"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/search"
)

type countingModel struct {
	inner model.Model
	calls int
}

func (m *countingModel) Generate(ctx context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	m.calls++
	return m.inner.Generate(ctx, req)
}

func (m *countingModel) Stream(ctx context.Context, req model.GenerateRequest) (model.Stream, error) {
	return m.inner.Stream(ctx, req)
}

type fallbackAnswerModel struct{}

func (fallbackAnswerModel) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	prompt := ""
	if len(req.Messages) > 0 {
		prompt = req.Messages[0].Content
	}
	text := `{"intro":"These works answer it [11].","works":[{"chunk_id":11,"text":"The book explains the harbour [11]."}]}`
	if req.Role == model.RoleUtility {
		if strings.Contains(prompt, simpleQueryRewriteMarker) {
			text = `{"queries":["harbour party labour","mill labour unrest"]}`
		} else {
			text = `{"keep":[{"chunk_id":11,"score":90,"why":"answers"}]}`
		}
	}
	return model.GenerateResponse{Text: text, Provider: "deepinfra", Model: "llama"}, nil
}

func (fallbackAnswerModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

type hopModel struct{ inner model.Model }

func (h hopModel) Generate(ctx context.Context, _ string, req model.GenerateRequest) (model.GenerateResponse, error) {
	return h.inner.Generate(ctx, req)
}

func (h hopModel) Stream(ctx context.Context, _ string, req model.GenerateRequest) (model.Stream, error) {
	return h.inner.Stream(ctx, req)
}

func TestSimpleRetrievalBlockedJudgeFallsOverAndKeepsTheJobOnFallback(t *testing.T) {
	primary := &countingModel{inner: model.NewFake([]model.FakeStep{{
		Text: "", FinishReason: "blocked", Provider: "deepseek", Model: "flash", Repeat: true,
	}}, nil)}
	chain := &model.Chain{
		Chat: []model.Hop{
			{Provider: "deepseek", Model: "flash", Caller: hopModel{primary}},
			{Provider: "deepinfra", Model: "llama", Caller: hopModel{fallbackAnswerModel{}}},
		},
		Utility: []model.Hop{
			{Provider: "deepseek", Model: "flash", Caller: hopModel{primary}},
			{Provider: "deepinfra", Model: "llama", Caller: hopModel{fallbackAnswerModel{}}},
		},
		Refusal: &model.RefusalDetector{},
	}
	ret := &simpleRetriever{hits: []search.Hit{simpleHit(11, "book", "Harbour Book")}}
	reports := &reportMem{}
	svc, mem, _ := simpleService(t, chain, ret, reports)

	view, err := svc.Start(t.Context(), "owner", nil, false,
		"How does the Harbour Party manage labour unrest?", simpleRetrievalMethod)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if view.State != string(Done) {
		t.Fatalf("state = %s, want done", view.State)
	}
	if reports.saved != 1 {
		t.Fatalf("reports saved = %d, want 1", reports.saved)
	}
	if primary.calls != 1 {
		t.Fatalf("primary calls = %d, want 1 after the job stays on fallback", primary.calls)
	}
	job, err := mem.Get(t.Context(), view.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !job.FallbackPinned {
		t.Fatal("the job was not pinned to the fallback after the blocked call")
	}
}
