package research

import (
	"context"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
)

func TestHarvestRecordsThinSubQuestion(t *testing.T) {
	retriever := &fakeRetriever{hits: suffHits()}
	model := &scriptModel{texts: []string{
		`[7]`,
		`{"kept":[{"chunk_id":7,"quote":"The river rises in spring.","note":"one passage"}],"sufficient":false,"reason":"one passage"}`,
	}}
	mem := newEvidenceMem()
	deps := HarvestDeps{
		Retriever: retriever, Model: model, Loader: prompts.Loader{}, Store: mem,
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	}
	result, err := Harvest(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q"}, oneSubQuestionPlan(), deps)
	if err != nil {
		t.Fatalf("Harvest: %v", err)
	}
	if len(result.Thin) != 1 || result.Thin[0] != "q1" {
		t.Fatalf("thin = %v, want [q1]", result.Thin)
	}
	if result.Reasons["q1"] != reasonThin {
		t.Fatalf("reasons = %v, want q1 thin", result.Reasons)
	}
	if len(result.Answered) != 1 || result.Answered[0] != "q1" {
		t.Fatalf("answered = %v, want q1 still answered with one quote", result.Answered)
	}
}

func TestHarvestResumeStillSkipsFinished(t *testing.T) {
	retriever := &fakeRetriever{hits: suffHits()}
	mem := newEvidenceMem()
	mem.finished = map[string]string{"q1": subQuestionSignature(samplePlan().SubQuestions[0]), "q2": subQuestionSignature(samplePlan().SubQuestions[1])}
	model := &scriptModel{repeat: "[]"}
	result, err := Harvest(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q"}, samplePlan(), HarvestDeps{
		Retriever: retriever, Model: model, Loader: prompts.Loader{}, Store: mem,
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	})
	if err != nil {
		t.Fatalf("Harvest: %v", err)
	}
	if retriever.calls != 1 {
		t.Fatalf("searched %d times, want only the unfinished sub-question", retriever.calls)
	}
	if len(result.Answered) != 2 {
		t.Fatalf("answered = %v, want the two resumed sub-questions", result.Answered)
	}
}
