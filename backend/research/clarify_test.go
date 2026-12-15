package research

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/usage"
)

type clarifyStore struct {
	job    store.ResearchJob
	rep    report.Report
	conv   uuid.UUID
	saved  []store.AssistantSave
	chunks map[int64]string
	err    error
}

func (c *clarifyStore) GetResearchJob(context.Context, uuid.UUID) (store.ResearchJob, error) {
	return c.job, c.err
}

func (c *clarifyStore) LatestReport(context.Context, uuid.UUID) (report.Report, error) {
	return c.rep, c.err
}

func (c *clarifyStore) ResearchJobConversation(context.Context, uuid.UUID) (uuid.UUID, bool) {
	return c.conv, true
}

func (c *clarifyStore) BeginChatTurn(context.Context, string, *uuid.UUID, string) (store.ChatTurn, error) {
	return store.ChatTurn{ConversationID: c.conv, UserMessageID: uuid.New(), AssistantMessageID: uuid.New()}, c.err
}

func (c *clarifyStore) SaveAssistantMessage(_ context.Context, in store.AssistantSave) error {
	c.saved = append(c.saved, in)
	return nil
}

func (c *clarifyStore) HighestCitationNumber(context.Context, uuid.UUID) (int, error) {
	return 0, nil
}

func clarifyEngine(t *testing.T, answer string, chunks map[int64]string) *clarify.Engine {
	t.Helper()
	fake := &search.FakeRetriever{
		SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{}}, nil
		},
		ExpandFn: func(_ context.Context, id int64) (reading.Unit, error) {
			return reading.Unit{ChunkID: id, Text: chunks[id]}, nil
		},
	}
	rec := &model.MemRecorder{}
	chain := &model.Chain{
		Chat:     []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{{Text: answer, Provider: "prov", Model: "mod"}}, rec)}}},
		Recorder: usage.ChainRecorder{},
	}
	return clarify.NewEngine(fake, chain, slog.New(slog.DiscardHandler), 12)
}

func TestClarifyRecordsWhatItSupplied(t *testing.T) {
	job := store.ResearchJob{ID: uuid.New(), Question: "what happened", State: string(Done)}
	chunks := map[int64]string{}
	var sources []report.Source
	for i := int64(1); i <= 30; i++ {
		chunks[i] = strings.Repeat("alpha bravo charlie delta echo foxtrot ", 300)
		sources = append(sources, report.Source{ChunkID: i, DocumentID: 1, Title: "A Work"})
	}
	st := &clarifyStore{
		job: job, conv: uuid.New(), chunks: chunks,
		rep: report.Report{Sources: sources},
	}
	engine := clarifyEngine(t, `Answer [1] "alpha bravo".`, chunks)
	engine.Budget = reading.Budget{Tokens: 4_000, MinPassages: 3}

	var traces []TraceRecord
	c := CorpusClarifier{
		Store: st, Engine: engine, Prompts: prompts.Loader{},
		Trace: func(_ context.Context, _ uuid.UUID, r TraceRecord) error {
			traces = append(traces, r)
			return nil
		},
	}
	if err := c.Clarify(t.Context(), "dev", job.ID, "what does alpha say", func(clarify.Event) error { return nil }); err != nil {
		t.Fatalf("Clarify: %v", err)
	}
	if len(traces) != 1 {
		t.Fatalf("trace rows = %d, want one clarify record", len(traces))
	}
	got := traces[0]
	if got.Stage != "clarify" || got.Kind != "clarify" {
		t.Fatalf("trace = %+v, want a clarify stage", got)
	}
	var payload struct {
		Candidates int    `json:"candidates"`
		Supplied   int    `json:"supplied"`
		Omitted    int    `json:"omitted"`
		PromptVer  string `json:"prompt_version"`
	}
	if err := json.Unmarshal(got.Payload, &payload); err != nil {
		t.Fatalf("payload: %v (%s)", err, got.Payload)
	}
	if payload.Candidates != len(sources) {
		t.Fatalf("candidates = %d, want the %d cited sources", payload.Candidates, len(sources))
	}
	if payload.Supplied == 0 || payload.Supplied >= payload.Candidates {
		t.Fatalf("supplied = %d of %d; the budget must cut the set and say so", payload.Supplied, payload.Candidates)
	}
	if payload.Omitted == 0 {
		t.Fatal("omitted = 0, so a reduced set reads as a whole one")
	}
	if payload.PromptVer == "" {
		t.Fatal("no prompt version, so a bundle cannot say which instruction produced the answer")
	}
}
