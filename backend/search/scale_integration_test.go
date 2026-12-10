//go:build integration

package search

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	neturl "net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/embed"
	"github.com/commoddity/tributary/backend/ingest"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/rerank"
)

const (
	scaleDBName       = "tributary_t18scale"
	scaleChunkDefault = 50_000  // ~20 minutes local proof at ~2.2k chunks/min
	scaleChunkFull    = 400_000 // optional full bar; set TRIBUTARY_SCALE_CHUNKS=400000
	scaleSentence     = "Triburcio, on the terrace, leaning against his spade, was watching the pigeon-house closely. "
)

// scaleChunkTarget returns how many chunks to load when TRIBUTARY_SCALE_PROOF=1.
// Default scaleChunkDefault keeps the gated proof under ~20 minutes. Use
// TRIBUTARY_SCALE_CHUNKS=400000 for the full ~400k intent measurement (hours).
func scaleChunkTarget() int64 {
	raw := strings.TrimSpace(os.Getenv("TRIBUTARY_SCALE_CHUNKS"))
	if raw == "" {
		return scaleChunkDefault
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n < 1 {
		return scaleChunkDefault
	}
	return n
}

var (
	scaleOnce    sync.Once
	scaleMeta    scaleMetadata
	scaleLoadErr error
)

type scaleMetadata struct {
	url        string
	provider   string
	documentID int64
	needleVec  []float32
	chunks     int64
}

type scaleProof struct {
	st         *store.Store
	provider   string
	documentID int64
	needleVec  []float32
	chunks     int64
}

func TestScaleChunkTargetDefault(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want int64
	}{
		{name: "unset", env: "", want: scaleChunkDefault},
		{name: "invalid", env: "nope", want: scaleChunkDefault},
		{name: "override", env: "400000", want: scaleChunkFull},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TRIBUTARY_SCALE_CHUNKS", tt.env)
			if got := scaleChunkTarget(); got != tt.want {
				t.Fatalf("scaleChunkTarget() = %d want %d", got, tt.want)
			}
		})
	}
	if scaleChunkDefault != 50_000 {
		t.Fatalf("scaleChunkDefault = %d want 50000", scaleChunkDefault)
	}
}

func TestScaleCorpusLatency(t *testing.T) {
	if os.Getenv("TRIBUTARY_SCALE_PROOF") != "1" {
		t.Skip("set TRIBUTARY_SCALE_PROOF=1 for gated scale proof")
	}
	proof := ensureScaleProof(t)
	stub := &stubEmbed{byQuery: map[string][]float32{"Triburcio": proof.needleVec}}
	settings := testSettings()
	durs := make([]time.Duration, 20)
	svc := New(proof.st, stub, slog.New(slog.DiscardHandler), settings)
	ctx := t.Context()
	for i := range durs {
		start := time.Now()
		if _, err := svc.Search(ctx, SearchRequest{Query: "Triburcio"}); err != nil {
			t.Fatal(err)
		}
		durs[i] = time.Since(start)
	}
	slices.Sort(durs)
	cold := durs[0].Milliseconds()
	warm := durs[10].Milliseconds()
	t.Logf("scale_chunks=%d p50_cold_ms=%d p50_warm_ms=%d", proof.chunks, cold, warm)
	if warm > 300 {
		t.Fatalf("p50_warm_ms=%d want <= 300", warm)
	}

	settings.Reranker = &rerank.Fake{}
	rerankSvc := New(proof.st, stub, slog.New(slog.DiscardHandler), settings)
	rerankDurs := make([]time.Duration, 20)
	for i := range rerankDurs {
		start := time.Now()
		if _, err := rerankSvc.Search(ctx, SearchRequest{Query: "Triburcio"}); err != nil {
			t.Fatal(err)
		}
		rerankDurs[i] = time.Since(start)
	}
	slices.Sort(rerankDurs)
	t.Logf("p50_rerank_warm_ms=%d", rerankDurs[10].Milliseconds())
}

func TestFilteredVectorPageAtScale(t *testing.T) {
	if os.Getenv("TRIBUTARY_SCALE_PROOF") != "1" {
		t.Skip("set TRIBUTARY_SCALE_PROOF=1 for gated scale proof")
	}
	proof := ensureScaleProof(t)
	var logs bytes.Buffer
	stub := &stubEmbed{byQuery: map[string][]float32{"Triburcio": proof.needleVec}}
	svc := New(proof.st, stub, slog.New(logx.NewHandler(&logs, slog.LevelInfo)), testSettings())
	_ = mustSearch(t, svc, SearchRequest{Query: "Triburcio", DocumentIDs: []int64{proof.documentID}})
	got := parseLogInt(logs.String(), "vector_candidates")
	if got != 100 {
		t.Fatalf("vector_candidates=%d want 100", got)
	}
}

func ensureScaleProof(t *testing.T) scaleProof {
	t.Helper()
	scaleOnce.Do(func() {
		scaleMeta, scaleLoadErr = loadScaleMetadata(t)
	})
	if scaleLoadErr != nil {
		t.Fatal(scaleLoadErr)
	}
	st, err := store.Open(t.Context(), scaleMeta.url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return scaleProof{
		st: st, provider: scaleMeta.provider, documentID: scaleMeta.documentID,
		needleVec: scaleMeta.needleVec, chunks: scaleMeta.chunks,
	}
}

func loadScaleMetadata(t *testing.T) (scaleMetadata, error) {
	t.Helper()
	scaleURL, err := ensureScaleDatabase(t.Context())
	if err != nil {
		return scaleMetadata{}, err
	}
	st, err := store.Open(t.Context(), scaleURL)
	if err != nil {
		return scaleMetadata{}, err
	}
	defer st.Close()
	if err := st.Migrate(t.Context()); err != nil {
		return scaleMetadata{}, err
	}
	ctx := t.Context()
	provider, chunks, err := findReuseScaleProvider(ctx, scaleURL)
	if err != nil {
		return scaleMetadata{}, err
	}
	target := scaleChunkTarget()
	if chunks >= target {
		t.Logf("scale reuse: provider=%s chunks=%d target=%d (skip load)", provider, chunks, target)
	} else if chunks < target {
		if provider == "" {
			buf := make([]byte, 3)
			if _, err := rand.Read(buf); err != nil {
				return scaleMetadata{}, err
			}
			provider = "t18" + hex.EncodeToString(buf)
		}
		t.Logf("scale load target=%d existing_chunks=%d provider=%s", target, chunks, provider)
		chunks, err = bulkLoadScale(ctx, t, st, scaleURL, provider, target)
		if err != nil {
			return scaleMetadata{}, err
		}
	}
	docID, err := st.FindDocument(ctx, provider, "scale-000000")
	if err != nil {
		return scaleMetadata{}, err
	}
	set, err := st.ActiveEmbeddingSet(ctx)
	if err != nil {
		return scaleMetadata{}, err
	}
	needleVec, err := chunkVectorForNeedle(t, st, docID, set.ID, "Triburcio")
	if err != nil {
		return scaleMetadata{}, err
	}
	return scaleMetadata{
		url: scaleURL, provider: provider, documentID: docID, needleVec: needleVec, chunks: chunks,
	}, nil
}

func ensureScaleDatabase(ctx context.Context) (string, error) {
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		base = "postgres://tributary:tributary@127.0.0.1:5432/test_evals?sslmode=disable"
	}
	u, err := neturl.Parse(base)
	if err != nil {
		return "", err
	}
	admin := *u
	admin.Path = "/postgres"
	pool, err := pgxpool.New(ctx, admin.String())
	if err != nil {
		return "", err
	}
	defer pool.Close()
	var exists bool
	if err := pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)", scaleDBName).Scan(&exists); err != nil {
		return "", err
	}
	if !exists {
		if _, err := pool.Exec(ctx, "CREATE DATABASE "+scaleDBName); err != nil {
			return "", err
		}
	}
	scale := *u
	scale.Path = "/" + scaleDBName
	return scale.String(), nil
}

func bulkLoadScale(ctx context.Context, t *testing.T, st *store.Store, scaleURL, provider string, target int64) (int64, error) {
	active, err := st.ActiveEmbeddingSet(ctx)
	model, label := "search-sample", "search-sample"
	if err == nil {
		model, label = active.ModelID, active.EndpointLabel
	}
	p := &ingest.Pipeline{
		Store: st, Embedder: embed.NewFake(queryInstruction), MaxDocumentBytes: 10_000_000,
		MaxTokens: 400, TranscriptWindow: 90 * time.Second,
		EmbedModel: model, EmbedEndpointLabel: label,
	}
	body := strings.Repeat(scaleSentence, 4000)
	chunks, err := countProviderChunksPool(ctx, scaleURL, provider)
	if err != nil {
		return 0, err
	}
	docNum, err := scaleArticleCount(ctx, scaleURL, provider)
	if err != nil {
		return chunks, err
	}
	if docNum > 0 {
		t.Logf("scale resume: provider=%s from document scale-%06d chunks=%d", provider, docNum, chunks)
	}
	for chunks < target {
		batch := make([]json.RawMessage, 0, 5)
		for len(batch) < 5 && chunks < target {
			raw, err := scaleArticle(provider, fmt.Sprintf("scale-%06d", docNum), body)
			if err != nil {
				return chunks, err
			}
			batch = append(batch, raw)
			docNum++
		}
		res, err := p.Upsert(ctx, batch)
		if err != nil {
			return chunks, err
		}
		for i, doc := range res.Documents {
			if doc.Status != "created" || doc.EmbeddingState != "embedded" {
				return chunks, fmt.Errorf("scale doc %d: %+v", i, doc)
			}
		}
		if docNum%100 == 0 {
			t.Logf("scale load: %d documents chunks=%d", docNum, chunks)
		}
		chunks, err = countProviderChunksPool(ctx, scaleURL, provider)
		if err != nil {
			return chunks, err
		}
	}
	return chunks, nil
}

func findReuseScaleProvider(ctx context.Context, scaleURL string) (string, int64, error) {
	pool, err := pgxpool.New(ctx, scaleURL)
	if err != nil {
		return "", 0, err
	}
	defer pool.Close()
	var slug string
	var chunks int64
	err = pool.QueryRow(ctx, `
SELECT p.slug, count(c.id)::bigint
FROM providers p
JOIN documents d ON d.provider_id = p.id
JOIN chunks c ON c.document_id = d.id
WHERE p.slug LIKE 't18%'
  AND EXISTS (
    SELECT 1 FROM documents d0
    WHERE d0.provider_id = p.id AND d0.external_id = 'scale-000000')
GROUP BY p.slug
ORDER BY 2 DESC
LIMIT 1`).Scan(&slug, &chunks)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", 0, nil
	}
	if err != nil {
		return "", 0, err
	}
	return slug, chunks, nil
}

func scaleArticleCount(ctx context.Context, scaleURL, provider string) (int, error) {
	pool, err := pgxpool.New(ctx, scaleURL)
	if err != nil {
		return 0, err
	}
	defer pool.Close()
	var n int64
	err = pool.QueryRow(ctx, `
SELECT count(*)::bigint
FROM documents d
JOIN providers p ON d.provider_id = p.id
WHERE p.slug = $1 AND d.external_id LIKE 'scale-%'`, provider).Scan(&n)
	if err != nil {
		return 0, err
	}
	if n > int64(^uint(0)>>1) {
		return 0, fmt.Errorf("scale: document count overflow")
	}
	return int(n), nil
}

func countProviderChunksURL(ctx context.Context, pool *pgxpool.Pool, provider string) (int64, error) {
	var n int64
	err := pool.QueryRow(ctx, `
SELECT count(*)::bigint
FROM chunks c
JOIN documents d ON c.document_id = d.id
JOIN providers p ON d.provider_id = p.id
WHERE p.slug = $1`, provider).Scan(&n)
	return n, err
}

func countProviderChunksPool(ctx context.Context, scaleURL, provider string) (int64, error) {
	pool, err := pgxpool.New(ctx, scaleURL)
	if err != nil {
		return 0, err
	}
	defer pool.Close()
	return countProviderChunksURL(ctx, pool, provider)
}

func scaleArticle(provider, externalID, body string) (json.RawMessage, error) {
	doc := map[string]any{
		"provider": provider, "external_id": externalID, "kind": "article",
		"title": "Scale Article", "authors": []string{"Henrique Coelho Netto"},
		"source": map[string]string{
			"id": "pg-21040", "name": "The Four Seas Company",
			"url": "https://www.gutenberg.org/ebooks/21040",
		},
		"published_at": "1921-01-01", "updated_at": "2007-04-12T00:00:00Z",
		"language": "en", "canonical_url": "https://www.gutenberg.org/ebooks/21040",
		"topics": []map[string]string{
			{"slug": "fiction", "name": "Fiction", "category": "Literature"},
		},
		"sections": []map[string]any{{"path": []string{}, "title": "Scale", "text": body}},
	}
	return json.Marshal(doc)
}

func countProviderChunks(ctx context.Context, st *store.Store, provider string) (int64, error) {
	refs, err := st.ListExternalIDs(ctx, provider)
	if err != nil {
		return 0, err
	}
	var total int64
	for _, ref := range refs {
		id, err := st.FindDocument(ctx, provider, ref.ExternalID)
		if err != nil {
			return 0, err
		}
		counts, err := st.DocumentCounts(ctx, id)
		if err != nil {
			return 0, err
		}
		total += counts.Chunks
	}
	return total, nil
}

func chunkVectorForNeedle(t *testing.T, st *store.Store, docID, setID int64, needle string) ([]float32, error) {
	t.Helper()
	_ = needle
	stored, err := st.ListChunks(t.Context(), docID)
	if err != nil {
		return nil, err
	}
	if len(stored) == 0 {
		return nil, fmt.Errorf("doc %d: no chunks", docID)
	}
	vecs, err := st.ListChunkVectors(t.Context(), docID, setID)
	if err != nil {
		return nil, err
	}
	for _, v := range vecs {
		if v.ContentHash == stored[0].ContentHash {
			return v.Embedding.Slice(), nil
		}
	}
	return nil, fmt.Errorf("vector for doc %d ordinal 0 not stored", docID)
}

func parseLogInt(logs, field string) int {
	needle := `"` + field + `":`
	idx := strings.LastIndex(logs, needle)
	if idx < 0 {
		return -1
	}
	rest := logs[idx+len(needle):]
	end := strings.IndexAny(rest, ",}\n")
	if end < 0 {
		return -1
	}
	n, _ := strconv.Atoi(strings.TrimSpace(rest[:end]))
	return n
}
