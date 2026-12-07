//go:build integration

package search

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/sqlc"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/embed"
	"github.com/commoddity/tributary/backend/ingest"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/rerank"
)

const queryInstruction = "Given a research question, retrieve passages that answer it"

var corpusFiles = []string{
	"books/pg-7166.json",
	"books/pg-6737.json",
	"books/pg-549.json",
	"articles/pg-6885.json",
	"articles/pg-35899.json",
	"articles/pg-40766.json",
	"articles/pg-6842.json",
	"articles/pg-21040-attendants-confession.json",
	"articles/pg-21040-fortune-teller.json",
	"articles/pg-21040-life.json",
	"articles/pg-21040-vengeance-of-felix.json",
	"articles/pg-21040-pigeons.json",
	"articles/pg-21040-aunt-zezes-tears.json",
}

func TestSampleSearch(t *testing.T) {
	ctx := t.Context()
	st, provider := openSearchDB(t)
	ingestFiles(t, st, provider, []string{
		"articles/pg-21040-pigeons.json",
		"books/pg-6737.json",
	})
	pigeonsID, triburcio := chunkByText(t, st, provider, "pg-21040-pigeons", "Triburcio")
	bookID, basilio := chunkByText(t, st, provider, "pg-6737", "Basilio")
	if docID, _ := chunkByText(t, st, provider, "pg-6737", "Triburcio"); docID != 0 {
		t.Fatal("Triburcio is in the book")
	}
	if docID, _ := chunkByText(t, st, provider, "pg-21040-pigeons", "Basilio"); docID != 0 {
		t.Fatal("Basilio is in the article")
	}

	set, err := st.ActiveEmbeddingSet(ctx)
	if err != nil {
		t.Fatal(err)
	}
	stub := &stubEmbed{byQuery: map[string][]float32{
		"Triburcio": vectorFor(t, st, pigeonsID, set.ID, "Triburcio", provider, "pg-21040-pigeons"),
		"Basilio":   vectorFor(t, st, bookID, set.ID, "Basilio", provider, "pg-6737"),
	}}
	var logs bytes.Buffer
	svc := New(st, stub, slog.New(logx.NewHandler(&logs, slog.LevelInfo)), testSettings())

	got := mustSearch(t, svc, SearchRequest{Query: "Triburcio"})
	if len(got.Hits) == 0 || !slices.Contains(got.Hits[0].ChunkIDs, triburcio) {
		t.Fatalf("first hit = %+v, want chunk %d", got.Hits, triburcio)
	}
	if got.Hits[0].RankSources.BM25 == nil || got.Hits[0].RankSources.Vector == nil {
		t.Fatalf("rank sources = %+v", got.Hits[0].RankSources)
	}
	if !strings.Contains(logs.String(), `"msg":"search"`) || !strings.Contains(logs.String(), "took_ms") || strings.Contains(logs.String(), "Triburcio") {
		t.Fatalf("info log = %s", logs.String())
	}

	calls := stub.calls
	short := mustSearch(t, svc, SearchRequest{Query: "x1"})
	if stub.calls != calls {
		t.Fatalf("EmbedQuery calls = %d, want %d", stub.calls, calls)
	}
	for _, hit := range short.Hits {
		if hit.RankSources.Vector != nil {
			t.Fatalf("short query vector source = %+v", hit.RankSources.Vector)
		}
	}

	if containsChunk(mustSearch(t, svc, SearchRequest{Query: "Triburcio", Kinds: []string{"book"}}).Hits, triburcio) {
		t.Fatal("book filter kept Triburcio")
	}
	if containsChunk(mustSearch(t, svc, SearchRequest{Query: "Basilio", Kinds: []string{"article"}}).Hits, basilio) {
		t.Fatal("article filter kept Basilio")
	}
	if containsChunk(mustSearch(t, svc, SearchRequest{Query: "Triburcio", Topics: []string{"essay"}}).Hits, triburcio) {
		t.Fatal("essay topic kept Triburcio")
	}
	if containsChunk(mustSearch(t, svc, SearchRequest{Query: "Triburcio", Sources: []string{"pg-6737"}}).Hits, triburcio) {
		t.Fatal("book source kept Triburcio")
	}
	if containsChunk(mustSearch(t, svc, SearchRequest{Query: "Triburcio", Language: "fr"}).Hits, triburcio) {
		t.Fatal("french kept Triburcio")
	}
	if !containsChunk(mustSearch(t, svc, SearchRequest{Query: "Triburcio", Language: "en"}).Hits, triburcio) {
		t.Fatal("english dropped Triburcio")
	}
	if !containsChunk(mustSearch(t, svc, SearchRequest{Query: "Basilio", Provider: provider}).Hits, basilio) {
		t.Fatal("unfiltered Basilio search missed Basilio")
	}
	after := time.Date(1920, 1, 1, 0, 0, 0, 0, time.UTC)
	if !containsChunk(mustSearch(t, svc, SearchRequest{Query: "Triburcio", PublishedAfter: &after}).Hits, triburcio) {
		t.Fatal("date filter dropped Triburcio")
	}
	if containsChunk(mustSearch(t, svc, SearchRequest{Query: "Basilio", PublishedAfter: &after}).Hits, basilio) {
		t.Fatal("date filter kept Basilio")
	}
	if !containsChunk(mustSearch(t, svc, SearchRequest{Query: "Triburcio", Provider: provider}).Hits, triburcio) {
		t.Fatal("rewritten provider dropped Triburcio")
	}
	if containsChunk(mustSearch(t, svc, SearchRequest{Query: "Triburcio", Provider: "sample"}).Hits, triburcio) {
		t.Fatal("provider sample kept Triburcio")
	}
	if containsChunk(mustSearch(t, svc, SearchRequest{Query: "Triburcio", DocumentIDs: []int64{bookID}}).Hits, triburcio) {
		t.Fatal("other document id kept Triburcio")
	}
	first := chunkOrder(mustSearch(t, svc, SearchRequest{Query: "Triburcio"}))
	second := chunkOrder(mustSearch(t, svc, SearchRequest{Query: "Triburcio"}))
	if !slices.Equal(first, second) {
		t.Fatalf("order %v then %v", first, second)
	}
}

func TestSearchReranksSample(t *testing.T) {
	ctx := t.Context()
	st, provider := openSearchDB(t)
	ingestFiles(t, st, provider, []string{
		"articles/pg-21040-pigeons.json",
		"books/pg-6737.json",
	})
	pigeonsID, _ := chunkByText(t, st, provider, "pg-21040-pigeons", "Triburcio")
	set, err := st.ActiveEmbeddingSet(ctx)
	if err != nil {
		t.Fatal(err)
	}
	stub := &stubEmbed{byQuery: map[string][]float32{
		"Triburcio": vectorFor(t, st, pigeonsID, set.ID, "Triburcio", provider, "pg-21040-pigeons"),
	}}
	settings := testSettings()
	base := mustSearch(t, New(st, stub, slog.New(slog.DiscardHandler), settings), SearchRequest{Query: "Triburcio"})
	order := chunkOrder(base)
	if len(order) == 0 || len(base.Hits) == 0 {
		t.Fatal("nil reranker returned no hits")
	}
	last := order[len(order)-1]
	scores := make(map[int64]float64, len(order))
	for _, id := range order {
		scores[id] = 0
	}
	scores[last] = 100
	settings.RerankCandidates = 100
	settings.RerankTimeout = 3 * time.Second
	settings.Reranker = &rerank.Fake{Scores: scores}
	boosted := mustSearch(t, New(st, stub, slog.New(slog.DiscardHandler), settings), SearchRequest{Query: "Triburcio"})
	if !boosted.Reranked || len(boosted.Hits) == 0 || !slices.Contains(boosted.Hits[0].ChunkIDs, last) {
		t.Fatalf("boosted first hit %+v, want chunk %d", boosted.Hits, last)
	}
	settings.Reranker = &rerank.Fake{Err: errors.New("rerank: status 429")}
	var logs bytes.Buffer
	degraded := mustSearch(t, New(st, stub, slog.New(logx.NewHandler(&logs, slog.LevelInfo)), settings), SearchRequest{Query: "Triburcio"})
	if degraded.Reranked || !slices.Contains(degraded.Warnings, rerank.Degraded) {
		t.Fatalf("degraded reranked %v warnings %#v", degraded.Reranked, degraded.Warnings)
	}
	if len(degraded.Hits) == 0 || !slices.Equal(degraded.Hits[0].ChunkIDs, base.Hits[0].ChunkIDs) {
		t.Fatalf("degraded first ids %v, want %v", degraded.Hits, base.Hits[0].ChunkIDs)
	}
	if !strings.Contains(logs.String(), "rerank_degraded") || strings.Contains(logs.String(), "Triburcio") {
		t.Fatalf("info log = %s", logs.String())
	}
}

func TestSearchHitsCarryLinks(t *testing.T) {
	ctx := t.Context()
	st, provider := openSearchDB(t)
	ingestFiles(t, st, provider, corpusFiles)
	pigeonsID, _ := chunkByText(t, st, provider, "pg-21040-pigeons", "Triburcio")
	bookID, _ := chunkByText(t, st, provider, "pg-6737", "Basilio")
	set, err := st.ActiveEmbeddingSet(ctx)
	if err != nil {
		t.Fatal(err)
	}
	stub := &stubEmbed{byQuery: map[string][]float32{
		"Triburcio": vectorFor(t, st, pigeonsID, set.ID, "Triburcio", provider, "pg-21040-pigeons"),
		"Basilio":   vectorFor(t, st, bookID, set.ID, "Basilio", provider, "pg-6737"),
	}}
	svc := New(st, stub, nil, testSettings())
	hits := append(
		mustSearch(t, svc, SearchRequest{Query: "Triburcio"}).Hits,
		mustSearch(t, svc, SearchRequest{Query: "Basilio"}).Hits...,
	)
	sawArticle, sawBook := false, false
	for _, hit := range hits {
		if hit.Locator.DocumentID != hit.DocumentID {
			t.Fatalf("locator document %d, hit %d", hit.Locator.DocumentID, hit.DocumentID)
		}
		if hit.StartChar == nil || hit.EndChar == nil {
			t.Fatalf("text hit %d missing char offsets", hit.DocumentID)
		}
		if hit.DocumentID == pigeonsID {
			if !strings.Contains(hit.DeepLink, "#:~:text=") {
				t.Fatalf("article link %q", hit.DeepLink)
			}
			sawArticle = true
		}
		if hit.DocumentID == bookID {
			if !strings.HasPrefix(hit.DeepLink, "/read/") || hit.Citation == "" {
				t.Fatalf("book link %q citation %q", hit.DeepLink, hit.Citation)
			}
			sawBook = true
		}
	}
	if !sawArticle || !sawBook {
		t.Fatalf("article hit %v book hit %v", sawArticle, sawBook)
	}
}

func TestSampleCorpusLatency(t *testing.T) {
	ctx := t.Context()
	st, provider := openSearchDB(t)
	ingestFiles(t, st, provider, corpusFiles)
	pigeonsID, _ := chunkByText(t, st, provider, "pg-21040-pigeons", "Triburcio")
	set, err := st.ActiveEmbeddingSet(ctx)
	if err != nil {
		t.Fatal(err)
	}
	stub := &stubEmbed{byQuery: map[string][]float32{
		"Triburcio": vectorFor(t, st, pigeonsID, set.ID, "Triburcio", provider, "pg-21040-pigeons"),
	}}
	svc := New(st, stub, slog.New(slog.DiscardHandler), testSettings())
	durs := make([]time.Duration, 20)
	for i := range durs {
		start := time.Now()
		if _, err := svc.Search(ctx, SearchRequest{Query: "Triburcio"}); err != nil {
			t.Fatal(err)
		}
		durs[i] = time.Since(start)
	}
	slices.Sort(durs)
	t.Logf("p50_ms=%d", durs[10].Milliseconds())
}

func TestListFacetsSample(t *testing.T) {
	st, provider := openSearchDB(t)
	ingestFiles(t, st, provider, []string{
		"articles/pg-21040-pigeons.json",
		"books/pg-6737.json",
	})
	got, err := New(st, nil, nil, testSettings()).ListFacets(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	// Facets count the whole shared test database, and every integration
	// package seeds it concurrently, so only this provider's share is asserted.
	mine, err := st.CountDocumentsByProvider(t.Context(), provider)
	if err != nil {
		t.Fatal(err)
	}
	if mine != 2 {
		t.Fatalf("documents %d", mine)
	}
	if got.Counts.Documents < 2 {
		t.Fatalf("documents %d", got.Counts.Documents)
	}
	foundTopic := false
	for _, topic := range got.Topics {
		if topic.Slug == "fiction" && topic.Name == "Fiction" && topic.Category == "Literature" {
			foundTopic = true
		}
	}
	if !foundTopic {
		t.Fatalf("topics %+v", got.Topics)
	}
	kinds := map[string]bool{}
	for _, kind := range got.Kinds {
		kinds[kind.Kind] = true
	}
	if !kinds["article"] || !kinds["book"] {
		t.Fatalf("kinds %+v", got.Kinds)
	}
	sources := map[string]bool{}
	for _, source := range got.Sources {
		sources[source.ID] = true
	}
	if !sources["pg-21040"] || !sources["pg-6737"] {
		t.Fatalf("sources %+v", got.Sources)
	}
	months := map[string]bool{}
	for _, date := range got.Dates {
		months[date.Month] = true
	}
	if !months["1921-01"] || !months["1912-01"] {
		t.Fatalf("dates %+v", got.Dates)
	}
}

func testSettings() Settings {
	return Settings{
		BM25Limit: 100, VectorLimit: 100, RRFK: 60, Keep: 12,
		MaxPerDocument: 3, MaxPerSource: 4, MaxQueryBytes: 2000,
	}
}

type stubEmbed struct {
	byQuery map[string][]float32
	calls   int
}

func (s *stubEmbed) EmbedQuery(_ context.Context, query string) ([]float32, error) {
	s.calls++
	if v, ok := s.byQuery[query]; ok {
		return append([]float32(nil), v...), nil
	}
	return nil, os.ErrInvalid
}

func mustSearch(t *testing.T, svc *Service, req SearchRequest) SearchResponse {
	t.Helper()
	got, err := svc.Search(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func containsChunk(hits []Hit, id int64) bool {
	for _, hit := range hits {
		if slices.Contains(hit.ChunkIDs, id) {
			return true
		}
	}
	return false
}

func chunkOrder(resp SearchResponse) []int64 {
	var ids []int64
	for _, hit := range resp.Hits {
		ids = append(ids, hit.ChunkIDs...)
	}
	return ids
}

func openSearchDB(t *testing.T) (*store.Store, string) {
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

func ingestFiles(t *testing.T, st *store.Store, provider string, files []string) {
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
		raws[i], _, _ = loadSample(t, rel, provider)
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

func loadSample(t *testing.T, rel, provider string) (json.RawMessage, contract.Document, []chunk.Chunk) {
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

func chunkByText(t *testing.T, st *store.Store, provider, external, needle string) (int64, int64) {
	t.Helper()
	_, doc, chunks := loadSample(t, externalPath(external), provider)
	if doc.ExternalID != external {
		t.Fatalf("external id %s", doc.ExternalID)
	}
	var hash string
	for _, c := range chunks {
		if strings.Contains(c.Text, needle) {
			hash = c.ContentHash
			break
		}
	}
	if hash == "" {
		return 0, 0
	}
	id, err := st.FindDocument(t.Context(), provider, external)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := st.ListChunks(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range stored {
		if c.ContentHash == hash {
			return id, c.ID
		}
	}
	t.Fatalf("stored chunk %s in %s not found", needle, external)
	return 0, 0
}

func externalPath(external string) string {
	if external == "pg-6737" {
		return "books/pg-6737.json"
	}
	return "articles/" + external + ".json"
}

func vectorFor(t *testing.T, st *store.Store, documentID, setID int64, needle, provider, external string) []float32 {
	t.Helper()
	_, _, chunks := loadSample(t, externalPath(external), provider)
	var hash string
	for _, c := range chunks {
		if strings.Contains(c.Text, needle) {
			hash = c.ContentHash
			break
		}
	}
	vecs, err := st.ListChunkVectors(t.Context(), documentID, setID)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range vecs {
		if v.ContentHash == hash {
			return v.Embedding.Slice()
		}
	}
	t.Fatalf("vector for %s not stored", needle)
	return nil
}
