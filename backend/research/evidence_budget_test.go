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

const expandedOverClip = "The long argument opens with its first premise, continues through the record's middle pages, " +
	"and only closes after the qualification the writer needs to carry, " +
	"which is repeated here to pass the old two-thousand-character clip: " +
	"the argument continues, the argument continues, the argument continues, the argument continues, the argument continues, " +
	"the argument continues, the argument continues, the argument continues, the argument continues, the argument continues, " +
	"the argument continues, the argument continues, the argument continues, the argument continues, the argument continues, " +
	"the argument continues, the argument continues, the argument continues, the argument continues, the argument continues, " +
	"the argument continues, the argument continues, the argument continues, the argument continues, the argument continues, " +
	"the argument continues, the argument continues, the argument continues, the argument continues, the argument continues, " +
	"the argument continues, the argument continues, the argument continues, the argument continues, the argument closes here."

func longExpandedPassage() string {
	return expandedOverClip + " " + expandedOverClip + " " + expandedOverClip
}

func TestWriterPromptKeepsAnExpandedPassageOver2000Chars(t *testing.T) {
	long := longExpandedPassage()
	if len(long) <= 2000 {
		t.Fatalf("test fixture is %d chars, want over the old 2000-char clip", len(long))
	}
	m := &requestModel{text: `{"summary":"s","sections":[],"synthesis":null,"contradictions":[],"open_questions":[]}`}
	plan := samplePlan()
	plan.SubQuestions = []SubQuestion{{ID: "q1", Text: "q"}}
	if _, err := Write(context.Background(), store.ResearchJob{
		ID: uuid.New(), Question: "q", Method: "literature-review",
	}, plan, 1, WriteDeps{
		Model: m, Loader: prompts.Loader{}, Store: &reportMem{rows: []store.EvidenceRow{{
			ChunkID: 11, Title: "A Work", SourceName: "A Source", Quote: "short harvest quote",
		}}},
		PassageText: func(context.Context, int64) (string, bool) { return long, true },
	}); err != nil {
		t.Fatal(err)
	}
	prompt := m.req.Messages[0].Content
	t.Logf("assembled writer evidence prompt grew to %d chars for one %d-char passage", len(prompt), len(long))
	if !strings.Contains(prompt, long) {
		t.Fatal("the writer's prompt does not carry the full expanded passage")
	}
	if strings.Contains(prompt, "(clipped)") {
		t.Fatal("the writer's prompt still clips the passage")
	}
}

func TestReviewPromptKeepsAnExpandedPassageOver2000Chars(t *testing.T) {
	long := longExpandedPassage()
	m := &requestModel{text: `{"unsupported":[],"gaps":[]}`}
	rep := report.Report{Question: "q"}
	job := store.ResearchJob{ID: uuid.New(), Question: "q"}
	deps := WriteDeps{
		Model: m, Loader: prompts.Loader{},
		Store: &reviewStore{rep: rep, rows: []store.EvidenceRow{{
			ChunkID: 11, Title: "A Work", SourceName: "A Source", Quote: "short harvest quote",
		}}},
		PassageText: func(context.Context, int64) (string, bool) { return long, true },
	}
	if _, err := Review(context.Background(), job, Plan{SubQuestions: []SubQuestion{{ID: "q1", Text: "q"}}}, rep, deps); err != nil {
		t.Fatalf("Review: %v", err)
	}
	prompt := m.req.Messages[0].Content
	if !strings.Contains(prompt, long) {
		t.Fatal("the reviewer's prompt does not carry the full expanded passage")
	}
	if strings.Contains(prompt, "(clipped)") {
		t.Fatal("the reviewer's prompt still clips the passage")
	}
}

func TestStoredCitationQuoteIsTheUnclippedPassage(t *testing.T) {
	long := longExpandedPassage()
	reply := `{"summary":"Value is the product of labour [11].","sections":[{"sub_question_id":"q1","title":"A","paragraphs":["Value is the product of labour [11]."],"evidence":[[11]]}],"relations":[{"from":"c1","to":"c2","predicate":"presupposes","status":"confirmed","evidence":[11],"note":"stated"}],"open_questions":[]}`
	plan := samplePlan()
	plan.SubQuestions = []SubQuestion{{ID: "q1", Text: "q"}}
	rep, err := Write(context.Background(), store.ResearchJob{
		ID: uuid.New(), Question: "q", Method: "literature-review",
	}, plan, 1, WriteDeps{
		Model: &requestModel{text: reply}, Loader: prompts.Loader{},
		Store: &reportMem{rows: []store.EvidenceRow{{
			ChunkID: 11, Title: "A Work", SourceName: "A Source", Quote: "short harvest quote",
		}}},
		PassageText: func(context.Context, int64) (string, bool) { return long, true },
	})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if len(rep.Sources) != 1 || rep.Sources[0].ChunkID != 11 {
		t.Fatalf("sources = %+v, want chunk 11", rep.Sources)
	}
	if rep.Sources[0].Quote != long {
		t.Fatalf("stored citation quote length = %d, want the unclipped %d-char passage", len(rep.Sources[0].Quote), len(long))
	}
}

func TestEvidenceBlockOverCeilingFailsWithEvidenceOverBudget(t *testing.T) {
	if evidenceTokenCeiling != 1_000_000 {
		t.Fatalf("evidenceTokenCeiling = %d, want 1000000", evidenceTokenCeiling)
	}
	rows := []store.EvidenceRow{{ChunkID: 11, Title: "A Work", SourceName: "A Source", Quote: "short"}}
	long := longExpandedPassage()
	_, err := evidenceBlockWithCeiling(context.Background(), rows, WriteDeps{
		PassageText: func(context.Context, int64) (string, bool) { return long, true },
	}, 5)
	if err == nil || !strings.Contains(err.Error(), "evidence_over_budget") {
		t.Fatalf("err = %v, want evidence_over_budget", err)
	}
	if code := FailureCode(err.Error()); code != "evidence_over_budget" {
		t.Fatalf("FailureCode = %q, want evidence_over_budget", code)
	}
	if sentence := FailureSentence("literature-review", err.Error()); strings.Contains(strings.ToLower(sentence), "plan was rejected") {
		t.Fatalf("the evidence ceiling surfaced as a plan rejection sentence: %q", sentence)
	}
}

func TestFailureCodeEvidenceOverBudget(t *testing.T) {
	reason := "evidence_over_budget: assembled evidence is 1001 tokens, ceiling is 1000"
	if code := FailureCode(reason); code != "evidence_over_budget" {
		t.Fatalf("FailureCode = %q, want evidence_over_budget", code)
	}
	sentence := FailureSentence("literature-review", reason)
	if !strings.Contains(strings.ToLower(sentence), "narrow") || strings.Contains(strings.ToLower(sentence), "plan was rejected") {
		t.Fatalf("FailureSentence = %q, want narrow-the-question guidance without plan rejection", sentence)
	}
}

func TestWriteStepRecordsEvidenceSizes(t *testing.T) {
	sink, trace := newTraceSink()
	reply := `{"summary":"s","sections":[],"synthesis":null,"contradictions":[],"open_questions":[]}`
	svc := &Service{
		Writer: WriteDeps{
			Model:  &capturingModel{reply: reply},
			Loader: prompts.Loader{},
			Store:  &reportMem{rows: []store.EvidenceRow{{ChunkID: 11, Title: "A Work", SourceName: "A Source", Quote: "A passage long enough to count."}}},
		},
		Trace: trace,
	}
	planBytes, _ := json.Marshal(samplePlan())
	job := store.ResearchJob{ID: uuid.New(), Question: "q", BudgetUSD: 1, Method: "literature-review", Plan: planBytes}
	if _, err := svc.writeStep(context.Background(), job); err != nil {
		t.Fatalf("writeStep: %v", err)
	}
	record, ok := sink.first("evidence")
	if !ok {
		t.Fatalf("trace = %v, want an evidence row", sink.kinds())
	}
	payload := tracePayloadOf(t, record)
	tokens, _ := payload["tokens"].(float64)
	if tokens <= 0 {
		t.Fatalf("trace evidence tokens = %v, want a positive assembled token count", payload["tokens"])
	}
	rows, _ := payload["rows"].([]any)
	if len(rows) != 1 {
		t.Fatalf("trace evidence rows = %v, want one row size", payload["rows"])
	}
	first, _ := rows[0].(map[string]any)
	if first["chunk_id"] != float64(11) {
		t.Fatalf("trace row chunk_id = %v, want 11", first["chunk_id"])
	}
}
