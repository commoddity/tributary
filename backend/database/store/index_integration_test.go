//go:build integration

package store

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/commoddity/tributary/backend/database/sqlc"
)

func TestIdentityIsProviderAndExternalID(t *testing.T) {
	ctx := t.Context()
	a := newProvider(t)
	b := newProvider(t)
	body := "The same harbor notes from two providers."
	idA, err := testStore.CreateDocument(ctx, textDoc(a, "shared-book", body))
	if err != nil {
		t.Fatal(err)
	}
	idB, err := testStore.CreateDocument(ctx, textDoc(b, "shared-book", body))
	if err != nil {
		t.Fatal(err)
	}
	if idA == idB {
		t.Fatalf("two providers stored one document %d", idA)
	}
	var titles int
	if err := testStore.pool.QueryRow(ctx, "SELECT count(*) FROM documents WHERE title = $1 AND id IN ($2, $3)", "Harbor notes", idA, idB).Scan(&titles); err != nil {
		t.Fatal(err)
	}
	if titles != 2 {
		t.Fatalf("documents sharing the title = %d, want 2", titles)
	}
	_, err = testStore.CreateDocument(ctx, textDoc(a, "shared-book", "A second copy from the same provider."))
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		t.Fatalf("same provider and external_id err = %v, want 23505", err)
	}
}

func TestBM25IndexesSearchText(t *testing.T) {
	ctx := t.Context()
	p := newProvider(t)
	headerOnly := textDoc(p, "header-only", "Boats waited quietly.")
	headerOnly.Chunks[0].SearchText = "article | Harbor notes | zyphermark\nBoats waited quietly."
	headerID, err := testStore.CreateDocument(ctx, headerOnly)
	if err != nil {
		t.Fatal(err)
	}
	bodyOnly := textDoc(p, "body-only", "onlyintextcolumnword")
	bodyOnly.Chunks[0].SearchText = "article | Harbor notes\nBoats waited quietly."
	bodyID, err := testStore.CreateDocument(ctx, bodyOnly)
	if err != nil {
		t.Fatal(err)
	}

	headerChunk := chunkIDs(t, headerID)[0]
	bodyChunk := chunkIDs(t, bodyID)[0]
	rows, err := testStore.SearchBM25(ctx, "zyphermark", 20)
	if err != nil {
		t.Fatal(err)
	}
	if !hasChunk(rows, headerChunk) || hasChunk(rows, bodyChunk) {
		t.Fatalf("zyphermark rows = %+v, want chunk %d only", rows, headerChunk)
	}
	rows, err = testStore.SearchBM25(ctx, "onlyintextcolumnword", 20)
	if err != nil {
		t.Fatal(err)
	}
	if hasChunk(rows, bodyChunk) || hasChunk(rows, headerChunk) {
		t.Fatalf("text-column word rows = %+v, want neither stored chunk", rows)
	}
}

func TestBM25EnglishStemmer(t *testing.T) {
	ctx := t.Context()
	var same bool
	err := testStore.pool.QueryRow(ctx, `
		SELECT ('xylophones'::pdb.simple('stemmer=english')::text[])
		    = ('xylophone'::pdb.simple('stemmer=english')::text[])
		   AND ('xylophones'::pdb.simple('stemmer=english')::text[])
		    <> ARRAY['xylophones']::text[]`).Scan(&same)
	if err != nil {
		t.Fatal(err)
	}
	if !same {
		t.Fatal("english stemmer did not fold xylophones onto xylophone")
	}

	p := newProvider(t)
	hitID, err := testStore.CreateDocument(ctx, textDoc(p, "stem-hit", "The xylophones were stored in the attic."))
	if err != nil {
		t.Fatal(err)
	}
	missID, err := testStore.CreateDocument(ctx, textDoc(p, "stem-miss", "Boats waited for the morning tide."))
	if err != nil {
		t.Fatal(err)
	}
	hitChunk, missChunk := chunkIDs(t, hitID)[0], chunkIDs(t, missID)[0]
	rows, err := testStore.SearchBM25(ctx, "xylophone", 20)
	if err != nil {
		t.Fatal(err)
	}
	if !hasChunk(rows, hitChunk) || hasChunk(rows, missChunk) {
		t.Fatalf("stem rows = %+v, want chunk %d", rows, hitChunk)
	}
}

func TestBM25TieBreaksByID(t *testing.T) {
	ctx := t.Context()
	p := newProvider(t)
	body := "tiebreaktoken sits in both passages."
	first, err := testStore.CreateDocument(ctx, textDoc(p, "tie-1", body))
	if err != nil {
		t.Fatal(err)
	}
	second, err := testStore.CreateDocument(ctx, textDoc(p, "tie-2", body))
	if err != nil {
		t.Fatal(err)
	}
	low, high := chunkIDs(t, first)[0], chunkIDs(t, second)[0]
	if low > high {
		low, high = high, low
	}
	rows, err := testStore.SearchBM25(ctx, "tiebreaktoken", 20)
	if err != nil {
		t.Fatal(err)
	}
	var got []int64
	for _, r := range rows {
		if r.ID == low || r.ID == high {
			got = append(got, r.ID)
		}
	}
	if len(got) != 2 || got[0] != low || got[1] != high {
		t.Fatalf("tie order = %v, want %d then %d", got, low, high)
	}
}

func TestSearchIndexes(t *testing.T) {
	ctx := t.Context()
	bm25 := indexDef(t, "chunks_search_idx")
	if !strings.Contains(bm25, "stemmer=english") || !strings.Contains(bm25, "search_text") {
		t.Fatalf("bm25 index = %s", bm25)
	}
	if !strings.Contains(bm25, "(id,") && !strings.Contains(bm25, "(id ") {
		t.Fatalf("bm25 index has no id tiebreaker: %s", bm25)
	}
	hnsw := indexDef(t, "chunk_embeddings_embedding_idx")
	for _, want := range []string{"USING hnsw", "halfvec_cosine_ops", "m='16'", "ef_construction='64'"} {
		if !strings.Contains(hnsw, want) {
			t.Fatalf("hnsw index = %s, missing %q", hnsw, want)
		}
	}

	var col string
	if err := testStore.pool.QueryRow(ctx, `
		SELECT format_type(atttypid, atttypmod)
		FROM pg_attribute
		WHERE attrelid = 'chunk_embeddings'::regclass AND attname = 'embedding' AND NOT attisdropped`).Scan(&col); err != nil {
		t.Fatal(err)
	}
	if col != "halfvec(1024)" {
		t.Fatalf("embedding column = %q, want halfvec(1024)", col)
	}
	var pk string
	if err := testStore.pool.QueryRow(ctx, `
		SELECT pg_get_constraintdef(oid)
		FROM pg_constraint
		WHERE conrelid = 'chunk_embeddings'::regclass AND contype = 'p'`).Scan(&pk); err != nil {
		t.Fatal(err)
	}
	if pk != "PRIMARY KEY (chunk_id, embedding_set_id)" {
		t.Fatalf("primary key = %q", pk)
	}
}

func TestEmbeddingSetConstraints(t *testing.T) {
	ctx := t.Context()
	t.Cleanup(func() {
		exec(t, "DELETE FROM embedding_sets WHERE model_id = $1", "dim-reject")
	})
	_, err := testStore.CreateEmbeddingSet(ctx, "dim-reject", 512, "reject-512")
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
		t.Fatalf("dimensions 512 err = %v, want check violation 23514", err)
	}

	var previous int64
	err = testStore.pool.QueryRow(ctx, "SELECT id FROM embedding_sets WHERE active").Scan(&previous)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal(err)
	}
	first := newEmbeddingSet(t, "active-a")
	second := newEmbeddingSet(t, "active-b")
	if previous != 0 {
		t.Cleanup(func() {
			if err := testStore.ActivateEmbeddingSet(context.Background(), previous); err != nil {
				t.Errorf("restore active embedding set: %v", err)
			}
		})
	}
	if err := testStore.ActivateEmbeddingSet(ctx, first); err != nil {
		t.Fatal(err)
	}
	_, err = testStore.pool.Exec(ctx, "UPDATE embedding_sets SET active = true WHERE id = $1", second)
	pgErr = nil
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		t.Fatalf("second active set err = %v, want 23505", err)
	}
}

func TestChunkEmbeddingKey(t *testing.T) {
	ctx := t.Context()
	// Sets are created first so their cleanup runs after the provider cascade
	// removes chunk_embeddings.
	setA := newEmbeddingSet(t, "vec-a")
	setB := newEmbeddingSet(t, "vec-b")
	p := newProvider(t)
	id, err := testStore.CreateDocument(ctx, textDoc(p, "vec-doc", "Fog rolled over the breakwater."))
	if err != nil {
		t.Fatal(err)
	}
	cid := chunkIDs(t, id)[0]
	if err := testStore.InsertChunkEmbedding(ctx, cid, setA, unitVector(0)); err != nil {
		t.Fatal(err)
	}
	err = testStore.InsertChunkEmbedding(ctx, cid, setA, unitVector(1))
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		t.Fatalf("duplicate chunk and set err = %v, want 23505", err)
	}
	if err := testStore.InsertChunkEmbedding(ctx, cid, setB, unitVector(1)); err != nil {
		t.Fatalf("same chunk in a second set: %v", err)
	}
}

func indexDef(t *testing.T, name string) string {
	t.Helper()
	var def string
	if err := testStore.pool.QueryRow(t.Context(), "SELECT indexdef FROM pg_indexes WHERE indexname = $1", name).Scan(&def); err != nil {
		t.Fatal(err)
	}
	return def
}

func hasChunk(rows []db.SearchChunksBM25Row, id int64) bool {
	for _, r := range rows {
		if r.ID == id {
			return true
		}
	}
	return false
}
