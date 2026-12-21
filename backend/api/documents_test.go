package api_test

import (
	"context"
	"encoding/json"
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
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/server"
)

func TestContent(t *testing.T) {
	token := "dev-token"
	text := "alpha beta gamma delta epsilon zeta"
	link := "/read/7"
	quote, err := policy.Present(policy.Settings{FullText: policy.QuotesOnly, QuoteWords: 2}, policy.Passage{
		Text: text, CanonicalURL: "https://example.test/book", DeepLink: link,
	})
	if err != nil {
		t.Fatal(err)
	}
	full, err := policy.Present(policy.Settings{FullText: policy.NoExternalOriginal, QuoteWords: 2}, policy.Passage{
		Text: text, DeepLink: link,
	})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		mode      policy.Mode
		canonical string
		wantText  string
		wantTrunc bool
	}{
		{name: "quotes only", mode: policy.QuotesOnly, canonical: "https://example.test/book", wantText: quote.Body(), wantTrunc: true},
		{name: "no external original", mode: policy.NoExternalOriginal, canonical: "", wantText: full.Body(), wantTrunc: false},
		{name: "all", mode: policy.All, canonical: "https://example.test/book", wantText: text, wantTrunc: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got search.FetchRequest
			fake := &search.FakeRetriever{FetchFn: func(_ context.Context, req search.FetchRequest) (search.FetchResult, error) {
				got = req
				next := req.Offset + req.MaxChars
				return search.FetchResult{
					Document:   search.DocumentInfo{ID: req.DocumentID, Title: "The Social Cancer", CanonicalURL: tt.canonical},
					Section:    append([]string{}, req.Section...),
					Offset:     req.Offset,
					Text:       text,
					NextOffset: &next,
					DeepLink:   link,
				}, nil
			}}
			w := serveAPI(t, token, fake, policy.Settings{FullText: tt.mode, QuoteWords: 2},
				http.MethodGet, "/v1/documents/7/content?section=Chapter%20I&offset=4&max_chars=20", "")
			if w.Code != http.StatusOK {
				t.Fatalf("code %d %s", w.Code, w.Body.String())
			}
			var body contentJSON
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Text != tt.wantText || body.Truncated != tt.wantTrunc {
				t.Fatalf("text %q truncated %v", body.Text, body.Truncated)
			}
			if body.NextOffset == nil || *body.NextOffset != 24 {
				t.Fatalf("next %v", body.NextOffset)
			}
			if got.DocumentID != 7 || got.Offset != 4 || got.MaxChars != 20 || len(got.Section) != 1 || got.Section[0] != "Chapter I" {
				t.Fatalf("fetch %+v", got)
			}
			if body.DeepLink != link || body.Offset != 4 || body.DocumentID != 7 {
				t.Fatalf("body %+v", body)
			}
		})
	}

	t.Run("multiple section values", func(t *testing.T) {
		var got search.FetchRequest
		fake := &search.FakeRetriever{FetchFn: func(_ context.Context, req search.FetchRequest) (search.FetchResult, error) {
			got = req
			return search.FetchResult{
				Document: search.DocumentInfo{ID: req.DocumentID, Title: "Book"},
				Section:  append([]string{}, req.Section...),
				Text:     text,
				DeepLink: link,
			}, nil
		}}
		w := serveAPI(t, token, fake, policy.Settings{FullText: policy.All, QuoteWords: 60},
			http.MethodGet, "/v1/documents/7/content?section=Part+I&section=Chapter+2", "")
		if w.Code != http.StatusOK {
			t.Fatalf("code %d", w.Code)
		}
		if len(got.Section) != 2 || got.Section[0] != "Part I" || got.Section[1] != "Chapter 2" {
			t.Fatalf("section %+v", got.Section)
		}
	})

	t.Run("unknown document", func(t *testing.T) {
		fake := &search.FakeRetriever{FetchFn: func(context.Context, search.FetchRequest) (search.FetchResult, error) {
			return search.FetchResult{}, search.ErrDocumentNotFound
		}}
		w := serveAPI(t, token, fake, policy.Settings{FullText: policy.All, QuoteWords: 60},
			http.MethodGet, "/v1/documents/9/content", "")
		assertErr(t, w, http.StatusNotFound, "not_found", "document not found")
	})
}

func TestDocument(t *testing.T) {
	token := "dev-token"
	published := time.Date(1921, 1, 1, 0, 0, 0, 0, time.UTC)
	var got search.FetchRequest
	fake := &search.FakeRetriever{FetchFn: func(_ context.Context, req search.FetchRequest) (search.FetchResult, error) {
		got = req
		return search.FetchResult{Document: search.DocumentInfo{
			ID: req.DocumentID, Title: "The Pigeons", Kind: contract.KindArticle,
			Authors:     []string{"Henrique Coelho Netto"},
			Source:      contract.Source{ID: "pg-21040", Name: "Press", URL: "https://example.test/s"},
			PublishedAt: &published, Language: "en", CanonicalURL: "https://example.test/pigeons",
			Topics: []contract.Topic{{Slug: "fiction", Name: "Fiction", Category: "Literature"}},
			Sections: []search.DocumentSection{
				{Ordinal: 0, Path: []string{"Part I", "Chapter 1"}, Title: "Chapter 1"},
			},
		}}, nil
	}}
	w := serveAPI(t, token, fake, policy.Settings{FullText: policy.QuotesOnly, QuoteWords: 60},
		http.MethodGet, "/v1/documents/2", "")
	if w.Code != http.StatusOK {
		t.Fatalf("code %d %s", w.Code, w.Body.String())
	}
	if got.MaxChars != 0 || got.DocumentID != 2 {
		t.Fatalf("fetch %+v", got)
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["text"]; ok {
		t.Fatal("metadata includes text")
	}
	if body["title"] != "The Pigeons" || body["kind"] != "article" {
		t.Fatalf("%v", body)
	}
	source, _ := body["source"].(map[string]any)
	if source["id"] != "pg-21040" || source["name"] != "Press" {
		t.Fatalf("source %v", body["source"])
	}
	if _, ok := body["sections"]; !ok {
		t.Fatal("metadata is missing sections")
	}
	sections, _ := body["sections"].([]any)
	if len(sections) != 1 {
		t.Fatalf("sections %v", body["sections"])
	}
	first, _ := sections[0].(map[string]any)
	if first["title"] != "Chapter 1" {
		t.Fatalf("section %v", first)
	}
	if _, ok := first["text"]; ok {
		t.Fatal("section includes text")
	}
	if _, ok := first["path"]; !ok {
		t.Fatal("section is missing path")
	}
}

func TestExpand(t *testing.T) {
	token := "dev-token"
	text := "alpha beta gamma delta epsilon zeta"
	link := "https://example.test/#:~:text=alpha,zeta"
	quote, err := policy.Present(policy.Settings{FullText: policy.QuotesOnly, QuoteWords: 2}, policy.Passage{
		Text: text, CanonicalURL: "https://example.test/a", DeepLink: link,
	})
	if err != nil {
		t.Fatal(err)
	}
	unit := reading.Unit{
		ChunkID: 5, Kind: contract.KindArticle, Title: "The Pigeons", Text: text,
		CanonicalURL: "https://example.test/a", DeepLink: link,
		Locator: reading.Locator{DocumentID: 2, SectionPath: []string{}},
	}
	tests := []struct {
		name     string
		mode     policy.Mode
		unit     reading.Unit
		wantText string
	}{
		{name: "quotes only", mode: policy.QuotesOnly, unit: unit, wantText: quote.Body()},
		{name: "no external original", mode: policy.NoExternalOriginal, unit: reading.Unit{
			ChunkID: 5, Title: "Notes", Text: text, DeepLink: link, Kind: contract.KindBook,
		}, wantText: text},
		{name: "all", mode: policy.All, unit: unit, wantText: text},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &search.FakeRetriever{ExpandFn: func(context.Context, int64) (reading.Unit, error) {
				return tt.unit, nil
			}}
			w := serveAPI(t, token, fake, policy.Settings{FullText: tt.mode, QuoteWords: 2},
				http.MethodPost, "/v1/expand", `{"chunk_id":5}`)
			if w.Code != http.StatusOK {
				t.Fatalf("code %d %s", w.Code, w.Body.String())
			}
			var body map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body["text"] != tt.wantText || body["title"] != tt.unit.Title {
				t.Fatalf("%v", body)
			}
			if _, ok := body["canonical_url"]; ok {
				t.Fatal("canonical_url in expand JSON")
			}
		})
	}

	t.Run("bad chunk id", func(t *testing.T) {
		fake := &search.FakeRetriever{}
		w := serveAPI(t, token, fake, policy.Settings{FullText: policy.All, QuoteWords: 60},
			http.MethodPost, "/v1/expand", `{"chunk_id":0}`)
		assertErr(t, w, http.StatusBadRequest, "invalid_chunk_id", "")
		if fake.Called != 0 {
			t.Fatalf("called %d", fake.Called)
		}
	})

	t.Run("unknown chunk", func(t *testing.T) {
		fake := &search.FakeRetriever{ExpandFn: func(context.Context, int64) (reading.Unit, error) {
			return reading.Unit{}, reading.ErrNotFound
		}}
		w := serveAPI(t, token, fake, policy.Settings{FullText: policy.All, QuoteWords: 60},
			http.MethodPost, "/v1/expand", `{"chunk_id":9}`)
		assertErr(t, w, http.StatusNotFound, "not_found", "chunk not found")
	})
}

func TestCorpusStats(t *testing.T) {
	token := "dev-token"
	fake := &search.FakeRetriever{CorpusStatsFn: func(context.Context) (search.CorpusStats, error) {
		return search.CorpusStats{
			Documents: 12, Chunks: 48, EmbeddedChunks: 44, PendingEmbedding: 1,
			DatabaseSizeBytes: 1048576,
			Kinds:             []search.FacetKind{{Kind: "book", Count: 3}, {Kind: "article", Count: 9}},
			ActiveEmbedding:   &search.EmbeddingSetInfo{ModelID: "Qwen/Qwen3-Embedding-8B", Dimensions: 1024, EndpointLabel: "deepinfra-qwen3-8b"},
		}, nil
	}}
	w := serveAPI(t, token, fake, policy.Settings{FullText: policy.All, QuoteWords: 60},
		http.MethodGet, "/v1/corpus/stats", "")
	if w.Code != http.StatusOK {
		t.Fatalf("code %d %s", w.Code, w.Body.String())
	}
	var body struct {
		Documents         int64 `json:"documents"`
		Chunks            int64 `json:"chunks"`
		EmbeddedChunks    int64 `json:"embedded_chunks"`
		PendingEmbedding  int64 `json:"pending_embedding"`
		DatabaseSizeBytes int64 `json:"database_size_bytes"`
		Kinds             []struct {
			Kind  string `json:"kind"`
			Count int64  `json:"count"`
		} `json:"kinds"`
		ActiveEmbedding *struct {
			ModelID       string `json:"model_id"`
			Dimensions    int    `json:"dimensions"`
			EndpointLabel string `json:"endpoint_label"`
		} `json:"active_embedding"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Documents != 12 || body.Chunks != 48 || body.EmbeddedChunks != 44 || body.PendingEmbedding != 1 || body.DatabaseSizeBytes != 1048576 {
		t.Fatalf("stats %+v", body)
	}
	if len(body.Kinds) != 2 || body.Kinds[0].Kind != "book" || body.Kinds[0].Count != 3 {
		t.Fatalf("kinds %+v", body.Kinds)
	}
	if body.ActiveEmbedding == nil || body.ActiveEmbedding.ModelID != "Qwen/Qwen3-Embedding-8B" || body.ActiveEmbedding.Dimensions != 1024 {
		t.Fatalf("embedding %+v", body.ActiveEmbedding)
	}
}

func TestCorpusStatsUnconfiguredIsEmpty(t *testing.T) {
	fake := &search.FakeRetriever{}
	w := serveAPI(t, "dev-token", fake, policy.Settings{FullText: policy.All, QuoteWords: 60},
		http.MethodGet, "/v1/corpus/stats", "")
	if w.Code != http.StatusOK {
		t.Fatalf("code %d %s", w.Code, w.Body.String())
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if string(body["kinds"]) != "[]" || string(body["active_embedding"]) != "null" {
		t.Fatalf("body %s", w.Body.String())
	}
}

func TestFacets(t *testing.T) {
	token := "dev-token"
	fake := &search.FakeRetriever{ListFacetsFn: func(context.Context) (search.Facets, error) {
		return search.Facets{}, nil
	}}
	w := serveAPI(t, token, fake, policy.Settings{FullText: policy.All, QuoteWords: 60},
		http.MethodGet, "/v1/facets", "")
	if w.Code != http.StatusOK {
		t.Fatalf("code %d %s", w.Code, w.Body.String())
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"topics", "sources", "kinds", "dates"} {
		if string(body[key]) != "[]" {
			t.Fatalf("%s %s", key, body[key])
		}
	}
	if string(body["counts"]) != `{"documents":0,"journalism":0}` {
		t.Fatalf("counts %s", body["counts"])
	}
}

func serveAPI(t *testing.T, token string, fake *search.FakeRetriever, pol policy.Settings, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	srv := server.New(server.Options{Auth: authtest.DevToken(token), Handler: slog.NewJSONHandler(io.Discard, nil)})
	retrieval := api.Deps{Retriever: fake, Policy: pol, Keep: 12, Log: slog.New(slog.DiscardHandler)}
	server.Mount(srv, server.Deps{Retrieval: &retrieval})
	var reader *strings.Reader
	if body == "" {
		reader = strings.NewReader("")
	} else {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, "http://test"+target, reader)
	req.Header.Set("Authorization", "Bearer "+token)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	return w
}

func assertErr(t *testing.T, w *httptest.ResponseRecorder, status int, code, message string) {
	t.Helper()
	if w.Code != status {
		t.Fatalf("code %d %s", w.Code, w.Body.String())
	}
	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["error"] != code {
		t.Fatalf("error %#v", body)
	}
	if message != "" && body["message"] != message {
		t.Fatalf("message %#v", body)
	}
}

type contentJSON struct {
	DocumentID int64    `json:"document_id"`
	Section    []string `json:"section"`
	Offset     int      `json:"offset"`
	Text       string   `json:"text"`
	NextOffset *int     `json:"next_offset"`
	Truncated  bool     `json:"truncated"`
	DeepLink   string   `json:"deep_link"`
}
