package api_test

import (
	"bytes"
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
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/server"
)

func TestSearch(t *testing.T) {
	token := "dev-token"
	passage := "alpha beta gamma delta epsilon zeta eta theta"
	link := "https://example.test/#:~:text=alpha,theta"
	published := time.Date(1921, 1, 1, 0, 0, 0, 0, time.UTC)
	start, end := 0, 10
	hit := search.Hit{
		ChunkIDs: []int64{1}, DocumentID: 2, Title: "The Pigeons", Kind: contract.KindArticle,
		Source: "pg-21040", Authors: []string{"Henrique Coelho Netto"}, PublishedAt: published,
		Passage: passage, CanonicalURL: "https://example.test/pigeons", DeepLink: link, Score: 0.1,
		Locator:     reading.Locator{DocumentID: 2, SectionPath: []string{}, StartChar: &start, EndChar: &end},
		RankSources: search.RankSources{BM25: &search.Rank{Rank: 1, Score: 1.5}},
	}
	okResp := search.SearchResponse{Hits: []search.Hit{hit}, Warnings: []string{}, TookMS: 3, Reranked: false}

	quote, err := policy.Present(policy.Settings{FullText: policy.QuotesOnly, QuoteWords: 3}, policy.Passage{
		Text: passage, CanonicalURL: hit.CanonicalURL, DeepLink: link,
	})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		method   string
		target   string
		body     string
		auth     bool
		policy   policy.Settings
		keep     int
		nilRet   bool
		search   func(search.SearchRequest) (search.SearchResponse, error)
		wantCode int
		wantErr  string
		wantSnip string
		called   *int
	}{
		{name: "missing token", method: http.MethodGet, target: "/v1/search?q=hello", wantCode: http.StatusUnauthorized, called: intPtr(0)},
		{name: "query too long", method: http.MethodGet, target: "/v1/search?q=" + strings.Repeat("a", 2001), auth: true, wantCode: http.StatusBadRequest, wantErr: "query_too_long"},
		{name: "limit too high", method: http.MethodGet, target: "/v1/search?q=hello&limit=99", auth: true, keep: 12, wantCode: http.StatusBadRequest, wantErr: "invalid_limit", called: intPtr(0)},
		{name: "bad kind", method: http.MethodGet, target: "/v1/search?q=hello&kind=nope", auth: true, wantCode: http.StatusBadRequest, wantErr: "invalid_kind"},
		{name: "unknown key", method: http.MethodGet, target: "/v1/search?q=hello&extra=1", auth: true, wantCode: http.StatusBadRequest, wantErr: "invalid_body", called: intPtr(0)},
		{name: "quotes only", method: http.MethodGet, target: "/v1/search?q=hello", auth: true, policy: policy.Settings{FullText: policy.QuotesOnly, QuoteWords: 3}, search: func(search.SearchRequest) (search.SearchResponse, error) {
			return okResp, nil
		}, wantCode: http.StatusOK, wantSnip: quote.Body()},
		{name: "full text", method: http.MethodGet, target: "/v1/search?q=hello", auth: true, policy: policy.Settings{FullText: policy.All, QuoteWords: 3}, search: func(search.SearchRequest) (search.SearchResponse, error) {
			return okResp, nil
		}, wantCode: http.StatusOK, wantSnip: passage},
		{name: "nil retriever", method: http.MethodGet, target: "/v1/search?q=hello", auth: true, nilRet: true, wantCode: http.StatusServiceUnavailable, wantErr: "not_configured"},
		{
			// The rerank probe runs one query twice, once on fused order, so the
			// flag has to survive the body decoder that rejects unknown fields.
			name: "skip rerank reaches the retriever", method: http.MethodPost, target: "/v1/search",
			body: `{"q":"hello","skip_rerank":true}`, auth: true, wantCode: http.StatusOK,
			search: func(req search.SearchRequest) (search.SearchResponse, error) {
				if !req.SkipRerank {
					return search.SearchResponse{}, errors.New("research: skip_rerank was dropped")
				}
				return okResp, nil
			},
		},
		{
			name: "skip rerank defaults false", method: http.MethodPost, target: "/v1/search",
			body: `{"q":"hello"}`, auth: true, wantCode: http.StatusOK,
			search: func(req search.SearchRequest) (search.SearchResponse, error) {
				if req.SkipRerank {
					return search.SearchResponse{}, errors.New("research: skip_rerank defaulted true")
				}
				return okResp, nil
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &search.FakeRetriever{MaxQueryBytes: 2000}
			if tt.search != nil {
				fake.SearchFn = func(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
					return tt.search(req)
				}
			}
			logs := new(bytes.Buffer)
			var ret search.Retriever = fake
			if tt.nilRet {
				ret = nil
			}
			keep := tt.keep
			if keep == 0 {
				keep = 12
			}
			pol := tt.policy
			if pol.FullText == "" {
				pol = policy.Settings{FullText: policy.QuotesOnly, QuoteWords: 60}
			}
			srv := server.New(server.Options{Auth: authtest.DevToken(token), Handler: slog.NewJSONHandler(io.Discard, nil)})
			retrieval := api.Deps{Retriever: ret, Policy: pol, Keep: keep, Log: slog.New(slog.NewJSONHandler(logs, nil))}
			server.Mount(srv, server.Deps{Retrieval: &retrieval})
			req := httptest.NewRequest(tt.method, "http://test"+tt.target, strings.NewReader(tt.body))
			if tt.auth {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			if tt.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			srv.Handler().ServeHTTP(w, req)
			if w.Code != tt.wantCode {
				t.Fatalf("code %d body %s", w.Code, w.Body.String())
			}
			if tt.called != nil && fake.Called != *tt.called {
				t.Fatalf("called %d", fake.Called)
			}
			if tt.wantErr != "" {
				var body map[string]string
				if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
					t.Fatal(err)
				}
				if body["error"] != tt.wantErr || body["message"] == "" || strings.Contains(body["message"], "search:") {
					t.Fatalf("error body %#v", body)
				}
			}
			if tt.wantSnip != "" {
				var body searchJSON
				if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
					t.Fatal(err)
				}
				if len(body.Results) != 1 || body.Results[0].Snippet != tt.wantSnip {
					t.Fatalf("snippet %q", body.Results[0].Snippet)
				}
				got := body.Results[0]
				if got.ChunkID != 1 || got.DocumentID != 2 || got.Title != "The Pigeons" || got.Kind != "article" || got.Source != "pg-21040" {
					t.Fatalf("hit %+v", got)
				}
				if len(got.Authors) != 1 || got.Authors[0] != "Henrique Coelho Netto" || !got.PublishedAt.Equal(published) {
					t.Fatalf("authors %+v published %s", got.Authors, got.PublishedAt)
				}
				if got.DeepLink != link || got.Score != 0.1 || got.Locator.DocumentID != 2 || got.Locator.StartChar == nil || *got.Locator.StartChar != 0 {
					t.Fatalf("link %+v", got)
				}
				if got.RankSources.BM25 == nil || got.RankSources.BM25.Rank != 1 || got.RankSources.BM25.Score != 1.5 || got.RankSources.Vector != nil || got.RankSources.Rerank != nil {
					t.Fatalf("ranks %+v", got.RankSources)
				}
				if body.Warnings == nil || len(body.Warnings) != 0 || body.Meta.TookMS != 3 || body.Meta.Reranked {
					t.Fatalf("meta %+v warnings %#v", body.Meta, body.Warnings)
				}
			}
			if strings.Contains(logs.String(), "hello") || strings.Contains(logs.String(), passage) {
				t.Fatalf("log %s", logs.String())
			}
		})
	}

	t.Run("get and post share filters", func(t *testing.T) {
		var got []search.SearchRequest
		fake := &search.FakeRetriever{SearchFn: func(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
			got = append(got, req)
			return search.SearchResponse{Hits: []search.Hit{}, Warnings: []string{}}, nil
		}}
		srv := server.New(server.Options{Auth: authtest.DevToken(token), Handler: slog.NewJSONHandler(io.Discard, nil)})
		retrieval := api.Deps{
			Retriever: fake, Policy: policy.Settings{FullText: policy.All, QuoteWords: 60}, Keep: 12,
			Log: slog.New(slog.DiscardHandler),
		}
		server.Mount(srv, server.Deps{Retrieval: &retrieval})
		h := srv.Handler()
		after := "1921-01-01T00:00:00Z"
		before := "1930-01-01T00:00:00Z"
		getReq := httptest.NewRequest(http.MethodGet, "http://test/v1/search?q=hello&limit=2&kind=article&kind=book&topic=fiction&source=pg-21040&document_id=2&language=en&provider=sample&published_after="+after+"&published_before="+before, nil)
		getReq.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, getReq)
		if w.Code != http.StatusOK {
			t.Fatalf("get %d %s", w.Code, w.Body.String())
		}
		postBody := `{"q":"hello","limit":2,"kinds":["article","book"],"topics":["fiction"],"sources":["pg-21040"],"document_ids":[2],"language":"en","provider":"sample","published_after":"` + after + `","published_before":"` + before + `"}`
		postReq := httptest.NewRequest(http.MethodPost, "http://test/v1/search", strings.NewReader(postBody))
		postReq.Header.Set("Authorization", "Bearer "+token)
		postReq.Header.Set("Content-Type", "application/json")
		w = httptest.NewRecorder()
		h.ServeHTTP(w, postReq)
		if w.Code != http.StatusOK {
			t.Fatalf("post %d %s", w.Code, w.Body.String())
		}
		if len(got) != 2 {
			t.Fatalf("calls %d", len(got))
		}
		if !sameRequest(got[0], got[1]) {
			t.Fatalf("get %+v post %+v", got[0], got[1])
		}
	})
}

func intPtr(n int) *int { return &n }

func sameRequest(a, b search.SearchRequest) bool {
	if a.Query != b.Query || a.Limit != b.Limit || a.Language != b.Language || a.Provider != b.Provider {
		return false
	}
	if len(a.Kinds) != len(b.Kinds) || len(a.Topics) != len(b.Topics) || len(a.Sources) != len(b.Sources) || len(a.DocumentIDs) != len(b.DocumentIDs) {
		return false
	}
	for i := range a.Kinds {
		if a.Kinds[i] != b.Kinds[i] {
			return false
		}
	}
	for i := range a.Topics {
		if a.Topics[i] != b.Topics[i] {
			return false
		}
	}
	for i := range a.Sources {
		if a.Sources[i] != b.Sources[i] {
			return false
		}
	}
	for i := range a.DocumentIDs {
		if a.DocumentIDs[i] != b.DocumentIDs[i] {
			return false
		}
	}
	if (a.PublishedAfter == nil) != (b.PublishedAfter == nil) || (a.PublishedBefore == nil) != (b.PublishedBefore == nil) {
		return false
	}
	if a.PublishedAfter != nil && !a.PublishedAfter.Equal(*b.PublishedAfter) {
		return false
	}
	if a.PublishedBefore != nil && !a.PublishedBefore.Equal(*b.PublishedBefore) {
		return false
	}
	return true
}

type searchJSON struct {
	Results  []hitJSON `json:"results"`
	Warnings []string  `json:"warnings"`
	Meta     struct {
		TookMS   int64 `json:"took_ms"`
		Reranked bool  `json:"reranked"`
	} `json:"meta"`
}

type hitJSON struct {
	ChunkID     int64           `json:"chunk_id"`
	DocumentID  int64           `json:"document_id"`
	Title       string          `json:"title"`
	Kind        string          `json:"kind"`
	Source      string          `json:"source"`
	Authors     []string        `json:"authors"`
	PublishedAt time.Time       `json:"published_at"`
	Snippet     string          `json:"snippet"`
	Locator     reading.Locator `json:"locator"`
	DeepLink    string          `json:"deep_link"`
	Score       float64         `json:"score"`
	RankSources struct {
		BM25   *rankJSON `json:"bm25"`
		Vector *rankJSON `json:"vector"`
		Rerank *rankJSON `json:"rerank"`
	} `json:"rank_sources"`
}

type rankJSON struct {
	Rank  int     `json:"rank"`
	Score float64 `json:"score"`
}
