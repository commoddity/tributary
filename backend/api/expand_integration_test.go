//go:build integration

package api_test

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/embed"
	"github.com/commoddity/tributary/backend/ingest"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/rerank"
	"github.com/commoddity/tributary/backend/router"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/server"
)

func TestExpandReturnsTheRightLocatorPerKind(t *testing.T) {
	st, provider := openAPISearchDB(t)
	articleRaw, article, articleChunks := f02LoadSample(t, "articles/pg-6842.json", provider)
	bookRaw, book, bookChunks := f02LoadSample(t, "books/pg-549.json", provider)
	podRaw, podcast, podChunks := f02PodcastSample(t, provider)
	upsertF02Docs(t, st, []json.RawMessage{articleRaw, bookRaw, podRaw})
	ret := search.New(st, embed.NewFake(queryInstruction), nil, search.Settings{
		BM25Limit: 100, VectorLimit: 100, RRFK: 60, Keep: 12,
		MaxPerDocument: 3, MaxPerSource: 4, MaxQueryBytes: 2000,
	})

	t.Run("expand kinds", func(t *testing.T) {
		articleID, chunkID := f02StoredChunk(t, st, provider, article.ExternalID, articleChunks[0].ContentHash)
		bookID, bookChunk := f02StoredChunk(t, st, provider, book.ExternalID, bookChunks[len(bookChunks)/2].ContentHash)
		podID, podChunk := f02StoredChunk(t, st, provider, podcast.ExternalID, podChunks[0].ContentHash)
		h := f02Handler(t, st, ret, policy.All)
		for _, tc := range []struct {
			name    string
			id      int64
			hasChar bool
			hasMS   bool
		}{
			{"article", chunkID, true, false},
			{"book", bookChunk, true, false},
			{"podcast", podChunk, false, true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				_ = articleID
				_ = bookID
				_ = podID
				var body map[string]any
				if err := json.Unmarshal([]byte(postF02Raw(t, h, fmtChunk(tc.id))), &body); err != nil {
					t.Fatal(err)
				}
				loc, ok := body["locator"].(map[string]any)
				if !ok {
					t.Fatalf("locator %#v", body["locator"])
				}
				if tc.hasChar {
					if loc["char_start"] == nil || loc["char_end"] == nil {
						t.Fatalf("locator %#v", loc)
					}
				}
				if tc.hasMS {
					if loc["start_ms"] == nil || loc["end_ms"] == nil {
						t.Fatalf("locator %#v", loc)
					}
				}
			})
		}
	})

	t.Run("display policy", func(t *testing.T) {
		_, chunkID := f02StoredChunk(t, st, provider, article.ExternalID, articleChunks[0].ContentHash)
		internal, err := ret.Expand(t.Context(), chunkID)
		if err != nil {
			t.Fatal(err)
		}
		quotes := f02Handler(t, st, ret, policy.QuotesOnly)
		all := f02Handler(t, st, ret, policy.All)
		qBody := map[string]any{}
		if err := json.Unmarshal([]byte(postF02Raw(t, quotes, fmtChunk(chunkID))), &qBody); err != nil {
			t.Fatal(err)
		}
		aBody := map[string]any{}
		if err := json.Unmarshal([]byte(postF02Raw(t, all, fmtChunk(chunkID))), &aBody); err != nil {
			t.Fatal(err)
		}
		qText, _ := qBody["text"].(string)
		aText, _ := aBody["text"].(string)
		if len(qText) >= len(internal.Text) {
			t.Fatalf("quotes_only len %d >= internal %d", len(qText), len(internal.Text))
		}
		if aText != internal.Text {
			t.Fatalf("all mode text mismatch")
		}
	})

	t.Run("rerank degraded http", func(t *testing.T) {
		pigeonsRaw, _, _ := f02LoadSample(t, "articles/pg-21040-pigeons.json", provider)
		upsertF02Docs(t, st, []json.RawMessage{pigeonsRaw})
		degraded := search.New(st, embed.NewFake(queryInstruction), slog.New(slog.DiscardHandler), search.Settings{
			BM25Limit: 100, VectorLimit: 100, RRFK: 60, Keep: 12,
			MaxPerDocument: 3, MaxPerSource: 4, MaxQueryBytes: 2000,
			RerankTimeout: 3 * time.Second, RerankCandidates: 100,
			Reranker: &rerank.Fake{Err: errors.New("rerank: status 429")},
		})
		h := f02Handler(t, st, degraded, policy.All)
		raw := getRaw(t, h, "/v1/search?q=Triburcio")
		var body struct {
			Warnings []string `json:"warnings"`
			Meta     struct {
				Reranked bool `json:"reranked"`
			} `json:"meta"`
		}
		if err := json.Unmarshal([]byte(raw), &body); err != nil {
			t.Fatal(err)
		}
		if body.Meta.Reranked {
			t.Fatal("reranked true")
		}
		found := false
		for _, w := range body.Warnings {
			if w == rerank.Degraded {
				found = true
			}
		}
		if !found {
			t.Fatalf("warnings %#v", body.Warnings)
		}
	})
}

func f02Handler(t *testing.T, st *store.Store, ret search.Retriever, mode policy.Mode) http.Handler {
	t.Helper()
	srv := server.New(server.Options{
		Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil),
	})
	router.MountRetrieval(srv, api.Deps{
		Retriever: ret,
		Policy:    policy.Settings{FullText: mode, QuoteWords: 60},
		Keep:      12,
		Log:       slog.New(slog.DiscardHandler),
	})
	_ = st
	return srv.Handler()
}

func f02LoadSample(t *testing.T, rel, provider string) (json.RawMessage, contract.Document, []chunk.Chunk) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "samples", rel))
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	body["provider"] = provider
	rewritten, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	doc, verr := contract.Validate(rewritten, 10_000_000)
	if verr != nil {
		t.Fatalf("%s: %v", rel, verr)
	}
	doc = contract.Normalize(doc)
	chunks, err := chunk.Split(doc, chunk.Config{MaxTokens: 400, Window: 90 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	return rewritten, doc, chunks
}

func f02PodcastSample(t *testing.T, provider string) (json.RawMessage, contract.Document, []chunk.Chunk) {
	t.Helper()
	body := map[string]any{
		"provider": provider, "external_id": "episode-window", "kind": "podcast_episode",
		"title": "Window Episode", "authors": []string{},
		"source":       map[string]string{"id": "example-radio", "name": "Example Radio", "url": "https://example.com/radio"},
		"published_at": "2021-03-04T15:04:05Z", "updated_at": "2021-03-04T16:00:00Z",
		"topics": []any{},
		// T42 made canonical_url required for every kind except other, so a
		// transcript-only fixture must still name its episode page.
		"canonical_url": "https://example.com/radio/episode-window",
		"media_url":     "https://example.com/audio/episode-window.mp3",
		"segments": []map[string]any{
			{"start_ms": 0, "end_ms": 30_000, "text": "Alpha sentence about the river."},
			{"start_ms": 100_000, "end_ms": 130_000, "text": "Bravo sentence about the boat."},
			{"start_ms": 200_000, "end_ms": 230_000, "text": "Charlie sentence about the bridge."},
		},
	}
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	doc, verr := contract.Validate(raw, 10_000_000)
	if verr != nil {
		t.Fatal(verr)
	}
	doc = contract.Normalize(doc)
	chunks, err := chunk.Split(doc, chunk.Config{MaxTokens: 400, Window: 90 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	return raw, doc, chunks
}

func upsertF02Docs(t *testing.T, st *store.Store, raws []json.RawMessage) {
	t.Helper()
	active, err := st.ActiveEmbeddingSet(t.Context())
	model, label := "search-sample", "search-sample"
	if err == nil {
		model, label = active.ModelID, active.EndpointLabel
	}
	p := &ingest.Pipeline{
		Store: st, Embedder: embed.NewFake(queryInstruction), MaxDocumentBytes: 10_000_000,
		MaxTokens: 400, TranscriptWindow: 90 * time.Second,
		EmbedModel: model, EmbedEndpointLabel: label,
	}
	if _, err := p.Upsert(t.Context(), raws); err != nil {
		t.Fatal(err)
	}
}

func f02StoredChunk(t *testing.T, st *store.Store, provider, external, hash string) (int64, int64) {
	t.Helper()
	docID, err := st.FindDocument(t.Context(), provider, external)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := st.ListChunks(t.Context(), docID)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range stored {
		if c.ContentHash == hash {
			return docID, c.ID
		}
	}
	t.Fatalf("chunk %s missing in %s", hash, external)
	return 0, 0
}

func fmtChunk(id int64) string {
	return `{"chunk_id":` + strconv.FormatInt(id, 10) + `}`
}

func postF02Raw(t *testing.T, h http.Handler, payload string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/expand", strings.NewReader(payload))
	req.Header.Set("Authorization", "Bearer dev-token")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expand %d %s", w.Code, w.Body.String())
	}
	return w.Body.String()
}
