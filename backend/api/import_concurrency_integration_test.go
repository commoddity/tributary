//go:build integration

package api_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/corpus"
	db "github.com/commoddity/tributary/backend/database/sqlc"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/embed"
	"github.com/commoddity/tributary/backend/ingest"
	"github.com/commoddity/tributary/backend/server"
)

const importConcurrencyProbe = 4

func TestConcurrentImportAgainstIngestAPI(t *testing.T) {
	st, provider := openConcurrentImportDB(t)
	model, label := "concurrency-ingest", "concurrency-ingest"

	p := &ingest.Pipeline{
		Store: st, Embedder: embed.NewFake(queryInstruction), MaxDocumentBytes: 10_000_000,
		MaxTokens: 400, TranscriptWindow: 90 * time.Second,
		EmbedModel: model, EmbedEndpointLabel: label,
		Log: slog.New(slog.DiscardHandler),
	}
	srv := server.New(server.Options{
		Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil),
	})
	ingestDeps := ingest.Deps{
		Service: p, MaxDocuments: 100, MaxRequestBytes: 25_000_000, MaxDocumentBytes: 10_000_000,
		Log: slog.New(slog.DiscardHandler),
	}
	server.Mount(srv, server.Deps{Ingest: &ingestDeps})
	apiSrv := httptest.NewServer(srv.Handler())
	t.Cleanup(apiSrv.Close)

	const n = 12
	dir := t.TempDir()
	lines := make([]string, n)
	for i := 0; i < n; i++ {
		lines[i] = fmt.Sprintf(
			`{"provider":"`+provider+`","url":"https://example.org/articles/%d","kind":"article","title":"Concurrent %d","external_id":"c-%d","source":{"name":"Conc Source"}}`,
			i, i, i)
	}
	manifest := filepath.Join(dir, "corpus.jsonl")
	if err := os.WriteFile(manifest, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	statePath := filepath.Join(dir, "state.json")
	extract := func(_ context.Context, item corpus.Item, _ corpus.Options) (corpus.Body, error) {
		return corpus.Body{Sections: []corpus.Section{{
			Path:  []string{"Body"},
			Title: "Body",
			Text:  "Concurrent import body for " + item.ExternalID + ".",
		}}}, nil
	}
	opts := corpus.RunOptions{
		ManifestPath: manifest,
		ServerURL:    apiSrv.URL,
		Token:        "dev-token",
		Kind:         contract.KindArticle,
		StatePath:    statePath,
		CacheDir:     filepath.Join(dir, "cache"),
		Extract:      extract,
		BatchSize:    2,
		Concurrency:  importConcurrencyProbe,
	}

	res, err := corpus.Run(t.Context(), opts)
	if err != nil {
		t.Fatalf("first run: %v", err)
	}
	if res.Created != n || res.FailedItems() != 0 {
		t.Fatalf("first run created=%d failed=%d failures=%v", res.Created, res.FailedItems(), res.Failures)
	}
	assertConcurrentImportRows(t, st, provider, n)

	again, err := corpus.Run(t.Context(), opts)
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if again.Unchanged != n || again.Created != 0 || again.FailedItems() != 0 {
		t.Fatalf("second run created=%d unchanged=%d failed=%d", again.Created, again.Unchanged, again.FailedItems())
	}
	assertConcurrentImportRows(t, st, provider, n)
}

func assertConcurrentImportRows(t *testing.T, st *store.Store, provider string, n int) {
	t.Helper()
	ctx := t.Context()
	for i := 0; i < n; i++ {
		id, err := st.FindDocument(ctx, provider, fmt.Sprintf("c-%d", i))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				t.Fatalf("document c-%d missing", i)
			}
			t.Fatalf("find c-%d: %v", i, err)
		}
		c, err := st.DocumentCounts(ctx, id)
		if err != nil {
			t.Fatalf("counts c-%d: %v", i, err)
		}
		if c.Chunks < 1 || c.Embeddings != c.Chunks {
			t.Fatalf("document c-%d chunks=%d embeddings=%d", i, c.Chunks, c.Embeddings)
		}
	}
}

func openConcurrentImportDB(t *testing.T) (*store.Store, string) {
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
	ensured, err := st.EnsureEmbeddingSet(t.Context(), "concurrency-ingest", "concurrency-ingest")
	if err != nil {
		t.Fatal(err)
	}
	if previous != ensured {
		if previous != 0 {
			t.Cleanup(func() {
				if err := st.ActivateEmbeddingSet(context.Background(), previous); err != nil {
					t.Errorf("restore active embedding set: %v", err)
				}
			})
		}
		if err := st.ActivateEmbeddingSet(t.Context(), ensured); err != nil {
			t.Fatal(err)
		}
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
	})
	return st, provider
}
