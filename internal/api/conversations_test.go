package api_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/internal/api"
	"github.com/commoddity/tributary/internal/auth/authtest"
	"github.com/commoddity/tributary/internal/policy"
	"github.com/commoddity/tributary/internal/prompts"
	"github.com/commoddity/tributary/internal/server"
	"github.com/commoddity/tributary/internal/store"
)

func TestConversations_listAndGet(t *testing.T) {
	st := newMemChatStore()
	id := uuid.New()
	st.convs[id] = store.ConversationDetail{ConversationSummary: store.ConversationSummary{
		ID: id, Title: "What subjects are in the corpus?",
	}}
	srv := server.New(server.Options{Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil)})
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
	convs, _ := list["conversations"].([]any)
	if len(convs) != 1 {
		t.Fatalf("conversations=%v", list)
	}
	row, _ := convs[0].(map[string]any)
	if row["title"] != "What subjects are in the corpus?" {
		t.Fatalf("title=%v", row["title"])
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

func TestConversations_archiveAndDelete(t *testing.T) {
	st := newMemChatStore()
	id := uuid.New()
	st.convs[id] = store.ConversationDetail{ConversationSummary: store.ConversationSummary{
		ID: id, Title: "Old question",
	}}
	srv := server.New(server.Options{Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil)})
	api.RegisterChat(srv, api.ChatDeps{Store: st, Policy: policy.Settings{FullText: policy.All, QuoteWords: 60}, Prompts: prompts.Loader{}})

	do := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		var r *http.Request
		if body == "" {
			r = httptest.NewRequest(method, path, nil)
		} else {
			r = httptest.NewRequest(method, path, strings.NewReader(body))
			r.Header.Set("Content-Type", "application/json")
		}
		r.Header.Set("Authorization", "Bearer dev-token")
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, r)
		return rec
	}

	archive := do(http.MethodPatch, "/v1/conversations/"+id.String(), `{"archived":true}`)
	if archive.Code != http.StatusOK {
		t.Fatalf("archive code=%d body=%s", archive.Code, archive.Body.String())
	}
	if !st.convs[id].Archived {
		t.Fatal("conversation was not archived")
	}
	list := do(http.MethodGet, "/v1/conversations", "")
	var body map[string]any
	if err := json.Unmarshal(list.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	convs, _ := body["conversations"].([]any)
	row, _ := convs[0].(map[string]any)
	if row["archived"] != true {
		t.Fatalf("archived=%v", row["archived"])
	}

	restore := do(http.MethodPatch, "/v1/conversations/"+id.String(), `{"archived":false}`)
	if restore.Code != http.StatusOK {
		t.Fatalf("restore code=%d", restore.Code)
	}
	if st.convs[id].Archived {
		t.Fatal("conversation was not restored")
	}

	bad := do(http.MethodPatch, "/v1/conversations/"+id.String(), `{"archived":"yes"}`)
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("bad body code=%d", bad.Code)
	}

	deleted := do(http.MethodDelete, "/v1/conversations/"+id.String(), "")
	if deleted.Code != http.StatusNoContent {
		t.Fatalf("delete code=%d", deleted.Code)
	}
	if _, ok := st.convs[id]; ok {
		t.Fatal("conversation was not deleted")
	}

	missing := do(http.MethodPatch, "/v1/conversations/"+uuid.New().String(), `{"archived":true}`)
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing code=%d", missing.Code)
	}
	missingDelete := do(http.MethodDelete, "/v1/conversations/"+uuid.New().String(), "")
	if missingDelete.Code != http.StatusNotFound {
		t.Fatalf("missing delete code=%d", missingDelete.Code)
	}
}
