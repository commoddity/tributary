package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/server"
)

type fakeBrowser struct {
	lastBrowse    store.DocumentBrowseQuery
	browsePage    store.DocumentBrowsePage
	browseErr     error
	lastFavOwner  string
	lastFavSort   string
	lastFavPage   int
	lastFavPer    int
	favPage       store.DocumentBrowsePage
	favErr        error
	lastAddOwner  string
	lastAddID     int64
	addErr        error
	lastRemoveOwn string
	lastRemoveID  int64
	removeErr     error
	resolved      map[string]store.DocumentTitle
	resolveErr    error
	lastResolve   []string
}

func (f *fakeBrowser) ListDocumentsBrowse(_ context.Context, q store.DocumentBrowseQuery) (store.DocumentBrowsePage, error) {
	f.lastBrowse = q
	return f.browsePage, f.browseErr
}

func (f *fakeBrowser) ListFavourites(_ context.Context, owner string, sort string, page, per int) (store.DocumentBrowsePage, error) {
	f.lastFavOwner = owner
	f.lastFavSort = sort
	f.lastFavPage = page
	f.lastFavPer = per
	return f.favPage, f.favErr
}

func (f *fakeBrowser) AddFavourite(_ context.Context, owner string, documentID int64) error {
	f.lastAddOwner = owner
	f.lastAddID = documentID
	return f.addErr
}

func (f *fakeBrowser) RemoveFavourite(_ context.Context, owner string, documentID int64) error {
	f.lastRemoveOwn = owner
	f.lastRemoveID = documentID
	return f.removeErr
}

func (f *fakeBrowser) ResolveDocumentTitles(_ context.Context, titles []string) (map[string]store.DocumentTitle, error) {
	f.lastResolve = append([]string{}, titles...)
	return f.resolved, f.resolveErr
}

func serveBrowseAPIWithRetriever(t *testing.T, token string, browser api.DocumentBrowser, retriever search.Retriever, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	srv := server.New(server.Options{Auth: authtest.DevToken(token), Handler: slog.NewJSONHandler(io.Discard, nil)})
	retrieval := api.Deps{
		Retriever: retriever,
		Policy:    policy.Settings{FullText: policy.All, QuoteWords: 60},
		Keep:      12,
		Log:       slog.New(slog.DiscardHandler),
		Documents: browser,
	}
	server.Mount(srv, server.Deps{Retrieval: &retrieval})
	req := httptest.NewRequest(method, "http://test"+target, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	return w
}

func serveBrowseAPI(t *testing.T, token string, browser api.DocumentBrowser, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	srv := server.New(server.Options{Auth: authtest.DevToken(token), Handler: slog.NewJSONHandler(io.Discard, nil)})
	retrieval := api.Deps{
		Retriever: &search.FakeRetriever{},
		Policy:    policy.Settings{FullText: policy.All, QuoteWords: 60},
		Keep:      12,
		Log:       slog.New(slog.DiscardHandler),
		Documents: browser,
	}
	server.Mount(srv, server.Deps{Retrieval: &retrieval})
	req := httptest.NewRequest(method, "http://test"+target, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	return w
}

func sampleDoc(id int64, title, kind string) store.BrowsedDocument {
	pub := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	return store.BrowsedDocument{
		ID: id, Title: title, Authors: []string{"A. Author"}, Kind: contract.Kind(kind),
		SourceName: "Journal", PublishedAt: &pub, DatePrecision: contract.DatePrecision("day"),
	}
}

func TestBrowseDocuments(t *testing.T) {
	token := "dev-token"
	browser := &fakeBrowser{browsePage: store.DocumentBrowsePage{
		Documents: []store.BrowsedDocument{sampleDoc(7, "River Notes", "book")},
		Total:     41,
	}}
	w := serveBrowseAPI(t, token, browser, http.MethodGet, "/v1/documents?kind=book&q=River&page=2&limit=10", "")
	if w.Code != http.StatusOK {
		t.Fatalf("code %d %s", w.Code, w.Body.String())
	}
	if browser.lastBrowse.Text != "River" || browser.lastBrowse.Page != 2 || browser.lastBrowse.PerPage != 10 {
		t.Fatalf("query %+v", browser.lastBrowse)
	}
	if len(browser.lastBrowse.Kinds) != 1 || browser.lastBrowse.Kinds[0] != "book" {
		t.Fatalf("kinds %v", browser.lastBrowse.Kinds)
	}
	var body struct {
		Documents []map[string]any `json:"documents"`
		Total     int              `json:"total"`
		Page      int              `json:"page"`
		PerPage   int              `json:"per_page"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Total != 41 || body.Page != 2 || body.PerPage != 10 || len(body.Documents) != 1 {
		t.Fatalf("body %+v", body)
	}
	if body.Documents[0]["title"] != "River Notes" || body.Documents[0]["kind"] != "book" {
		t.Fatalf("doc %+v", body.Documents[0])
	}
}

func TestBrowseDocumentsRejectsBadInput(t *testing.T) {
	token := "dev-token"
	browser := &fakeBrowser{}
	tests := []struct {
		target string
		code   string
	}{
		{"/v1/documents?page=0", "invalid_page"},
		{"/v1/documents?limit=100", "invalid_limit"},
		{"/v1/documents?kind=essay", "invalid_kind"},
		{"/v1/documents?sort=popularity", "invalid_sort"},
	}
	for _, tt := range tests {
		w := serveBrowseAPI(t, token, browser, http.MethodGet, tt.target, "")
		assertErr(t, w, http.StatusBadRequest, tt.code, "")
	}
}

func TestBrowseDocumentsSort(t *testing.T) {
	browser := &fakeBrowser{}
	w := serveBrowseAPI(t, "dev-token", browser, http.MethodGet, "/v1/documents?sort=author", "")
	if w.Code != http.StatusOK {
		t.Fatalf("code %d %s", w.Code, w.Body.String())
	}
	if browser.lastBrowse.Sort != "author" {
		t.Fatalf("sort %q", browser.lastBrowse.Sort)
	}
}

func TestBrowseDocumentsRelevance(t *testing.T) {
	token := "dev-token"
	browser := &fakeBrowser{}
	var captured search.SearchRequest
	retriever := &search.FakeRetriever{SearchFn: func(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
		captured = req
		return search.SearchResponse{Hits: []search.Hit{
			{DocumentID: 3, Title: "Second Hit", Score: 0.9, Kind: contract.KindBook},
			{DocumentID: 3, Title: "Second Hit", Score: 0.8, Kind: contract.KindBook},
			{DocumentID: 5, Title: "First Hit", Score: 0.5, Kind: contract.KindBook},
		}}, nil
	}}
	w := serveBrowseAPIWithRetriever(t, token, browser, retriever, http.MethodGet, "/v1/documents?q=river&sort=relevance", "")
	if w.Code != http.StatusOK {
		t.Fatalf("code %d %s", w.Code, w.Body.String())
	}
	if captured.Query != "river" || !captured.SkipRerank {
		t.Fatalf("search request %+v", captured)
	}
	var body struct {
		Documents []map[string]any `json:"documents"`
		Total     int              `json:"total"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Total != 2 || len(body.Documents) != 2 {
		t.Fatalf("body %+v", body)
	}
	if body.Documents[0]["id"] != float64(3) || body.Documents[1]["id"] != float64(5) {
		t.Fatalf("order %+v", body.Documents)
	}
}

func TestBrowseDocumentsResolveFocusTitles(t *testing.T) {
	token := "dev-token"
	browser := &fakeBrowser{resolved: map[string]store.DocumentTitle{
		"Off Page Work": {ID: 11, Title: "Off Page Work", Author: []string{"A. Author"}, Kind: "book"},
	}}
	w := serveBrowseAPI(t, token, browser, http.MethodGet, "/v1/documents?resolve=Off+Page+Work", "")
	if w.Code != http.StatusOK {
		t.Fatalf("code %d %s", w.Code, w.Body.String())
	}
	if len(browser.lastResolve) != 1 || browser.lastResolve[0] != "Off Page Work" {
		t.Fatalf("resolved titles %v", browser.lastResolve)
	}
	var body struct {
		Resolved []map[string]any `json:"resolved"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Resolved) != 1 || body.Resolved[0]["id"] != float64(11) {
		t.Fatalf("resolved %+v", body.Resolved)
	}
}

func TestBrowseDocumentsNotConfigured(t *testing.T) {
	srv := server.New(server.Options{Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil)})
	retrieval := api.Deps{Retriever: &search.FakeRetriever{}, Policy: policy.Settings{FullText: policy.All, QuoteWords: 60}, Keep: 12}
	server.Mount(srv, server.Deps{Retrieval: &retrieval})
	req := httptest.NewRequest(http.MethodGet, "http://test/v1/documents", nil)
	req.Header.Set("Authorization", "Bearer dev-token")
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	assertErr(t, w, http.StatusServiceUnavailable, "not_configured", "")
}

func TestFavouritesList(t *testing.T) {
	token := "dev-token"
	browser := &fakeBrowser{favPage: store.DocumentBrowsePage{
		Documents: []store.BrowsedDocument{sampleDoc(9, "Saved Article", "article")},
		Total:     1,
	}}
	w := serveBrowseAPI(t, token, browser, http.MethodGet, "/v1/favourites?page=1&limit=32&sort=title", "")
	if w.Code != http.StatusOK {
		t.Fatalf("code %d %s", w.Code, w.Body.String())
	}
	if browser.lastFavOwner != "dev" || browser.lastFavPage != 1 || browser.lastFavPer != 32 || browser.lastFavSort != "title" {
		t.Fatalf("list args owner=%q sort=%q page=%d per=%d", browser.lastFavOwner, browser.lastFavSort, browser.lastFavPage, browser.lastFavPer)
	}
	var body struct {
		Documents []map[string]any `json:"documents"`
		Total     int              `json:"total"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Total != 1 || len(body.Documents) != 1 || body.Documents[0]["id"] != float64(9) {
		t.Fatalf("body %+v", body)
	}
}

func TestFavouriteAdd(t *testing.T) {
	token := "dev-token"
	browser := &fakeBrowser{}
	w := serveBrowseAPI(t, token, browser, http.MethodPut, "/v1/favourites", `{"document_id":7}`)
	if w.Code != http.StatusOK {
		t.Fatalf("code %d %s", w.Code, w.Body.String())
	}
	if browser.lastAddOwner != "dev" || browser.lastAddID != 7 {
		t.Fatalf("add owner=%q id=%d", browser.lastAddOwner, browser.lastAddID)
	}
	if !strings.Contains(w.Body.String(), `"favourited":true`) {
		t.Fatalf("body %s", w.Body.String())
	}

	w = serveBrowseAPI(t, token, browser, http.MethodPut, "/v1/favourites", `{"document_id":0}`)
	assertErr(t, w, http.StatusBadRequest, "invalid_body", "")
}

func TestFavouriteRemove(t *testing.T) {
	token := "dev-token"
	browser := &fakeBrowser{}
	w := serveBrowseAPI(t, token, browser, http.MethodDelete, "/v1/favourites/7", "")
	if w.Code != http.StatusOK {
		t.Fatalf("code %d %s", w.Code, w.Body.String())
	}
	if browser.lastRemoveOwn != "dev" || browser.lastRemoveID != 7 {
		t.Fatalf("remove owner=%q id=%d", browser.lastRemoveOwn, browser.lastRemoveID)
	}
	w = serveBrowseAPI(t, token, browser, http.MethodDelete, "/v1/favourites/abc", "")
	assertErr(t, w, http.StatusBadRequest, "invalid_document_id", "")
}

func TestFavouriteStoreError(t *testing.T) {
	browser := &fakeBrowser{addErr: errors.New("boom")}
	w := serveBrowseAPI(t, "dev-token", browser, http.MethodPut, "/v1/favourites", `{"document_id":7}`)
	assertErr(t, w, http.StatusInternalServerError, "internal", "")
}
