package research

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/search"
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

func TestPlannerIsExtractiveAndDeterministic(t *testing.T) {
	good, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	fake := &scriptModel{texts: []string{string(good)}}
	if _, err := DraftPlan(context.Background(), fake, prompts.Loader{}, search.Facets{},
		"How did the term change?", "literature-review", []string{"literature-review"}, nil, nil); err != nil {
		t.Fatal(err)
	}
	if !fake.lastNoThinking {
		t.Fatal("the plan draft must disable thinking")
	}
	if fake.lastTemp == nil || *fake.lastTemp != 0 {
		t.Fatalf("plan draft temperature = %v, want 0", fake.lastTemp)
	}
	reviseFake := &scriptModel{repeat: string(good)}
	if _, err := RevisePlan(context.Background(), reviseFake, prompts.Loader{}, samplePlan(), "tighten it", []string{"literature-review"}); err != nil {
		t.Fatal(err)
	}
	if !reviseFake.lastNoThinking {
		t.Fatal("the plan revision must disable thinking")
	}
	if reviseFake.lastTemp == nil || *reviseFake.lastTemp != 0 {
		t.Fatalf("plan revision temperature = %v, want 0", reviseFake.lastTemp)
	}
}

func TestDebugBundleRecordsCallPolicy(t *testing.T) {
	knobs := DefaultPolicies()
	if !knobs.QueryRewrite.NoThinking || !knobs.Shortlist.NoThinking || !knobs.SimpleJudge.NoThinking || !knobs.Plan.NoThinking {
		t.Fatalf("extractive calls must record NoThinking: %+v", knobs)
	}
	if knobs.Writer.NoThinking || knobs.Read.NoThinking {
		t.Fatalf("writing and reading calls must keep thinking on: %+v", knobs)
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

func TestWriterThinkingIsOverridableAtTheCallSite(t *testing.T) {
	rows := []store.EvidenceRow{{ChunkID: 9001, Title: "River Notes", SourceName: "Example", Quote: "The river rose."}}
	draft := `{"summary":"s","sections":[{"sub_question_id":"q1","title":"Early","paragraphs":["The river rose [9001]."],"evidence":[[9001]]}],"synthesis":null,"contradictions":[],"open_questions":[]}`
	for _, tt := range []struct {
		name       string
		noThinking bool
	}{
		{name: "thinking on by default", noThinking: false},
		{name: "thinking off override", noThinking: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fake := &scriptModel{repeat: draft}
			_, err := Write(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q", Method: "literature-review"}, samplePlan(), 1, WriteDeps{
				Model: fake, Loader: prompts.Loader{}, Store: &reportMem{rows: rows}, WriterNoThinking: tt.noThinking,
			})
			if err != nil {
				t.Fatal(err)
			}
			if fake.lastNoThinking != tt.noThinking {
				t.Fatalf("writer NoThinking = %v, want %v", fake.lastNoThinking, tt.noThinking)
			}
		})
	}
}

func TestReviewerThinkingIsOverridableAtTheCallSite(t *testing.T) {
	rep := report.Report{Question: "q", Sections: []report.Section{{Title: "One", Blocks: []report.Block{{Text: "It slipped [1].", Footnotes: []int{1}}}}}}
	for _, tt := range []struct {
		name       string
		noThinking bool
	}{
		{name: "thinking on by default", noThinking: false},
		{name: "thinking off override", noThinking: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fake := &scriptModel{repeat: `{"unsupported":[],"gaps":[]}`}
			_, err := Review(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q"}, samplePlan(), rep, WriteDeps{
				Model: fake, Loader: prompts.Loader{}, ReviewerNoThinking: tt.noThinking,
			})
			if err != nil {
				t.Fatal(err)
			}
			if fake.lastNoThinking != tt.noThinking {
				t.Fatalf("reviewer NoThinking = %v, want %v", fake.lastNoThinking, tt.noThinking)
			}
		})
	}
}

func TestPoliciesForRecordsWriterAndReviewerToggles(t *testing.T) {
	p := policiesFor(WriteDeps{WriterNoThinking: true, ReviewerNoThinking: false})
	if !p.Writer.NoThinking || p.Reviewer.NoThinking {
		t.Fatalf("policies = %+v, want writer off and reviewer on", p)
	}
}
