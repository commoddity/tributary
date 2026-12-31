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

func TestAssemblePrompt_countsGatheredPassages(t *testing.T) {
	job := store.ResearchJob{ID: uuid.New(), Question: "what happened", State: string(Done)}
	long := strings.Repeat("alpha bravo charlie delta echo foxtrot ", 1000)
	chunks := map[int64]string{10: long}
	rep := report.Report{Sources: []report.Source{{ChunkID: 10, DocumentID: 1, Title: "A Work"}}}
	st := &clarifyStore{job: job, conv: uuid.New(), chunks: chunks, rep: rep}
	engine := clarifyEngine(t, `Answer [1] "alpha bravo".`, chunks)
	c := CorpusClarifier{Store: st, Engine: engine, Prompts: prompts.Loader{}}
	got, err := c.AssemblePrompt(t.Context(), "dev", job.ID, "what does alpha say")
	if err != nil {
		t.Fatalf("AssemblePrompt: %v", err)
	}
	if got <= len(long) {
		t.Fatalf("AssemblePrompt = %d bytes, want at least the passage length %d", got, len(long))
	}
	if len(st.saved) != 0 {
		t.Fatalf("AssemblePrompt saved %d turns, want none", len(st.saved))
	}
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
	eng := clarify.NewEngine(fake, chain, slog.New(slog.DiscardHandler), 12)
	eng.ChunkTexts = func(_ context.Context, ids []int64) (map[int64]string, error) {
		out := make(map[int64]string, len(ids))
		for _, id := range ids {
			if text, ok := chunks[id]; ok {
				out[id] = text
			}
		}
		return out, nil
	}
	return eng
}

func TestReducedAnswerEndsWithALimitLine(t *testing.T) {
	tests := []struct {
		name     string
		budget   reading.Budget
		wantLine bool
	}{
		{name: "a reduced set says so", budget: reading.Budget{Tokens: 4_000}, wantLine: true},
		{name: "a full set says nothing", budget: reading.Budget{Tokens: 1_000_000}, wantLine: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job := store.ResearchJob{ID: uuid.New(), State: string(Done)}
			chunks := map[int64]string{}
			var sources []report.Source
			for i := int64(1); i <= 30; i++ {
				chunks[i] = strings.Repeat("alpha bravo charlie delta echo foxtrot ", 300)
				sources = append(sources, report.Source{ChunkID: i, DocumentID: 1, Title: "A Work"})
			}
			st := &clarifyStore{job: job, conv: uuid.New(), chunks: chunks, rep: report.Report{Sources: sources}}
			engine := clarifyEngine(t, `Answer [1] "alpha bravo".`, chunks)
			engine.Budget = tt.budget

			var streamed strings.Builder
			c := CorpusClarifier{Store: st, Engine: engine, Prompts: prompts.Loader{}}
			if err := c.Clarify(t.Context(), "dev", job.ID, "what does alpha say", func(ev clarify.Event) error {
				if ev.Type == clarify.EventToken {
					streamed.WriteString(ev.Text)
				}
				return nil
			}); err != nil {
				t.Fatalf("Clarify: %v", err)
			}
			if len(st.saved) != 1 {
				t.Fatalf("stored %d turns, want one", len(st.saved))
			}
			stored := st.saved[0].Content
			line := lastNonEmptyLine(stored)
			if !tt.wantLine {
				if strings.HasPrefix(line, "Limit: ") && strings.Contains(line, "cited passages") {
					t.Fatalf("a full selection stored a reduced-set line: %q", line)
				}
				return
			}
			if !strings.HasPrefix(line, "Limit: ") {
				t.Fatalf("stored content does not end with a Limit line: %q", stored)
			}
			if !strings.Contains(line, "of the report's 30 cited passages") {
				t.Fatalf("the line does not name what it read of what: %q", line)
			}
			if strings.Contains(line, "[") {
				t.Fatalf("the line carries a citation marker, which verify would drop: %q", line)
			}
			if streamed.String() != stored {
				t.Fatalf("the live answer and the stored one differ:\nlive: %q\nstored: %q", streamed.String(), stored)
			}
		})
	}
}

func lastNonEmptyLine(content string) string {
	lines := strings.Split(strings.TrimRight(content, "\n"), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) != "" {
			return strings.TrimSpace(lines[i])
		}
	}
	return ""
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
		Unit       string `json:"unit"`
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
	if payload.Unit != string(clarify.SelectionUnitSection) {
		t.Fatalf("unit = %q, want %q: a record follow-up reads the parent section by default",
			payload.Unit, clarify.SelectionUnitSection)
	}
	if payload.PromptVer == "" {
		t.Fatal("no prompt version, so a bundle cannot say which instruction produced the answer")
	}
}

func TestAReducedFollowUpEndsWithTheLimitLine(t *testing.T) {
	const cited = 60
	chunks := map[int64]string{}
	sources := make([]report.Source, 0, cited)
	for i := int64(1); i <= cited; i++ {
		chunks[i] = strings.Repeat("alpha bravo charlie delta echo foxtrot ", 900)
		sources = append(sources, report.Source{ChunkID: i, DocumentID: 1, Title: "A Work"})
	}
	job := store.ResearchJob{ID: uuid.New(), Question: "what happened", State: string(Done)}
	st := &clarifyStore{
		job: job, conv: uuid.New(), chunks: chunks,
		rep: report.Report{Sources: sources},
	}
	engine := clarifyEngine(t, `Answer [1] "alpha bravo".`, chunks)
	engine.Budget = reading.Budget{Tokens: 16_000, MinPassages: 3}

	var saved []store.AssistantSave
	st.saved = nil
	c := CorpusClarifier{
		Store: st, Engine: engine, Prompts: prompts.Loader{},
		Trace: func(context.Context, uuid.UUID, TraceRecord) error { return nil },
	}
	if err := c.Clarify(t.Context(), "dev", job.ID, "what does alpha say", func(clarify.Event) error { return nil }); err != nil {
		t.Fatalf("Clarify: %v", err)
	}
	saved = st.saved
	if len(saved) == 0 {
		t.Fatal("no answer was saved")
	}
	content := saved[len(saved)-1].Content
	if !strings.Contains(content, "Limit: this answer read") {
		t.Fatalf("a reduced answer does not name its omission, so an absence reads as a finding:\n%s", tail(content))
	}
	if !strings.Contains(content, "of the report's 60 cited passages") {
		t.Fatalf("the line does not name the cited count:\n%s", tail(content))
	}
}

func tail(s string) string {
	if len(s) <= 400 {
		return s
	}
	return "…" + s[len(s)-400:]
}
