package api_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/chat"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/router"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/server"
	"github.com/commoddity/tributary/backend/usage"
)

type memChatStore struct {
	mu    sync.Mutex
	convs map[uuid.UUID]store.ConversationDetail
	// highestCitation is what HighestCitationNumber reports, so a test can start
	// a conversation mid-numbering.
	highestCitation int
}

func newMemChatStore() *memChatStore {
	return &memChatStore{convs: map[uuid.UUID]store.ConversationDetail{}}
}

func (m *memChatStore) BeginChatTurn(_ context.Context, owner string, convID *uuid.UUID, userText string) (store.ChatTurn, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var cid uuid.UUID
	if convID == nil {
		cid = uuid.New()
		m.convs[cid] = store.ConversationDetail{
			ConversationSummary: store.ConversationSummary{ID: cid, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
		}
	} else {
		if _, ok := m.convs[*convID]; !ok {
			return store.ChatTurn{}, store.ErrConversationNotFound
		}
		cid = *convID
	}
	turn := store.ChatTurn{
		ConversationID: cid, UserMessageID: uuid.New(), AssistantMessageID: uuid.New(),
	}
	return turn, nil
}

func (m *memChatStore) SaveAssistantMessage(context.Context, store.AssistantSave) error { return nil }

type captureChatStore struct {
	memChatStore
	last store.AssistantSave
}

func (m *captureChatStore) SaveAssistantMessage(_ context.Context, in store.AssistantSave) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.last = in
	return nil
}

func (m *memChatStore) ListConversations(_ context.Context, _ string, limit int) ([]store.ConversationSummary, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]store.ConversationSummary, 0, len(m.convs))
	for _, c := range m.convs {
		out = append(out, c.ConversationSummary)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (m *memChatStore) GetConversation(_ context.Context, _ string, id uuid.UUID) (store.ConversationDetail, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.convs[id]
	if !ok {
		return store.ConversationDetail{}, store.ErrConversationNotFound
	}
	return d, nil
}

func (m *memChatStore) SetConversationArchived(_ context.Context, _ string, id uuid.UUID, archived bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.convs[id]
	if !ok {
		return store.ErrConversationNotFound
	}
	d.Archived = archived
	m.convs[id] = d
	return nil
}

func (m *memChatStore) DeleteConversation(_ context.Context, _ string, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.convs[id]; !ok {
		return store.ErrConversationNotFound
	}
	delete(m.convs, id)
	return nil
}

// HighestCitationNumber reports the highest number this fake has stored, so a
// test can prove a second answer continues the conversation's numbering.
func (m *memChatStore) HighestCitationNumber(_ context.Context, _ uuid.UUID) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.highestCitation, nil
}

type sseFrame struct {
	event string
	data  string
}

func parseSSE(body string) []sseFrame {
	var out []sseFrame
	var cur sseFrame
	sc := bufio.NewScanner(strings.NewReader(body))
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "event: ") {
			cur.event = strings.TrimPrefix(line, "event: ")
		} else if strings.HasPrefix(line, "data: ") {
			cur.data = strings.TrimPrefix(line, "data: ")
		} else if line == "" && cur.event != "" {
			out = append(out, cur)
			cur = sseFrame{}
		}
	}
	return out
}

func testChatEngine(t *testing.T, answer string) *chat.Engine {
	return testChatEngineWithHit(t, answer, search.Hit{
		ChunkIDs: []int64{10}, Score: 1, DocumentID: 1, Title: "Doc",
		Kind: contract.KindArticle, Source: "src",
	})
}

// testChatEngineWithHit lets a test decide what prose the citation is built
// from, so fields that only exist on a resolved hit can be asserted on the wire.
func testChatEngineWithHit(t *testing.T, answer string, hit search.Hit) *chat.Engine {
	t.Helper()
	rec := &model.MemRecorder{}
	fake := &search.FakeRetriever{
		SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{hit}}, nil
		},
		ExpandFn: func(context.Context, int64) (reading.Unit, error) {
			return reading.Unit{ChunkID: 10, Text: "Alpha bravo delta."}, nil
		},
	}
	chain := &model.Chain{
		Utility:  []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{{Text: `{"rewrites":[]}`}}, rec)}}},
		Chat:     []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{{Text: answer, Provider: "prov", Model: "mod"}}, rec)}}},
		Recorder: usage.ChainRecorder{},
	}
	return chat.NewEngine(fake, chain, slog.New(slog.DiscardHandler), 4)
}

func serveChat(t *testing.T, deps api.ChatDeps) *server.Server {
	t.Helper()
	srv := server.New(server.Options{Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil)})
	router.MountChat(srv, deps)
	return srv
}

func TestPostChat_sseOrder(t *testing.T) {
	st := newMemChatStore()
	eng := testChatEngine(t, `Answer [1] "Alpha bravo delta."`)
	srv := serveChat(t, api.ChatDeps{
		Engine: eng, Store: st, Policy: policy.Settings{FullText: policy.All, QuoteWords: 60},
		MaxMessageBytes: 2000, Heartbeat: time.Hour, Prompts: prompts.Loader{},
	})
	body := `{"message":"question long enough"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/chat", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer dev-token")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
	frames := parseSSE(rec.Body.String())
	if len(frames) == 0 {
		t.Fatal("no frames")
	}
	if frames[0].event != "meta" {
		t.Fatalf("first=%q", frames[0].event)
	}
	last := frames[len(frames)-1]
	if last.event != "done" {
		t.Fatalf("last=%q", last.event)
	}
	var cited bool
	for _, f := range frames {
		if f.event != "citation" {
			continue
		}
		var payload map[string]any
		_ = json.Unmarshal([]byte(f.data), &payload)
		if n, ok := payload["n"].(float64); ok && int(n) == 1 {
			cited = true
		}
	}
	if !cited {
		t.Fatalf("frames=%+v", frames)
	}
}

func TestPostChat_persistsCitations(t *testing.T) {
	st := &captureChatStore{memChatStore: *newMemChatStore()}
	eng := testChatEngine(t, `Answer [1] "Alpha bravo delta."`)
	srv := serveChat(t, api.ChatDeps{
		Engine: eng, Store: st, Policy: policy.Settings{FullText: policy.All, QuoteWords: 60},
		MaxMessageBytes: 2000, Prompts: prompts.Loader{},
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/chat", strings.NewReader(`{"message":"question long enough"}`))
	req.Header.Set("Authorization", "Bearer dev-token")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(st.last.Citations) != 1 || st.last.Citations[0].Quote != "Alpha bravo delta." {
		t.Fatalf("citations=%+v", st.last.Citations)
	}
}

func TestPostChat_errorsAndGuards(t *testing.T) {
	st := newMemChatStore()
	base := api.ChatDeps{
		Engine: testChatEngine(t, `ok answer text here`), Store: st,
		Policy:          policy.Settings{FullText: policy.All, QuoteWords: 60},
		MaxMessageBytes: 2000, Prompts: prompts.Loader{},
	}
	tests := []struct {
		name       string
		deps       api.ChatDeps
		token      bool
		body       string
		wantCode   int
		wantErr    string
		wantSSEErr string
	}{
		{name: "no token", deps: base, token: false, body: `{"message":"question long enough"}`, wantCode: http.StatusUnauthorized},
		{name: "too long", deps: base, token: true, body: fmt.Sprintf(`{"message":%q}`, strings.Repeat("a", 2001)), wantCode: http.StatusBadRequest, wantErr: "message_too_long"},
		{name: "nil engine", deps: func() api.ChatDeps { d := base; d.Engine = nil; return d }(), token: true, body: `{"message":"question long enough"}`, wantCode: http.StatusServiceUnavailable, wantErr: "not_configured"},
		{name: "unknown conversation", deps: base, token: true, body: fmt.Sprintf(`{"message":"question long enough","conversation_id":%q}`, uuid.New().String()), wantCode: http.StatusNotFound, wantErr: "conversation_not_found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := serveChat(t, tt.deps)
			req := httptest.NewRequest(http.MethodPost, "/v1/chat", strings.NewReader(tt.body))
			if tt.token {
				req.Header.Set("Authorization", "Bearer dev-token")
			}
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, req)
			if rec.Code != tt.wantCode {
				t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
			}
			if tt.wantErr != "" {
				var out map[string]string
				_ = json.Unmarshal(rec.Body.Bytes(), &out)
				if out["error"] != tt.wantErr {
					t.Fatalf("err=%v", out)
				}
			}
		})
	}
}

func TestPostChat_citationCarriesProvenance(t *testing.T) {
	// The client's citation card needs the author and the outbound link. They
	// are resolved on the hit, so a regression that stops copying them onto the
	// citation event shows up here rather than in a blank tooltip.
	when := time.Date(2026, 3, 12, 0, 0, 0, 0, time.UTC)
	eng := testChatEngineWithHit(t, `Answer [1] "Alpha bravo delta."`, search.Hit{
		ChunkIDs: []int64{10}, Score: 1, DocumentID: 42, Title: "River Notes",
		Kind: contract.KindArticle, Source: "example-feed", SourceName: "Public Domain Shelf",
		SourceURL: "https://example.test/shelf", Summary: "What it argues.",
		Authors: []string{"A. Writer"}, PublishedAt: when,
		SourceLink: "https://example.test/river",
	})
	srv := serveChat(t, api.ChatDeps{
		Engine: eng, Store: newMemChatStore(), Policy: policy.Settings{FullText: policy.All, QuoteWords: 60},
		MaxMessageBytes: 2000, Heartbeat: time.Hour, Prompts: prompts.Loader{},
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/chat", strings.NewReader(`{"message":"question long enough"}`))
	req.Header.Set("Authorization", "Bearer dev-token")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	for _, f := range parseSSE(rec.Body.String()) {
		if f.event != "citation" {
			continue
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(f.data), &payload); err != nil {
			t.Fatal(err)
		}
		if payload["source_name"] != "Public Domain Shelf" {
			t.Fatalf("source_name=%v", payload["source_name"])
		}
		if payload["source_url"] != "https://example.test/shelf" {
			t.Fatalf("source_url=%v", payload["source_url"])
		}
		if payload["source_link"] != "https://example.test/river" {
			t.Fatalf("source_link=%v", payload["source_link"])
		}
		if payload["summary"] != "What it argues." {
			t.Fatalf("summary=%v", payload["summary"])
		}
		authors, _ := payload["authors"].([]any)
		if len(authors) != 1 || authors[0] != "A. Writer" {
			t.Fatalf("authors=%v", payload["authors"])
		}
		return
	}
	t.Fatal("no citation event")
}

func TestPostChat_policyTrimmedCitation(t *testing.T) {
	words := strings.Repeat("word ", 80)
	answer := fmt.Sprintf(`Answer [1] "%sAlpha bravo delta."`, words)
	srv := serveChat(t, api.ChatDeps{
		Engine: testChatEngine(t, answer), Store: newMemChatStore(),
		Policy:          policy.Settings{FullText: policy.QuotesOnly, QuoteWords: 10},
		MaxMessageBytes: 8000, Prompts: prompts.Loader{},
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/chat", strings.NewReader(`{"message":"question long enough"}`))
	req.Header.Set("Authorization", "Bearer dev-token")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	for _, f := range parseSSE(rec.Body.String()) {
		if f.event != "citation" {
			continue
		}
		var payload map[string]any
		_ = json.Unmarshal([]byte(f.data), &payload)
		q, _ := payload["quote"].(string)
		if policy.CountWords(q) > 10 {
			t.Fatalf("quote not trimmed: %d words", policy.CountWords(q))
		}
	}
}
