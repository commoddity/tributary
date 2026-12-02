//go:build integration

package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"

	"github.com/commoddity/tributary/internal/contract"
)

func TestFilteredBM25FillsPage(t *testing.T) {
	ctx := t.Context()
	p := newProvider(t)
	const term = "qxvbm25token"
	articles := insertKindPage(t, p, contract.KindArticle, func(i int) string {
		return "article note " + term
	})
	books := insertKindPage(t, p, contract.KindBook, func(i int) string {
		return strings.Repeat(term+" ", 40)
	})
	plain, err := testStore.SearchBM25Filtered(ctx, term, Filter{}, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(plain) != 20 || !allIn(plain, books) {
		t.Fatalf("unfiltered = %v, want 20 books", docIDs(plain))
	}
	filtered, err := testStore.SearchBM25Filtered(ctx, term, Filter{Kinds: []string{string(contract.KindArticle)}}, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(filtered) != 20 || !allIn(filtered, articles) {
		t.Fatalf("filtered = %v, want 20 articles", docIDs(filtered))
	}
	sql, args := bm25SQL(term, Filter{Kinds: []string{string(contract.KindArticle)}}, 20)
	plan := explain(t, sql, args)
	if !strings.Contains(plan, "TopKScanExecState") {
		t.Fatalf("explain missing TopKScanExecState:\n%s", plan)
	}
}

func TestFilteredVectorFillsPage(t *testing.T) {
	ctx := t.Context()
	label := make([]byte, 4)
	_, _ = rand.Read(label)
	setID := newEmbeddingSet(t, "vec"+hex.EncodeToString(label))
	p := newProvider(t)
	query := half(100, 0.6, 101, 0.8)
	other := unitVector(200)
	articles := insertKindPage(t, p, contract.KindArticle, func(i int) string {
		return fmt.Sprintf("article vector %d", i)
	})
	books := insertKindPage(t, p, contract.KindBook, func(i int) string {
		return fmt.Sprintf("book vector %d", i)
	})
	embedPage(t, articles, setID, other)
	embedPage(t, books, setID, query)
	plain, err := testStore.SearchCosineFiltered(ctx, setID, query, Filter{}, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(plain) != 20 || !allIn(plain, books) {
		t.Fatalf("unfiltered = %v, want 20 books", docIDs(plain))
	}
	filtered, err := testStore.SearchCosineFiltered(ctx, setID, query, Filter{Kinds: []string{string(contract.KindArticle)}}, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(filtered) != 20 || !allIn(filtered, articles) {
		t.Fatalf("filtered = %v, want 20 articles", docIDs(filtered))
	}
}

func insertKindPage(t *testing.T, provider string, kind contract.Kind, body func(int) string) map[int64]struct{} {
	t.Helper()
	ids := make(map[int64]struct{}, 30)
	for i := range 30 {
		text := body(i)
		external := fmt.Sprintf("%s-%02d", kind, i)
		in := textDoc(provider, external, text)
		in.Doc.Kind = kind
		in.Doc.Title = external
		in.Chunks[0].ContentHash = hashOf(external + text)
		in.Chunks[0].Header = string(kind) + " | " + external
		in.Chunks[0].SearchText = in.Chunks[0].Header + "\n" + text
		in.Chunks[0].EndChar = ptr(len([]rune(text)))
		id, err := testStore.CreateDocument(t.Context(), in)
		if err != nil {
			t.Fatal(err)
		}
		ids[id] = struct{}{}
	}
	return ids
}

func embedPage(t *testing.T, docs map[int64]struct{}, setID int64, v pgvector.HalfVector) {
	t.Helper()
	for id := range docs {
		for _, chunkID := range chunkIDs(t, id) {
			if err := testStore.InsertChunkEmbedding(t.Context(), chunkID, setID, v); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func half(i int, a float32, j int, b float32) pgvector.HalfVector {
	v := make([]float32, 1024)
	v[i] = a
	v[j] = b
	return pgvector.NewHalfVector(v)
}

func allIn(rows []CandidateRow, ids map[int64]struct{}) bool {
	if len(rows) == 0 {
		return false
	}
	for _, row := range rows {
		if _, ok := ids[row.DocumentID]; !ok {
			return false
		}
	}
	return true
}

func docIDs(rows []CandidateRow) []int64 {
	out := make([]int64, len(rows))
	for i, row := range rows {
		out[i] = row.DocumentID
	}
	return out
}

func explain(t *testing.T, sql string, args []any) string {
	t.Helper()
	rows, err := testStore.pool.Query(context.Background(), "EXPLAIN "+sql, args...)
	if err != nil {
		t.Fatal(err)
	}
	lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(lines, "\n")
}
