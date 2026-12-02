//go:build integration

package search

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/commoddity/tributary/internal/embed"
	"github.com/commoddity/tributary/internal/ingest"
	"github.com/commoddity/tributary/internal/logx"
	"github.com/commoddity/tributary/internal/rerank"
	"github.com/commoddity/tributary/internal/store"
)

const (
	scaleDBName      = "tributary_t18scale"
	scaleChunkTarget = 400_000
	scaleSentence    = "Triburcio, on the terrace, leaning against his spade, was watching the pigeon-house closely. "
)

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

func TestScaleCorpusLatency(t *testing.T) {
	if os.Getenv("TRIBUTARY_SCALE_PROOF") != "1" {
		t.Skip("set TRIBUTARY_SCALE_PROOF=1 for ~400k chunk proof")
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
		t.Skip("set TRIBUTARY_SCALE_PROOF=1 for ~400k chunk proof")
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
	buf := make([]byte, 3)
	if _, err := rand.Read(buf); err != nil {
		return scaleMetadata{}, err
	}
	provider := "t18" + hex.EncodeToString(buf)
	ctx := t.Context()
	chunks, err := countProviderChunks(ctx, st, provider)
	if err != nil {
		return scaleMetadata{}, err
	}
	if chunks < scaleChunkTarget {
		chunks, err = bulkLoadScale(ctx, t, st, provider, chunks)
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
		base = "postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable"
	}
	u, err := url.Parse(base)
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

func bulkLoadScale(ctx context.Context, t *testing.T, st *store.Store, provider string, start int64) (int64, error) {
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
	body := strings.Repeat(scaleSentence, 95000)
	chunks := start
	docNum := 0
	for chunks < scaleChunkTarget {
		batch := make([]json.RawMessage, 0, 10)
		for len(batch) < 10 && chunks < scaleChunkTarget {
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
			t.Logf("scale load: %d documents", docNum)
		}
		chunks, err = countProviderChunks(ctx, st, provider)
		if err != nil {
			return chunks, err
		}
	}
	return chunks, nil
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
	hits, err := st.SearchBM25(t.Context(), needle, 1)
	if err != nil {
		return nil, err
	}
	if len(hits) == 0 {
		return nil, fmt.Errorf("needle %q missing", needle)
	}
	stored, err := st.ListChunks(t.Context(), docID)
	if err != nil {
		return nil, err
	}
	var hash string
	for _, c := range stored {
		if c.ID == hits[0].ID {
			hash = c.ContentHash
			break
		}
	}
	if hash == "" {
		return nil, fmt.Errorf("chunk %d hash missing", hits[0].ID)
	}
	vecs, err := st.ListChunkVectors(t.Context(), docID, setID)
	if err != nil {
		return nil, err
	}
	for _, v := range vecs {
		if v.ContentHash == hash {
			return v.Embedding.Slice(), nil
		}
	}
	return nil, fmt.Errorf("vector for %q not stored", needle)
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