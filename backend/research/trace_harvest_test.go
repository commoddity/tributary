package research

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

type traceSink struct {
	events []TraceRecord
	jobIDs []uuid.UUID
}

func newTraceSink() (*traceSink, TraceFunc) {
	sink := &traceSink{}
	return sink, func(_ context.Context, jobID uuid.UUID, r TraceRecord) error {
		sink.events = append(sink.events, r)
		sink.jobIDs = append(sink.jobIDs, jobID)
		return nil
	}
}

func (s *traceSink) kinds() []string {
	out := make([]string, 0, len(s.events))
	for _, e := range s.events {
		out = append(out, e.Stage+":"+e.Kind)
	}
	return out
}

func (s *traceSink) first(kind string) (TraceRecord, bool) {
	for _, e := range s.events {
		if e.Kind == kind {
			return e, true
		}
	}
	return TraceRecord{}, false
}

func tracePayloadOf(t *testing.T, r TraceRecord) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(r.Payload, &out); err != nil {
		t.Fatalf("payload: %v (%s)", err, r.Payload)
	}
	return out
}

func oneQuestionPlan() Plan {
	plan := samplePlan()
	plan.SubQuestions = plan.SubQuestions[:1]
	return plan
}

func TestHarvestTracesTheWindowAndTheShortlist(t *testing.T) {
	retriever := &fakeRetriever{hits: []search.Hit{
		{ChunkIDs: []int64{7}, DocumentID: 1, Title: "River Notes", SectionPath: []string{"Spring"}, Score: 0.9, Passage: "The river rises in spring."},
		{ChunkIDs: []int64{8}, DocumentID: 2, Title: "Other", Passage: "Unrelated."},
	}}
	fake := &scriptModel{texts: []string{`[7]`, `[{"chunk_id":7,"quote":"rises in spring","note":"seasonal"}]`}}
	sink, trace := newTraceSink()
	job := store.ResearchJob{ID: uuidMust(t), Question: "q"}
	deps := HarvestDeps{
		Retriever: retriever, Model: fake, Loader: prompts.Loader{}, Store: newEvidenceMem(),
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1}, Trace: trace,
	}

	if _, err := Harvest(context.Background(), job, oneQuestionPlan(), deps); err != nil {
		t.Fatalf("Harvest: %v", err)
	}
	got := sink.kinds()
	want := []string{"harvesting:query", "harvesting:candidates", "harvesting:shortlist", "harvesting:read", "harvesting:sufficiency"}
	if len(got) != len(want) {
		t.Fatalf("recorded %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("recorded %v, want %v", got, want)
		}
	}
	for _, id := range sink.jobIDs {
		if id != job.ID {
			t.Fatalf("event recorded against %s, want %s", id, job.ID)
		}
	}

	query, _ := sink.first("query")
	if p := tracePayloadOf(t, query); p["query"] == "" || query.Turn != 1 {
		t.Fatalf("query record = %+v payload %+v", query, p)
	}
	candidates, _ := sink.first("candidates")
	shown, _ := tracePayloadOf(t, candidates)["shown"].([]any)
	if len(shown) != 2 {
		t.Fatalf("the window did not record both candidates: %+v", tracePayloadOf(t, candidates))
	}
	first, _ := shown[0].(map[string]any)
	if first["chunk_id"] != float64(7) || first["title"] != "River Notes" {
		t.Fatalf("first candidate = %+v", first)
	}
	shortlist, _ := sink.first("shortlist")
	answer, _ := tracePayloadOf(t, shortlist)["answer"].(string)
	if answer != `[7]` {
		t.Fatalf("shortlist answer = %q", answer)
	}
	read, _ := sink.first("read")
	p := tracePayloadOf(t, read)
	if p["answer"] == "" || p["parse_error"] != false {
		t.Fatalf("read record = %+v", p)
	}
}

func TestHarvestTracesNothingWhenTheSinkIsNil(t *testing.T) {
	retriever := &fakeRetriever{hits: []search.Hit{{ChunkIDs: []int64{7}, Passage: "The river rises."}}}
	fake := &scriptModel{repeat: "[]"}
	_, err := Harvest(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q"}, oneQuestionPlan(), HarvestDeps{
		Retriever: retriever, Model: fake, Loader: prompts.Loader{}, Store: newEvidenceMem(),
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	})
	if err != nil {
		t.Fatalf("a nil trace broke the harvest: %v", err)
	}
	if retriever.calls == 0 {
		t.Fatal("the harvest did not run")
	}
}
