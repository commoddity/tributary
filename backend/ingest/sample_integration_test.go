//go:build integration

package ingest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/sqlc"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/embed"
)

// Two articles and two books from the sample corpus. The bodies are the
// published files. The provider is rewritten so the test does not touch a
// corpus already stored under provider "sample".
var sampleIngestFiles = []string{
	"articles/pg-21040-pigeons.json",
	"articles/pg-40766.json",
	"books/pg-7166.json",
	"books/pg-549.json",
}

func TestIngestRealSamples(t *testing.T) {
	ctx := t.Context()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = "postgres://tributary:tributary@127.0.0.1:5432/test_evals?sslmode=disable"
	}
	st, err := store.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}

	var previous int64
	active, err := st.ActiveEmbeddingSet(ctx)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal(err)
	}
	model, label := "sample-ingest", "sample-ingest"
	if err == nil {
		previous = active.ID
		model, label = active.ModelID, active.EndpointLabel
		if active.Dimensions != 1024 {
			t.Fatalf("active set dimensions = %d, want 1024", active.Dimensions)
		}
	}

	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		t.Fatal(err)
	}
	provider := "it" + hex.EncodeToString(buf)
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

	raws := make([]json.RawMessage, len(sampleIngestFiles))
	docs := make([]contract.Document, len(sampleIngestFiles))
	chunked := make([][]chunk.Chunk, len(sampleIngestFiles))
	for i, rel := range sampleIngestFiles {
		raw, doc, chunks := loadSample(t, rel, provider)
		raws[i], docs[i], chunked[i] = raw, doc, chunks
		assertSampleChunks(t, doc, chunks)
	}

	fake := embed.NewFake("Given a research question, retrieve passages that answer it")
	p := &Pipeline{
		Store: st, Embedder: fake, MaxDocumentBytes: 10_000_000,
		MaxTokens: 400, TranscriptWindow: 90 * time.Second,
		EmbedModel: model, EmbedEndpointLabel: label,
	}
	res, err := p.Upsert(ctx, raws)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Documents) != len(raws) {
		t.Fatalf("documents = %d", len(res.Documents))
	}
	ids := make([]int64, len(raws))
	var pigeons int64
	for i, got := range res.Documents {
		if got.Status != "created" || got.EmbeddingState != "embedded" || got.Counts.Segments != 0 {
			t.Fatalf("%s: %+v", sampleIngestFiles[i], got)
		}
		if got.Counts.Chunks != len(chunked[i]) || got.Counts.Embedded != len(chunked[i]) {
			t.Fatalf("%s: stored %d chunks, split %d", sampleIngestFiles[i], got.Counts.Chunks, len(chunked[i]))
		}
		id, err := st.FindDocument(ctx, provider, docs[i].ExternalID)
		if err != nil {
			t.Fatal(err)
		}
		ids[i] = id
		if strings.Contains(sampleIngestFiles[i], "pigeons") {
			pigeons = id
		}
		stored, err := st.ListChunks(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if len(stored) != len(chunked[i]) {
			t.Fatalf("%s: list %d, split %d", sampleIngestFiles[i], len(stored), len(chunked[i]))
		}
		for j, row := range stored {
			if row.ContentHash != chunked[i][j].ContentHash || int(row.Ordinal) != chunked[i][j].Ordinal {
				t.Fatalf("%s chunk %d hash stored %s split %s", sampleIngestFiles[i], j, row.ContentHash, chunked[i][j].ContentHash)
			}
		}
		vectors, err := st.ListChunkVectors(ctx, id, activeSetID(t, st, model, label))
		if err != nil {
			t.Fatal(err)
		}
		if len(vectors) != len(chunked[i]) {
			t.Fatalf("%s vectors = %d, want %d", sampleIngestFiles[i], len(vectors), len(chunked[i]))
		}
		for j, v := range vectors {
			if v.ContentHash != chunked[i][j].ContentHash {
				t.Fatalf("%s vector %d hash %s", sampleIngestFiles[i], j, v.ContentHash)
			}
			xs := v.Embedding.Slice()
			if len(xs) != embed.Dimensions {
				t.Fatalf("%s vector length %d", sampleIngestFiles[i], len(xs))
			}
			var sum float64
			for _, x := range xs {
				sum += float64(x) * float64(x)
			}
			if math.Abs(sum-1) > 0.05 {
				t.Fatalf("%s vector norm %f", sampleIngestFiles[i], sum)
			}
		}
	}

	inputs := 0
	for _, call := range fake.Calls {
		inputs += len(call)
		for _, text := range call {
			if !strings.Contains(text, "\n") {
				t.Fatalf("embedded text has no header: %q", text[:min(80, len(text))])
			}
		}
	}
	wantInputs := 0
	for _, chunks := range chunked {
		wantInputs += len(chunks)
	}
	if inputs != wantInputs {
		t.Fatalf("embed inputs = %d, want %d", inputs, wantInputs)
	}

	again, err := p.Upsert(ctx, raws)
	if err != nil {
		t.Fatal(err)
	}
	for i, got := range again.Documents {
		if got.Status != "unchanged" || got.Counts.Embedded != len(chunked[i]) {
			t.Fatalf("second %s: %+v", sampleIngestFiles[i], got)
		}
	}
	inputs2 := 0
	for _, call := range fake.Calls {
		inputs2 += len(call)
	}
	if inputs2 != inputs {
		t.Fatalf("second ingest embedded %d inputs, first was %d", inputs2, inputs)
	}

	rows, err := st.SearchBM25(ctx, "Triburcio", 20)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range rows {
		if row.DocumentID == pigeons {
			found = true
		}
	}
	if !found {
		t.Fatalf("BM25 Triburcio missed document %d", pigeons)
	}

	setID := activeSetID(t, st, model, label)
	vectors, err := st.ListChunkVectors(ctx, pigeons, setID)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := st.ListChunks(ctx, pigeons)
	if err != nil {
		t.Fatal(err)
	}
	nearest, err := st.SearchCosine(ctx, setID, vectors[0].Embedding, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(nearest) == 0 || nearest[0].ChunkID != stored[0].ID || nearest[0].Distance > 0.01 {
		t.Fatalf("nearest = %+v, want chunk %d at distance 0", nearest, stored[0].ID)
	}

	for _, id := range ids {
		meta, err := st.GetDocumentMeta(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if meta.EmbeddingState != "embedded" {
			t.Fatalf("document %d state %s", id, meta.EmbeddingState)
		}
	}
}

func activeSetID(t *testing.T, st *store.Store, model, label string) int64 {
	t.Helper()
	id, err := st.EnsureEmbeddingSet(t.Context(), model, label)
	if err != nil {
		t.Fatal(err)
	}
	return id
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

func assertSampleChunks(t *testing.T, doc contract.Document, chunks []chunk.Chunk) {
	t.Helper()
	if doc.Segments != nil || len(doc.Sections) == 0 || len(chunks) == 0 {
		t.Fatalf("%s: sections=%d chunks=%d segments=%v", doc.ExternalID, len(doc.Sections), len(chunks), doc.Segments != nil)
	}
	if doc.Language == nil || *doc.Language != "en" {
		t.Fatalf("%s language = %v", doc.ExternalID, doc.Language)
	}
	grouped := map[int][]chunk.Chunk{}
	sectionsSeen := map[int]bool{}
	splitSection := false
	for i, c := range chunks {
		if c.Ordinal != i || c.ChunkerVersion != chunk.Version {
			t.Fatalf("%s chunk %d ordinal/version", doc.ExternalID, i)
		}
		if c.TokenCount < 1 || c.TokenCount > 400 {
			t.Fatalf("%s chunk %d tokens %d", doc.ExternalID, i, c.TokenCount)
		}
		if c.SearchText != c.Header+"\n"+c.Text {
			t.Fatalf("%s chunk %d search text", doc.ExternalID, i)
		}
		if !strings.Contains(c.Header, doc.Title) || !strings.Contains(c.Header, " | ") {
			t.Fatalf("%s chunk %d header %q", doc.ExternalID, i, c.Header)
		}
		if c.SectionIndex == nil || c.StartChar == nil || c.EndChar == nil {
			t.Fatalf("%s chunk %d missing locator", doc.ExternalID, i)
		}
		idx := *c.SectionIndex
		sec := doc.Sections[idx]
		if *c.StartChar < sec.StartChar || *c.EndChar > sec.EndChar {
			t.Fatalf("%s chunk %d crosses section %d", doc.ExternalID, i, idx)
		}
		runes := []rune(sec.Text)
		a, b := *c.StartChar-sec.StartChar, *c.EndChar-sec.StartChar
		if string(runes[a:b]) != c.Text {
			t.Fatalf("%s chunk %d text is not its section slice", doc.ExternalID, i)
		}
		tail := strings.Join(sec.Path, " > ")
		if !strings.HasSuffix(c.Header, tail) {
			t.Fatalf("%s chunk %d header %q does not end with %q", doc.ExternalID, i, c.Header, tail)
		}
		grouped[idx] = append(grouped[idx], c)
		if len(grouped[idx]) > 1 {
			splitSection = true
		}
		sectionsSeen[idx] = true
	}
	if len(sectionsSeen) < 1 || !splitSection {
		t.Fatalf("%s: sections in chunks=%d split=%v", doc.ExternalID, len(sectionsSeen), splitSection)
	}
	for i, sec := range doc.Sections {
		cs := grouped[i]
		if sec.Text == "" {
			continue
		}
		if len(cs) == 0 || *cs[0].StartChar != sec.StartChar || *cs[len(cs)-1].EndChar != sec.EndChar {
			t.Fatalf("%s section %d is not fully tiled", doc.ExternalID, i)
		}
		prev := sec.StartChar
		runes := []rune(sec.Text)
		for _, c := range cs {
			if *c.StartChar < prev {
				t.Fatalf("%s section %d chunks overlap", doc.ExternalID, i)
			}
			if *c.StartChar > prev {
				gap := string(runes[prev-sec.StartChar : *c.StartChar-sec.StartChar])
				if strings.Trim(gap, "\n") != "" {
					t.Fatalf("%s section %d left %q uncovered", doc.ExternalID, i, gap)
				}
			}
			prev = *c.EndChar
		}
	}
	if strings.HasPrefix(doc.ExternalID, "pg-7166") || strings.HasPrefix(doc.ExternalID, "pg-549") || doc.ExternalID == "pg-40766" {
		if len(sectionsSeen) < 2 {
			t.Fatalf("%s used %d sections", doc.ExternalID, len(sectionsSeen))
		}
	}
}
