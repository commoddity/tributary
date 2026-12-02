package api_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/internal/api"
	"github.com/commoddity/tributary/internal/auth"
	"github.com/commoddity/tributary/internal/policy"
	"github.com/commoddity/tributary/internal/prompts"
	"github.com/commoddity/tributary/internal/server"
	"github.com/commoddity/tributary/internal/store"
)

func TestConversations_listAndGet(t *testing.T) {
	st := newMemChatStore()
	id := uuid.New()
	st.convs[id] = store.ConversationDetail{ConversationSummary: store.ConversationSummary{ID: id}}
	srv := server.New(server.Options{Auth: auth.NewDevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil)})
	api.RegisterChat(srv, api.ChatDeps{Store: st, Policy: policy.Settings{FullText: policy.All, QuoteWords: 60}, Prompts: prompts.Loader{}})

	listReq := httptest.NewRequest(http.MethodGet, "/v1/conversations", nil)
	listReq.Header.Set("Authorization", "Bearer dev-token")
	listRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list code=%d", listRec.Code)
	}
	var list map[string]any
	if err := json.Unmarshal(listRec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if convs, _ := list["conversations"].([]any); len(convs) != 1 {
		t.Fatalf("conversations=%v", list)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/v1/conversations/"+id.String(), nil)
	getReq.Header.Set("Authorization", "Bearer dev-token")
	getRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("get code=%d", getRec.Code)
	}

	missReq := httptest.NewRequest(http.MethodGet, "/v1/conversations/"+uuid.New().String(), nil)
	missReq.Header.Set("Authorization", "Bearer dev-token")
	missRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(missRec, missReq)
	if missRec.Code != http.StatusNotFound {
		t.Fatalf("miss code=%d", missRec.Code)
	}
}
