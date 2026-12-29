//go:build integration

package store

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/pgvector/pgvector-go"

	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/sqlc"
	keyspkg "github.com/commoddity/tributary/backend/keys"
)

var testStore *Store

func testDatabaseURL() string {
	if u := os.Getenv("TEST_DATABASE_URL"); u != "" {
		return u
	}
	return "postgres://tributary:tributary@127.0.0.1:5432/test_evals?sslmode=disable"
}

func TestMain(m *testing.M) {
	ctx := context.Background()
	s, err := Open(ctx, testDatabaseURL())
	if err != nil {
		fmt.Fprintln(os.Stderr, "store: open test database:", err)
		os.Exit(1)
	}
	if err := s.Migrate(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "store: migrate test database:", err)
		os.Exit(1)
	}
	testStore = s
	code := m.Run()
	s.Close()
	os.Exit(code)
}

// discardProvider deletes a provider's documents, sources and the provider.
// It is test cleanup, not the product delete API.
func (s *Store) discardProvider(ctx context.Context, slug string) error {
	return s.WithinTx(ctx, func(q db.Querier) error {
		if err := q.DeleteDocumentsByProvider(ctx, slug); err != nil {
			return err
		}
		if err := q.DeleteSourcesByProvider(ctx, slug); err != nil {
			return err
		}
		return q.DeleteProviderBySlug(ctx, slug)
	})
}

// newProvider returns a fresh provider slug and removes its rows and topics after the test.
func newProvider(t *testing.T) string {
	t.Helper()
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	slug := "it" + hex.EncodeToString(b)
	t.Cleanup(func() {
		ctx := context.Background()
		if err := testStore.discardProvider(ctx, slug); err != nil {
			t.Errorf("discard provider %s: %v", slug, err)
		}
		if _, err := testStore.pool.Exec(ctx, "DELETE FROM topics WHERE slug LIKE $1 || '-%'", slug); err != nil {
			t.Errorf("discard topics %s: %v", slug, err)
		}
	})
	return slug
}

func exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := testStore.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}

func ptr[T any](v T) *T { return &v }

func textDoc(provider, externalID, body string) NewDocument {
	published := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	doc := contract.Document{
		Provider:    provider,
		ExternalID:  externalID,
		Title:       "Harbor notes",
		Kind:        contract.KindArticle,
		Authors:     []string{"A. Writer"},
		Source:      contract.Source{ID: "src-1", Name: "Example Source", URL: "https://example.com/"},
		PublishedAt: &published,
		UpdatedAt:   published,
		Topics:      []contract.Topic{{Slug: provider + "-coast", Name: "Coast", Category: "place"}},
		Sections:    []contract.Section{{Path: []string{"Intro"}, Title: "Intro", Text: body, StartChar: 0, EndChar: len([]rune(body))}},
	}
	return NewDocument{
		Doc: doc,
		Chunks: []chunk.Chunk{{
			Ordinal:        0,
			Header:         "article | Harbor notes",
			Text:           body,
			SearchText:     "article | Harbor notes\n" + body,
			TokenCount:     12,
			ContentHash:    hashOf(body),
			ChunkerVersion: chunk.Version,
			SectionPath:    []string{"Intro"},
			SectionIndex:   ptr(0),
			StartChar:      ptr(0),
			EndChar:        ptr(len([]rune(body))),
		}},
	}
}

func transcriptDoc(provider, externalID string) NewDocument {
	published := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	doc := contract.Document{
		Provider:    provider,
		ExternalID:  externalID,
		Title:       "Morning show",
		Kind:        contract.KindPodcastEpisode,
		Source:      contract.Source{ID: "src-2", Name: "Example Audio", URL: "https://example.com/audio"},
		PublishedAt: &published,
		UpdatedAt:   published,
		Segments: []contract.Segment{{
			StartMs: 0, EndMs: 1500, Speaker: ptr("Host"), Text: "Welcome aboard.",
			Words: []contract.Word{{Text: "Welcome", StartMs: 0, EndMs: 700}},
		}},
	}
	return NewDocument{
		Doc: doc,
		Chunks: []chunk.Chunk{{
			Ordinal:        0,
			Header:         "podcast_episode | Morning show",
			Text:           "Welcome aboard.",
			SearchText:     "podcast_episode | Morning show\nWelcome aboard.",
			TokenCount:     3,
			ContentHash:    hashOf("Welcome aboard."),
			ChunkerVersion: chunk.Version,
			StartMs:        ptr(int64(0)),
			EndMs:          ptr(int64(1500)),
			SegmentStart:   ptr(0),
			SegmentEnd:     ptr(1),
		}},
	}
}

func hashOf(s string) string {
	b := make([]byte, 32)
	copy(b, s)
	return hex.EncodeToString(b)
}

func unitVector(i int) pgvector.HalfVector {
	v := make([]float32, 1024)
	v[i] = 1
	return pgvector.NewHalfVector(v)
}

func chunkIDs(t *testing.T, documentID int64) []int64 {
	t.Helper()
	rows, err := testStore.pool.Query(context.Background(), "SELECT id FROM chunks WHERE document_id = $1 ORDER BY ordinal", documentID)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

func newEmbeddingSet(t *testing.T, label string) int64 {
	t.Helper()
	id, err := testStore.CreateEmbeddingSet(t.Context(), "test-model", 1024, label)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { exec(t, "DELETE FROM embedding_sets WHERE id = $1", id) })
	return id
}

// countEmbeddings reports how many vectors a set actually holds, so a test can
// distinguish "the search returned too few rows" from "the insert wrote none".
func countEmbeddings(t *testing.T, setID int64) int {
	t.Helper()
	var n int
	if err := testStore.pool.QueryRow(context.Background(),
		"SELECT count(*) FROM chunk_embeddings WHERE embedding_set_id = $1", setID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestMigrateTwice(t *testing.T) {
	for range 2 {
		if err := testStore.Migrate(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if got := testStore.Ready(t.Context()); got != "ok" {
		t.Fatalf("Ready = %q, want ok", got)
	}
}

func TestCreateDocument(t *testing.T) {
	ctx := t.Context()
	p := newProvider(t)
	q := db.New(testStore.pool)

	textID, err := testStore.CreateDocument(ctx, textDoc(p, "doc-1", "The harbor wall was rebuilt in spring."))
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := q.CountSectionsByDocument(ctx, textID); n != 1 {
		t.Fatalf("sections = %d, want 1", n)
	}
	if n, _ := q.CountChunksByDocument(ctx, textID); n != 1 {
		t.Fatalf("text chunks = %d, want 1", n)
	}
	if state, _ := q.GetEmbeddingState(ctx, textID); state != "pending_embedding" {
		t.Fatalf("embedding_state = %q, want pending_embedding", state)
	}

	trID, err := testStore.CreateDocument(ctx, transcriptDoc(p, "ep-1"))
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := q.CountSegmentsByDocument(ctx, trID); n != 1 {
		t.Fatalf("segments = %d, want 1", n)
	}
	if n, _ := q.CountChunksByDocument(ctx, trID); n != 1 {
		t.Fatalf("transcript chunks = %d, want 1", n)
	}
	var words []byte
	if err := testStore.pool.QueryRow(ctx, "SELECT words FROM segments WHERE document_id = $1", trID).Scan(&words); err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(words, &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"text": "Welcome", "start_ms": float64(0), "end_ms": float64(700)}
	if len(got) != 1 || len(got[0]) != 3 || got[0]["text"] != want["text"] || got[0]["start_ms"] != want["start_ms"] || got[0]["end_ms"] != want["end_ms"] {
		t.Fatalf("words = %s, want one word with keys text, start_ms, end_ms", words)
	}

	_, err = testStore.CreateDocument(ctx, textDoc(p, "doc-1", "A second copy."))
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		t.Fatalf("duplicate create error = %v, want 23505", err)
	}
	var docs int64
	if err := testStore.pool.QueryRow(ctx, "SELECT count(*) FROM documents d JOIN providers p ON p.id = d.provider_id WHERE p.slug = $1 AND d.external_id = 'doc-1'", p).Scan(&docs); err != nil {
		t.Fatal(err)
	}
	if docs != 1 {
		t.Fatalf("documents with doc-1 = %d, want 1", docs)
	}
}

func TestCreateDocumentRollsBack(t *testing.T) {
	ctx := t.Context()
	p := newProvider(t)
	in := textDoc(p, "bad-1", "This chunk claims both shapes.")
	in.Chunks[0].SegmentStart = ptr(0)
	if _, err := testStore.CreateDocument(ctx, in); err == nil {
		t.Fatal("CreateDocument succeeded with a chunk that has section and segment fields")
	}
	if _, err := testStore.FindDocument(ctx, p, "bad-1"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("FindDocument error = %v, want no rows", err)
	}
}

func TestDeleteDocumentCascades(t *testing.T) {
	ctx := t.Context()
	setID := newEmbeddingSet(t, "cascade")
	p := newProvider(t)
	q := db.New(testStore.pool)

	id, err := testStore.CreateDocument(ctx, textDoc(p, "doc-1", "Gulls circled the pier at dawn."))
	if err != nil {
		t.Fatal(err)
	}
	if err := testStore.InsertChunkEmbedding(ctx, chunkIDs(t, id)[0], setID, unitVector(0)); err != nil {
		t.Fatal(err)
	}
	runID, err := q.InsertIngestRun(ctx, "running")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { exec(t, "DELETE FROM ingest_runs WHERE id = $1", runID) })
	itemID, err := q.InsertIngestRunItem(ctx, db.InsertIngestRunItemParams{
		IngestRunID: runID, ProviderSlug: p, ExternalID: "doc-1",
		DocumentID: pgtype.Int8{Int64: id, Valid: true}, Outcome: "created",
	})
	if err != nil {
		t.Fatal(err)
	}
	topic := p + "-coast"

	if err := testStore.DeleteDocument(ctx, id); err != nil {
		t.Fatal(err)
	}
	counts := []struct {
		name string
		fn   func(context.Context, int64) (int64, error)
	}{
		{"sections", q.CountSectionsByDocument},
		{"segments", q.CountSegmentsByDocument},
		{"chunks", q.CountChunksByDocument},
		{"embeddings", q.CountEmbeddingsByDocument},
		{"document topics", q.CountDocumentTopicsByDocument},
	}
	for _, c := range counts {
		n, err := c.fn(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("%s = %d after delete, want 0", c.name, n)
		}
	}
	if n, _ := q.CountTopicsBySlug(ctx, topic); n != 1 {
		t.Errorf("topics = %d after delete, want 1", n)
	}
	docID, err := q.GetIngestItemDocumentID(ctx, itemID)
	if err != nil {
		t.Fatal(err)
	}
	if docID.Valid {
		t.Errorf("ingest item document_id = %d, want null", docID.Int64)
	}
}

func TestActivateEmbeddingSet(t *testing.T) {
	ctx := t.Context()
	var previous int64
	err := testStore.pool.QueryRow(ctx, "SELECT id FROM embedding_sets WHERE active").Scan(&previous)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal(err)
	}
	first := newEmbeddingSet(t, "first")
	second := newEmbeddingSet(t, "second")
	if previous != 0 {
		t.Cleanup(func() {
			if err := testStore.ActivateEmbeddingSet(context.Background(), previous); err != nil {
				t.Errorf("restore active embedding set: %v", err)
			}
		})
	}

	q := db.New(testStore.pool)
	for _, id := range []int64{second, first} {
		if err := testStore.ActivateEmbeddingSet(ctx, id); err != nil {
			t.Fatal(err)
		}
		if n, _ := q.CountActiveEmbeddingSets(ctx); n != 1 {
			t.Fatalf("active sets = %d, want 1", n)
		}
		var active int64
		if err := testStore.pool.QueryRow(ctx, "SELECT id FROM embedding_sets WHERE active").Scan(&active); err != nil {
			t.Fatal(err)
		}
		if active != id {
			t.Fatalf("active set = %d, want %d", active, id)
		}
	}
	if err := testStore.ActivateEmbeddingSet(ctx, -1); err == nil {
		t.Fatal("activating a missing set succeeded")
	}
	if n, _ := q.CountActiveEmbeddingSets(ctx); n != 1 {
		t.Fatalf("active sets after failed activate = %d, want 1", n)
	}
}

func TestEnsureEmbeddingSet(t *testing.T) {
	ctx := t.Context()
	var previous int64
	err := testStore.pool.QueryRow(ctx, "SELECT id FROM embedding_sets WHERE active").Scan(&previous)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal(err)
	}
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	model := "ensure-" + hex.EncodeToString(b)
	var ids []int64
	t.Cleanup(func() {
		if previous != 0 {
			if err := testStore.ActivateEmbeddingSet(context.Background(), previous); err != nil {
				t.Errorf("restore active embedding set: %v", err)
			}
		}
		for _, id := range ids {
			exec(t, "DELETE FROM embedding_sets WHERE id = $1", id)
		}
	})
	countModel := func() int {
		var n int
		if err := testStore.pool.QueryRow(ctx, "SELECT count(*) FROM embedding_sets WHERE model_id = $1", model).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	if previous == 0 {
		if _, err := testStore.ActiveEmbeddingSet(ctx); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("ActiveEmbeddingSet with none active: err = %v, want pgx.ErrNoRows", err)
		}
	}

	first, err := testStore.EnsureEmbeddingSet(ctx, model, "local")
	if err != nil {
		t.Fatal(err)
	}
	ids = append(ids, first)
	again, err := testStore.EnsureEmbeddingSet(ctx, model, "local")
	if err != nil {
		t.Fatal(err)
	}
	if again != first {
		t.Fatalf("second ensure = %d, want %d", again, first)
	}
	other, err := testStore.EnsureEmbeddingSet(ctx, model, "bulk")
	if err != nil {
		t.Fatal(err)
	}
	ids = append(ids, other)
	if other == first {
		t.Fatal("a second endpoint label reused the first set")
	}
	if n := countModel(); n != 2 {
		t.Fatalf("rows for model = %d, want 2", n)
	}

	for _, in := range [][2]string{{"", "local"}, {model, ""}} {
		if _, err := testStore.EnsureEmbeddingSet(ctx, in[0], in[1]); err == nil {
			t.Fatalf("EnsureEmbeddingSet(%q, %q) succeeded", in[0], in[1])
		}
	}
	if n := countModel(); n != 2 {
		t.Fatalf("rows for model after empty inputs = %d, want 2", n)
	}

	var active bool
	if err := testStore.pool.QueryRow(ctx, "SELECT active FROM embedding_sets WHERE id = $1", first).Scan(&active); err != nil || active {
		t.Fatalf("ensured set active = %v, %v; want inactive", active, err)
	}
	if err := testStore.ActivateEmbeddingSet(ctx, other); err != nil {
		t.Fatal(err)
	}
	got, err := testStore.ActiveEmbeddingSet(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != other || got.ModelID != model || got.EndpointLabel != "bulk" || got.Dimensions != 1024 || !got.Active {
		t.Fatalf("active set = %+v, want id %d", got, other)
	}
	if err := testStore.pool.QueryRow(ctx, "SELECT active FROM embedding_sets WHERE id = $1", first).Scan(&active); err != nil || active {
		t.Fatalf("other set active = %v, %v; want inactive", active, err)
	}
}

func TestEmbeddingState(t *testing.T) {
	ctx := t.Context()
	p := newProvider(t)
	q := db.New(testStore.pool)
	id, err := testStore.CreateDocument(ctx, textDoc(p, "doc-1", "Tide tables were posted by the gate."))
	if err != nil {
		t.Fatal(err)
	}
	if err := testStore.SetEmbeddingState(ctx, id, "embedded"); err != nil {
		t.Fatal(err)
	}
	if got, _ := q.GetEmbeddingState(ctx, id); got != "embedded" {
		t.Fatalf("state = %q, want embedded", got)
	}

	id2, err := testStore.CreateDocument(ctx, textDoc(p, "doc-2", "Nets dried on the rail."))
	if err != nil {
		t.Fatal(err)
	}
	if err := testStore.SetEmbeddingState(ctx, id2, "failed"); err == nil {
		t.Fatal("SetEmbeddingState(failed) succeeded")
	}
	if got, _ := q.GetEmbeddingState(ctx, id2); got != "pending_embedding" {
		t.Fatalf("state = %q, want pending_embedding", got)
	}
}

func TestSearchBM25(t *testing.T) {
	ctx := t.Context()
	p := newProvider(t)
	hit, err := testStore.CreateDocument(ctx, textDoc(p, "doc-1", "The old lighthouse keeper trimmed the wick."))
	if err != nil {
		t.Fatal(err)
	}
	miss, err := testStore.CreateDocument(ctx, textDoc(p, "doc-2", "Boats waited for the morning tide."))
	if err != nil {
		t.Fatal(err)
	}
	hitChunk, missChunk := chunkIDs(t, hit)[0], chunkIDs(t, miss)[0]

	rows, err := testStore.SearchBM25(ctx, "lighthouse", 10)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range rows {
		if r.ID == missChunk {
			t.Fatalf("non-matching chunk %d returned", missChunk)
		}
		if r.ID == hitChunk {
			found = true
		}
	}
	if !found {
		t.Fatalf("chunk %d not in BM25 results %+v", hitChunk, rows)
	}
	if _, err := testStore.SearchBM25(ctx, "lighthouse", 0); err == nil {
		t.Fatal("limit 0 accepted")
	}
}

func TestInsertChunkEmbeddingRejectsMissingChunk(t *testing.T) {
	setID := newEmbeddingSet(t, "missing-chunk")
	err := testStore.InsertChunkEmbedding(t.Context(), 9_000_000_000, setID, unitVector(0))
	if err == nil {
		t.Fatal("inserting a vector for a missing chunk succeeded")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("error = %v, want it to name the missing chunk", err)
	}
	if got := countEmbeddings(t, setID); got != 0 {
		t.Fatalf("chunk_embeddings = %d, want 0", got)
	}
}

func TestSearchCosine(t *testing.T) {
	ctx := t.Context()
	setID := newEmbeddingSet(t, "cosine")
	p := newProvider(t)
	a, err := testStore.CreateDocument(ctx, textDoc(p, "doc-1", "Fog rolled over the breakwater."))
	if err != nil {
		t.Fatal(err)
	}
	b, err := testStore.CreateDocument(ctx, textDoc(p, "doc-2", "A bell rang from the buoy."))
	if err != nil {
		t.Fatal(err)
	}
	ac, bc := chunkIDs(t, a)[0], chunkIDs(t, b)[0]
	if err := testStore.InsertChunkEmbedding(ctx, ac, setID, unitVector(0)); err != nil {
		t.Fatalf("insert embedding for chunk %d: %v", ac, err)
	}
	if err := testStore.InsertChunkEmbedding(ctx, bc, setID, unitVector(1)); err != nil {
		t.Fatalf("insert embedding for chunk %d: %v", bc, err)
	}

	if got := countEmbeddings(t, setID); got != 2 {
		t.Fatalf("chunk_embeddings in set %d = %d, want 2 (chunks %d, %d)", setID, got, ac, bc)
	}

	rows, err := testStore.SearchCosine(ctx, setID, unitVector(0), 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].ChunkID != ac {
		t.Fatalf("cosine rows = %+v, want chunk %d first of 2 (set %d holds %d rows)", rows, ac, setID, countEmbeddings(t, setID))
	}
	if _, err := testStore.SearchCosine(ctx, setID, unitVector(0), 0); err == nil {
		t.Fatal("limit 0 accepted")
	}
}

func TestUndatedDocumentIsStoredAndSearchable(t *testing.T) {
	ctx := t.Context()
	p := newProvider(t)
	const term = "qxvundatedterm"
	in := textDoc(p, "undated-1", "undated note "+term)
	in.Doc.PublishedAt = nil
	in.Doc.DatePrecision = contract.PrecisionUnknown
	in.Chunks[0].ContentHash = hashOf("undated" + term)
	id, err := testStore.CreateDocument(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	meta, err := testStore.GetDocumentMeta(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if meta.PublishedAt != nil || meta.DatePrecision != contract.PrecisionUnknown {
		t.Fatalf("published=%v precision=%q", meta.PublishedAt, meta.DatePrecision)
	}
	hits, err := testStore.SearchBM25Filtered(ctx, term, Filter{}, 5)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, h := range hits {
		if h.DocumentID == id {
			found = true
		}
	}
	if !found {
		t.Fatalf("undated document not returned by unfiltered search: %v", docIDs(hits))
	}
	after := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	filtered, err := testStore.SearchBM25Filtered(ctx, term, Filter{PublishedAfter: &after}, 5)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range filtered {
		if h.DocumentID == id {
			t.Fatal("date filter returned an undated document")
		}
	}
}

func testStoreKeyring(t *testing.T) *keyspkg.Keyring {
	t.Helper()
	raw := make([]byte, 32)
	for i := range raw {
		raw[i] = byte(i + 1)
	}
	k, err := keyspkg.NewKeyring(base64.StdEncoding.EncodeToString(raw))
	if err != nil {
		t.Fatalf("keyring: %v", err)
	}
	return k
}
