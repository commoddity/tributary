//go:build integration

package api_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/sqlc"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/embed"
	"github.com/commoddity/tributary/backend/ingest"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/router"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/server"
)

const queryInstruction = "Given a research question, retrieve passages that answer it"

func TestSearchSample(t *testing.T) {
	st, provider := openAPISearchDB(t)
	ingestAPIFiles(t, st, provider, []string{
		"articles/pg-21040-pigeons.json",
		"books/pg-6737.json",
	})
	h := searchHandler(t, st, policy.All)
	// Scope every query to this test's provider. The local DB is shared, so an
	// unscoped search ranks whatever else is in it — a real corpus on a
	// developer machine outranks the two sample documents.
	q := func(filter string) string {
		return "/v1/search?q=Triburcio&provider=" + provider + filter
	}
	body := getJSON(t, h, q(""))
	if len(body.Results) == 0 || body.Results[0].Title != "The Pigeons" {
		t.Fatalf("first %+v", body.Results)
	}
	if !strings.Contains(body.Results[0].DeepLink, "#:~:text=") || body.Meta.Reranked {
		t.Fatalf("link %q reranked %v", body.Results[0].DeepLink, body.Meta.Reranked)
	}
	ids := documentIDs(body)
	posted := postJSON(t, h, "/v1/search", `{"q":"Triburcio","provider":"`+provider+`"}`)
	if !slices.Equal(ids, documentIDs(posted)) {
		t.Fatalf("get %v post %v", ids, documentIDs(posted))
	}
	books := getJSON(t, h, q("&kind=book"))
	if slices.Contains(documentIDs(books), body.Results[0].DocumentID) {
		t.Fatalf("book filter kept %v", documentIDs(books))
	}
	raw := getRaw(t, h, "/v1/facets")
	for _, needle := range []string{"fiction", "book", "article", "1912-01", "1921-01"} {
		if !strings.Contains(raw, needle) {
			t.Fatalf("facets missing %s: %s", needle, raw)
		}
	}
}

func TestContentPages(t *testing.T) {
	st, provider := openAPISearchDB(t)
	ingestAPIFiles(t, st, provider, []string{"books/pg-6737.json"})
	id, err := st.FindDocument(t.Context(), provider, "pg-6737")
	if err != nil {
		t.Fatal(err)
	}
	want := sectionText(t, "books/pg-6737.json", provider, []string{"Chapter I"})
	h := searchHandler(t, st, policy.All)
	var got strings.Builder
	offset := 0
	for {
		page := getContent(t, h, id, offset)
		got.WriteString(page.Text)
		if page.NextOffset == nil {
			break
		}
		if *page.NextOffset <= offset {
			t.Fatalf("offset %d next %d", offset, *page.NextOffset)
		}
		offset = *page.NextOffset
	}
	if got.String() != want {
		t.Fatalf("joined %d bytes, section %d bytes", got.Len(), len(want))
	}
}

func searchHandler(t *testing.T, st *store.Store, mode policy.Mode) http.Handler {
	t.Helper()
	srv := server.New(server.Options{
		Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil),
	})
	router.MountRetrieval(srv, api.Deps{
		Retriever: search.New(st, embed.NewFake(queryInstruction), nil, search.Settings{
			BM25Limit: 100, VectorLimit: 100, RRFK: 60, Keep: 12,
			MaxPerDocument: 3, MaxPerSource: 4, MaxQueryBytes: 2000,
		}),
		Policy: policy.Settings{FullText: mode, QuoteWords: 60},
		Keep:   12,
		Log:    slog.New(slog.DiscardHandler),
	})
	return srv.Handler()
}

func getJSON(t *testing.T, h http.Handler, target string) searchBody {
	t.Helper()
	var body searchBody
	if err := json.Unmarshal([]byte(getRaw(t, h, target)), &body); err != nil {
		t.Fatal(err)
	}
	return body
}

func postJSON(t *testing.T, h http.Handler, target, payload string) searchBody {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(payload))
	req.Header.Set("Authorization", "Bearer dev-token")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("%s %d %s", target, w.Code, w.Body.String())
	}
	var body searchBody
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body
}

func getRaw(t *testing.T, h http.Handler, target string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	req.Header.Set("Authorization", "Bearer dev-token")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("%s %d %s", target, w.Code, w.Body.String())
	}
	return w.Body.String()
}

func getContent(t *testing.T, h http.Handler, id int64, offset int) contentPage {
	t.Helper()
	target := "/v1/documents/" + strconv.FormatInt(id, 10) + "/content?section=Chapter%20I&max_chars=500&offset=" + strconv.Itoa(offset)
	var page contentPage
	if err := json.Unmarshal([]byte(getRaw(t, h, target)), &page); err != nil {
		t.Fatal(err)
	}
	return page
}

func documentIDs(body searchBody) []int64 {
	ids := make([]int64, len(body.Results))
	for i, hit := range body.Results {
		ids[i] = hit.DocumentID
	}
	return ids
}

type searchBody struct {
	Results []struct {
		DocumentID int64  `json:"document_id"`
		Title      string `json:"title"`
		DeepLink   string `json:"deep_link"`
	} `json:"results"`
	Meta struct {
		Reranked bool `json:"reranked"`
	} `json:"meta"`
}

type contentPage struct {
	Text       string `json:"text"`
	NextOffset *int   `json:"next_offset"`
}

func sectionText(t *testing.T, rel, provider string, path []string) string {
	t.Helper()
	_, doc := loadAPISample(t, rel, provider)
	for _, sec := range doc.Sections {
		if slices.Equal(sec.Path, path) {
			return sec.Text
		}
	}
	t.Fatalf("section %v missing", path)
	return ""
}

func openAPISearchDB(t *testing.T) (*store.Store, string) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = "postgres://tributary:tributary@127.0.0.1:5432/test_evals?sslmode=disable"
	}
	st, err := store.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		t.Fatal(err)
	}
	provider := "it" + hex.EncodeToString(buf)
	var previous int64
	active, err := st.ActiveEmbeddingSet(t.Context())
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal(err)
	}
	if err == nil {
		previous = active.ID
	}
	t.Cleanup(func() {
		cctx := context.Background()
		if err := st.WithinTx(cctx, func(q db.Querier) error {
			if err := q.DeleteDocumentsByProvider(cctx, provider); err != nil {
				return err
			}
			if err := q.DeleteSourcesByProvider(cctx, provider); err != nil {
				return err
			}
			return q.DeleteProviderBySlug(cctx, provider)
		}); err != nil {
			t.Errorf("discard provider %s: %v", provider, err)
		}
		if previous != 0 {
			if err := st.ActivateEmbeddingSet(cctx, previous); err != nil {
				t.Errorf("restore active embedding set: %v", err)
			}
		}
	})
	return st, provider
}

func ingestAPIFiles(t *testing.T, st *store.Store, provider string, files []string) {
	t.Helper()
	active, err := st.ActiveEmbeddingSet(t.Context())
	model, label := "search-sample", "search-sample"
	if err == nil {
		model, label = active.ModelID, active.EndpointLabel
	} else if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal(err)
	}
	raws := make([]json.RawMessage, len(files))
	for i, rel := range files {
		raws[i], _ = loadAPISample(t, rel, provider)
	}
	p := &ingest.Pipeline{
		Store: st, Embedder: embed.NewFake(queryInstruction), MaxDocumentBytes: 10_000_000,
		MaxTokens: 400, TranscriptWindow: 90 * time.Second,
		EmbedModel: model, EmbedEndpointLabel: label,
	}
	res, err := p.Upsert(t.Context(), raws)
	if err != nil {
		t.Fatal(err)
	}
	for i, doc := range res.Documents {
		if doc.Status != "created" || doc.EmbeddingState != "embedded" {
			t.Fatalf("%s: %+v", files[i], doc)
		}
	}
}

func loadAPISample(t *testing.T, rel, provider string) (json.RawMessage, contract.Document) {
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
	return rewritten, contract.Normalize(doc)
}
