package research

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

func TestThinSubQuestionReachesTheWriter(t *testing.T) {
	rows := []store.EvidenceRow{
		{ChunkID: 11, DocumentID: 42, Title: "River Notes", SourceName: "Example", Quote: "The river rises in spring.", Kind: "article"},
	}
	fake := &scriptModel{repeat: `{"summary":"s","sections":[{"sub_question_id":"q1","title":"Early","paragraphs":["The river rises [11]."],"evidence":[[11]]}],"synthesis":null,"contradictions":[],"open_questions":[]}`, keepAllPrompts: true}
	_, err := Write(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q", Method: "literature-review"}, oneSubQuestionPlan(), 1, WriteDeps{
		Model: fake, Loader: prompts.Loader{}, Store: &reportMem{rows: rows},
		Thin: []string{"How is the term introduced?"},
	})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if len(fake.allPrompts) == 0 {
		t.Fatal("the writer was not called")
	}
	if !strings.Contains(fake.allPrompts[0], "thin evidence") || !strings.Contains(fake.allPrompts[0], "How is the term introduced?") {
		t.Fatalf("the writer prompt did not carry the thin sub-question:\n%s", fake.allPrompts[0])
	}
}

func TestServiceThinNamesCarriesThinIDsAsText(t *testing.T) {
	svc := &Service{}
	jobID := uuid.New()
	plan := samplePlan()
	svc.lastThinJob = jobID
	svc.lastThin = []string{"q1"}
	got := svc.thinNames(jobID, plan)
	if len(got) != 1 || got[0] != plan.SubQuestions[0].Text {
		t.Fatalf("thin names = %v, want the sub-question text", got)
	}
	if svc.thinNames(uuid.New(), plan) != nil {
		t.Fatal("thin names leaked to another job")
	}
}

var _ = json.Marshal
var _ report.Report
