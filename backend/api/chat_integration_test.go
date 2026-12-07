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

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/chat"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/router"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/server"
)

func TestChatPersistence(t *testing.T) {
	st, provider := openAPISearchDB(t)
	ingestAPIFiles(t, st, provider, []string{"articles/pg-21040-pigeons.json"})
	rec := &model.MemRecorder{}
	fake := &search.FakeRetriever{
		SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{{
				ChunkIDs: []int64{1}, Score: 1, DocumentID: 1, Title: "Doc",
				Kind: contract.KindArticle, Source: "src",
			}}}, nil
		},
		ExpandFn: func(context.Context, int64) (reading.Unit, error) {
			return reading.Unit{ChunkID: 1, Text: "Alpha bravo delta."}, nil
		},
	}
	chain := &model.Chain{
		Utility: []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{{Text: `{"rewrites":[]}`}}, rec)}}},
		Chat:    []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{{Text: `Answer [1] "Alpha bravo delta."`, Provider: "p", Model: "m"}}, rec)}}},
	}
	eng := chat.NewEngine(fake, chain, slog.New(slog.DiscardHandler), 4)
	srv := server.New(server.Options{Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil)})
	router.MountChat(srv, api.ChatDeps{
		Engine: eng, Store: st, Policy: policy.Settings{FullText: policy.All, QuoteWords: 60},
		MaxMessageBytes: 2000, Prompts: prompts.Loader{},
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/chat", strings.NewReader(`{"message":"question long enough"}`))
	req.Header.Set("Authorization", "Bearer dev-token")
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var convID uuid.UUID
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
		convID, _ = uuid.Parse(meta.ConversationID)
	}
	if convID == uuid.Nil {
		t.Fatal("missing meta conversation_id")
	}
	detail, err := st.GetConversation(t.Context(), "dev", convID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Messages) < 2 {
		t.Fatalf("messages=%d", len(detail.Messages))
	}
	var cites int
	for _, m := range detail.Messages {
		if m.Role != "assistant" {
			continue
		}
		cites = len(m.Citations)
		if cites != 1 || m.Citations[0].Quote != "Alpha bravo delta." {
			t.Fatalf("assistant citations=%+v", m.Citations)
		}
	}
	if cites == 0 {
		t.Fatal("missing persisted citations")
	}
	listReq := httptest.NewRequest(http.MethodGet, "/v1/conversations", nil)
	listReq.Header.Set("Authorization", "Bearer dev-token")
	listRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list code=%d", listRec.Code)
	}
	if !strings.Contains(listRec.Body.String(), convID.String()) {
		t.Fatalf("list body=%s", listRec.Body.String())
	}
}
