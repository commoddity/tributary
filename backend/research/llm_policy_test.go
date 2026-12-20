package research

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
)

func TestQueryRewriteIsExtractiveAndDeterministic(t *testing.T) {
	fake := &scriptModel{texts: []string{`{"queries": ["river flood"], "rationale": "one line"}`}}
	queries, _, err := regenerateQueries(context.Background(), fake, prompts.Loader{}, "how rivers flood")
	if err != nil {
		t.Fatal(err)
	}
	if len(queries) != 1 {
		t.Fatalf("queries = %v", queries)
	}
	if !fake.lastNoThinking {
		t.Fatal("query rewrite must disable thinking")
	}
	if fake.lastTemp == nil || *fake.lastTemp != 0 {
		t.Fatalf("query rewrite temperature = %v, want 0", fake.lastTemp)
	}
}

func TestSimpleJudgeIsExtractiveAndDeterministic(t *testing.T) {
	fake := &scriptModel{texts: []string{`{"keep": [{"chunk_id": 11, "score": 0.9}]}`}}
	svc := &Service{Model: fake, Loader: prompts.Loader{}}
	job := store.ResearchJob{Question: "q", Method: simpleRetrievalMethod}
	if _, err := svc.judgeSimpleCandidates(context.Background(), job, []simpleCandidate{{ChunkID: 11, Title: "River"}}); err != nil {
		t.Fatal(err)
	}
	if !fake.lastNoThinking {
		t.Fatal("simple judge must disable thinking")
	}
	if fake.lastTemp == nil || *fake.lastTemp != 0 {
		t.Fatalf("simple judge temperature = %v, want 0", fake.lastTemp)
	}
	if fake.lastReasoning != model.ReasoningEffortLow {
		t.Fatalf("simple judge reasoning = %q, want low", fake.lastReasoning)
	}
}

func TestSimpleWriterRunsAtLowReasoningAndZeroTemperature(t *testing.T) {
	rows := []store.EvidenceRow{
		{ChunkID: 11, DocumentID: 7, Title: "River Notes", SourceName: "Example", Quote: "The river rose."},
	}
	fake := &scriptModel{texts: []string{`{"summary":"The river rose [11].","paragraphs":["The river rose [11]."],"evidence":[[11]]}`}}
	svc := &Service{Model: fake, Loader: prompts.Loader{}}
	job := store.ResearchJob{Question: "q", Method: simpleRetrievalMethod}
	if _, err := svc.writeSimpleAnswer(context.Background(), job, simpleRowsFrom(rows), rows); err != nil {
		t.Fatal(err)
	}
	if fake.lastReasoning != model.ReasoningEffortLow {
		t.Fatalf("simple writer reasoning = %q, want low", fake.lastReasoning)
	}
	if fake.lastTemp == nil || *fake.lastTemp != 0 {
		t.Fatalf("simple writer temperature = %v, want 0", fake.lastTemp)
	}
}

func simpleRowsFrom(rows []store.EvidenceRow) []simpleCandidate {
	out := make([]simpleCandidate, 0, len(rows))
	for _, row := range rows {
		out = append(out, simpleCandidate{
			ChunkID: row.ChunkID, DocumentID: row.DocumentID, Title: row.Title,
			SourceName: row.SourceName, Quote: row.Quote,
		})
	}
	return out
}

func TestDebugBundleRecordsCallPolicy(t *testing.T) {
	knobs := DefaultPolicies()
	if !knobs.QueryRewrite.NoThinking || !knobs.Shortlist.NoThinking || !knobs.SimpleJudge.NoThinking {
		t.Fatalf("extractive calls must record NoThinking: %+v", knobs)
	}
	if knobs.Writer.NoThinking || knobs.Plan.NoThinking || knobs.Read.NoThinking {
		t.Fatalf("writing and planning calls must keep thinking on: %+v", knobs)
	}
	raw, err := json.Marshal(knobs)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if _, ok := decoded["query_rewrite"]["no_thinking"]; !ok {
		t.Fatalf("policy did not serialize no_thinking: %s", raw)
	}
}
