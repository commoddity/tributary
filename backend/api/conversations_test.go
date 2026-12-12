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

	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/server"
)

func TestConversations_listAndGet(t *testing.T) {
	st := newMemChatStore()
	id := uuid.New()
	st.convs[id] = store.ConversationDetail{ConversationSummary: store.ConversationSummary{
		ID: id, Title: "What subjects are in the corpus?",
	}}
	srv := server.New(server.Options{Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil)})
	chat := api.ClarifyDeps{Store: st, Policy: policy.Settings{FullText: policy.All, QuoteWords: 60}, Prompts: prompts.Loader{}}
	server.Mount(srv, server.Deps{Chat: &chat})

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

func TestConversations_replayKeepsCitationProvenance(t *testing.T) {
	// A citation stored with an author and an outbound link must come back the
	// same way on replay. Losing them here is invisible in the store and shows
	// up as a tooltip with no author and no action icons.
	st := newMemChatStore()
	id := uuid.New()
	st.convs[id] = store.ConversationDetail{
		ConversationSummary: store.ConversationSummary{ID: id, Title: "A question"},
		Messages: []store.ConversationMessage{{
			ID: uuid.New(), Role: "assistant", Content: "An answer.",
			Citations: []store.StoredCitation{{
				N: 1, ChunkID: 9, DocumentID: 42, Title: "River Notes", Kind: "article",
				Source: "example-feed", SourceName: "Public Domain Shelf",
				SourceURL: "https://example.test/shelf", Authors: []string{"A. Writer"},
				SourceLink: "https://example.test/river", Quote: "a span",
				DeepLink: "https://example.test/river#:~:text=a",
			}},
		}},
	}
	srv := server.New(server.Options{Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil)})
	chat := api.ClarifyDeps{Store: st, Policy: policy.Settings{FullText: policy.All, QuoteWords: 60}, Prompts: prompts.Loader{}}
	server.Mount(srv, server.Deps{Chat: &chat})

	req := httptest.NewRequest(http.MethodGet, "/v1/conversations/"+id.String(), nil)
	req.Header.Set("Authorization", "Bearer dev-token")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Messages []struct {
			Citations []map[string]any `json:"citations"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Messages) != 1 || len(body.Messages[0].Citations) != 1 {
		t.Fatalf("messages=%+v", body.Messages)
	}
	got := body.Messages[0].Citations[0]
	if got["source_name"] != "Public Domain Shelf" {
		t.Fatalf("source_name=%v", got["source_name"])
	}
	if got["source_link"] != "https://example.test/river" {
		t.Fatalf("source_link=%v", got["source_link"])
	}
	authors, _ := got["authors"].([]any)
	if len(authors) != 1 || authors[0] != "A. Writer" {
		t.Fatalf("authors=%v", got["authors"])
	}
	if got["source"] != "example-feed" {
		t.Fatalf("source=%v", got["source"])
	}
}

func TestConversations_archiveAndDelete(t *testing.T) {
	st := newMemChatStore()
	id := uuid.New()
	st.convs[id] = store.ConversationDetail{ConversationSummary: store.ConversationSummary{
		ID: id, Title: "Old question",
	}}
	srv := server.New(server.Options{Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil)})
	chat := api.ClarifyDeps{Store: st, Policy: policy.Settings{FullText: policy.All, QuoteWords: 60}, Prompts: prompts.Loader{}}
	server.Mount(srv, server.Deps{Chat: &chat})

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
