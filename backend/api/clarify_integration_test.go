//go:build integration

package api_test

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/embed"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/research"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/server"
)

// TestClarificationPersistence is the reload contract against the real store: the
// citation a reader sees live is the row a refresh returns, and the answer lands in the
// report's own thread rather than a new one.
func TestClarificationPersistence(t *testing.T) {
	st, provider := openAPISearchDB(t)
	ingestAPIFiles(t, st, provider, []string{"articles/pg-21040-pigeons.json"})

	ctx := t.Context()
	widenUsage(t, st)
	// The dev token's subject is "dev", and a clarification writes into the report's
	// thread, so the thread must belong to that subject. Cleanup names the two rows it
	// created rather than the subject, since other tests use it too.
	owner := "dev"

	job, err := st.CreateResearchJob(ctx, owner, "what does alpha mean", "literature-review", uuid.Nil, nil, 0.1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	conv, err := st.StartResearchThread(ctx, owner, "what does alpha mean")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.LinkResearchJob(ctx, job.ID, conv); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cctx := context.Background()
		_, _ = st.ExecForTest(cctx, "DELETE FROM conversations WHERE id = $1", conv)
		_, _ = st.ExecForTest(cctx, "DELETE FROM research_jobs WHERE id = $1", job.ID)
		_, _ = st.ExecForTest(cctx, "DELETE FROM usage_reservations WHERE request_id = $1", job.RequestID)
	})

	chunkID, documentID := firstChunk(t, st, provider)
	rep := report.Report{
		Question: "what does alpha mean",
		Sources: []report.Source{{
			ChunkID: chunkID, DocumentID: documentID, Title: "Pigeons",
			Kind: "article", SourceName: "Sample",
		}},
	}
	if err := st.SaveReport(ctx, job.ID, 1, rep, "test", "test"); err != nil {
		t.Fatal(err)
	}

	rec := &model.MemRecorder{}
	fake := &search.FakeRetriever{
		SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{}}, nil
		},
		ExpandFn: func(context.Context, int64) (reading.Unit, error) {
			return reading.Unit{ChunkID: chunkID, Text: "Alpha bravo delta."}, nil
		},
	}
	chain := &model.Chain{
		Chat: []model.Hop{{Caller: model.FakeCaller{
			Fake: model.NewFake([]model.FakeStep{{Text: `Answer [1] "Alpha bravo delta."`, Provider: "p", Model: "m"}}, rec),
		}}},
	}
	clarifier := research.CorpusClarifier{
		Store: st, Engine: clarify.NewEngine(fake, chain, slog.New(slog.DiscardHandler), 4),
		Prompts: prompts.Loader{},
	}
	srv := server.New(server.Options{Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil)})
	deps := api.ClarifyDeps{
		Runner: clarifier, Store: st, Policy: policy.Settings{FullText: policy.All, QuoteWords: 60},
		MaxMessageBytes: 2000, Prompts: prompts.Loader{},
	}
	server.Mount(srv, server.Deps{Chat: &deps})

	req := httptest.NewRequest(http.MethodPost, "/v1/research/"+job.ID.String()+"/clarify",
		strings.NewReader(`{"question":"what does alpha mean here"}`))
	req.Header.Set("Authorization", "Bearer dev-token")
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", recorder.Code, recorder.Body.String())
	}

	var answerConv uuid.UUID
	sc := bufio.NewScanner(strings.NewReader(recorder.Body.String()))
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data: ") || !strings.Contains(line, "conversation_id") {
			continue
		}
		var meta struct {
			ConversationID string `json:"conversation_id"`
		}
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &meta); err != nil {
			t.Fatal(err)
		}
		answerConv, _ = uuid.Parse(meta.ConversationID)
	}
	if answerConv != conv {
		t.Fatalf("answer landed in conversation %s, want the report's %s", answerConv, conv)
	}

	detail, err := st.GetConversation(ctx, owner, conv)
	if err != nil {
		t.Fatal(err)
	}
	var cites int
	for _, m := range detail.Messages {
		if m.Role != "assistant" || len(m.Citations) == 0 {
			continue
		}
		cites = len(m.Citations)
		if m.Citations[0].Quote != "Alpha bravo delta." {
			t.Fatalf("assistant citations=%+v", m.Citations)
		}
	}
	if cites == 0 {
		t.Fatalf("missing persisted citations; messages=%d", len(detail.Messages))
	}
}

// firstChunk returns the chunk and document ids of one ingested chunk for a provider.
//
// It asks the real retriever rather than the database: a test that reaches into the
// schema has to change whenever the schema does, and the chunk a clarification cites is
// a chunk search can return.
func firstChunk(t *testing.T, st *store.Store, provider string) (int64, int64) {
	t.Helper()
	r := search.New(st, embed.NewFake(queryInstruction), nil, search.Settings{
		BM25Limit: 100, VectorLimit: 100, RRFK: 60, Keep: 12,
		MaxPerDocument: 3, MaxPerSource: 4, MaxQueryBytes: 2000,
	})
	resp, err := r.Search(t.Context(), search.SearchRequest{Query: "pigeons", Provider: provider, Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Hits) == 0 || len(resp.Hits[0].ChunkIDs) == 0 {
		t.Fatalf("no chunk ingested for provider %s", provider)
	}
	return resp.Hits[0].ChunkIDs[0], resp.Hits[0].DocumentID
}

// widenUsage raises the daily and monthly limits for the duration of the test, since
// the api suite shares one database with every other integration test.
func widenUsage(t *testing.T, st *store.Store) {
	t.Helper()
	prev, err := st.Settings(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	prev.DailyQuick, prev.DailyResearch, prev.MonthlyCapUSD = 1000, 1000, 100
	if err := st.SaveSettings(t.Context(), prev); err != nil {
		t.Fatalf("widen usage: %v", err)
	}
	// One narrows back only if nothing else widened it in between.
	restore, err := st.Settings(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = st.SaveSettings(context.Background(), restore)
	})
}
