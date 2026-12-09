package research

import (
	"context"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
)

// truncatingModel returns the first text with the finish reason "length", then the
// second, and records each budget it was asked for.
type truncatingModel struct {
	first, second string
	budgets       []int
	calls         int
	// stopFirst makes the first answer a complete one, so a test can check that an
	// answer which is not truncated is not retried.
	stopFirst bool
}

func (m *truncatingModel) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	m.budgets = append(m.budgets, req.MaxTokens)
	m.calls++
	if m.calls == 1 {
		reason := "length"
		if m.stopFirst {
			reason = "stop"
		}
		return model.GenerateResponse{
			Text: m.first, FinishReason: reason, Provider: "fake", Model: "fake",
			Usage: model.Usage{ReasoningTokens: req.MaxTokens},
		}, nil
	}
	return model.GenerateResponse{Text: m.second, FinishReason: "stop", Provider: "fake", Model: "fake"}, nil
}

func (m *truncatingModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

// TestWrite_retriesWhenTheReportIsCutOff checks the writer survives a truncated JSON object.
//
// Measured on a five-question run: two reports were lost to "unexpected end of JSON input",
// and the failure retried into the same wall because the retry re-sent the same budget. The
// report is the largest thing any call produces, so the ceiling — not the judgement — is
// the limit, exactly as in the shortlist stage.
func TestWrite_retriesWhenTheReportIsCutOff(t *testing.T) {
	rows := []store.EvidenceRow{
		{ChunkID: 11, Title: "River Notes", SourceName: "Example Gazette", Quote: "It named a relation."},
	}
	good := `{"summary":"It narrowed [11].","sections":[{"sub_question_id":"q1","title":"Early",` +
		`"paragraphs":["A relation [11]."],"evidence":[[11]]}],"synthesis":null,` +
		`"contradictions":[],"open_questions":[]}`
	// The first answer stops mid-object, which is what a cut completion looks like.
	fake := &truncatingModel{first: good[:len(good)/2], second: good}

	rep, err := Write(context.Background(), store.ResearchJob{
		ID: uuidMust(t), Question: "q", Method: "literature-review",
	}, samplePlan(), 1, WriteDeps{
		Model: fake, Loader: prompts.Loader{}, Store: &reportMem{rows: rows},
	})
	if err != nil {
		t.Fatalf("a truncated report was not retried: %v", err)
	}
	if fake.calls != 2 {
		t.Fatalf("calls = %d, want the writer to ask exactly once more", fake.calls)
	}
	if fake.budgets[1] <= fake.budgets[0] {
		t.Fatalf("the retry asked for %d tokens, not more than the %d that was cut off",
			fake.budgets[1], fake.budgets[0])
	}
	if !strings.Contains(rep.Markdown(), "A relation [1].") {
		t.Fatalf("the retried report did not survive:\n%s", rep.Markdown())
	}
}

// TestWrite_doesNotRetryAnUnparseableAnswerForever stops the retry becoming a loop. An
// answer that is not truncated — a refusal, or prose instead of an object — is a
// deterministic failure, and the engine's attempt budget is what should see it.
func TestWrite_doesNotRetryAnUnparseableAnswerForever(t *testing.T) {
	rows := []store.EvidenceRow{
		{ChunkID: 11, Title: "River Notes", SourceName: "Example Gazette", Quote: "It named a relation."},
	}
	fake := &truncatingModel{first: "I cannot help with that.", second: "still not json", stopFirst: true}

	if _, err := Write(context.Background(), store.ResearchJob{
		ID: uuidMust(t), Question: "q", Method: "literature-review",
	}, samplePlan(), 1, WriteDeps{
		Model: fake, Loader: prompts.Loader{}, Store: &reportMem{rows: rows},
	}); err == nil {
		t.Fatal("an answer with no report object was accepted")
	}
	if fake.calls != 1 {
		t.Fatalf("calls = %d, want no retry for an answer that was not truncated", fake.calls)
	}
}
