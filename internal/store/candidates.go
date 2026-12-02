package store

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/pgvector/pgvector-go"

	"github.com/commoddity/tributary/internal/store/db"
)

// Filter narrows candidate queries. Empty fields are omitted from the SQL.
type Filter struct {
	Kinds           []string
	PublishedAfter  *time.Time
	PublishedBefore *time.Time
	Topics          []string
	Sources         []string
	Language        string
	Provider        string
	DocumentIDs     []int64
}

// CandidateRow is one BM25 or vector hit in scan order, with its locator.
type CandidateRow struct {
	ChunkID     int64
	DocumentID  int64
	Score       float64
	Ordinal     int
	Provider    string
	Source      string
	SectionPath []string
	StartChar   *int
	EndChar     *int
	StartMS     *int64
	EndMS       *int64
}

func bm25SQL(query string, f Filter, limit int) (string, []any) {
	args := []any{query}
	var b strings.Builder
	b.WriteString(`SELECT id, document_id, pdb.score(id)::float8 AS score
FROM chunks
WHERE search_text ||| $1`)
	n := writeFilters(&b, &args, 2, f)
	fmt.Fprintf(&b, "\nORDER BY pdb.score(id) DESC, id LIMIT $%d", n)
	args = append(args, int32(limit))
	return b.String(), args
}

func vectorSQL(v pgvector.HalfVector, setID int64, f Filter, limit int) (string, []any) {
	args := []any{v, setID}
	var b strings.Builder
	b.WriteString(`WITH r AS MATERIALIZED (
  SELECT chunk_id, (embedding <=> $1::halfvec(1024))::float8 AS distance
  FROM chunk_embeddings
  WHERE embedding_set_id = $2`)
	n := writeFilters(&b, &args, 3, f)
	fmt.Fprintf(&b, `
  ORDER BY embedding <=> $1::halfvec(1024)
  LIMIT $%d
)
SELECT chunk_id, distance FROM r ORDER BY distance + 0, chunk_id`, n)
	args = append(args, int32(limit))
	return b.String(), args
}

func writeFilters(b *strings.Builder, args *[]any, n int, f Filter) int {
	if len(f.Kinds) > 0 {
		fmt.Fprintf(b, "\nAND filter_kind = ANY($%d::text[])", n)
		*args = append(*args, f.Kinds)
		n++
	}
	if f.PublishedAfter != nil {
		fmt.Fprintf(b, "\nAND filter_published_at >= $%d::timestamptz", n)
		*args = append(*args, *f.PublishedAfter)
		n++
	}
	if f.PublishedBefore != nil {
		fmt.Fprintf(b, "\nAND filter_published_at <= $%d::timestamptz", n)
		*args = append(*args, *f.PublishedBefore)
		n++
	}
	for _, slug := range f.Topics {
		fmt.Fprintf(b, "\nAND $%d::text = ANY(filter_topics)", n)
		*args = append(*args, slug)
		n++
	}
	if len(f.Sources) > 0 {
		fmt.Fprintf(b, "\nAND filter_source = ANY($%d::text[])", n)
		*args = append(*args, f.Sources)
		n++
	}
	if f.Language != "" {
		fmt.Fprintf(b, "\nAND filter_language = $%d", n)
		*args = append(*args, f.Language)
		n++
	}
	if f.Provider != "" {
		fmt.Fprintf(b, "\nAND filter_provider = $%d", n)
		*args = append(*args, f.Provider)
		n++
	}
	if len(f.DocumentIDs) > 0 {
		fmt.Fprintf(b, "\nAND document_id = ANY($%d::bigint[])", n)
		*args = append(*args, f.DocumentIDs)
		n++
	}
	return n
}

// SearchBM25Filtered returns BM25 candidates with locators, best score first.
func (s *Store) SearchBM25Filtered(ctx context.Context, query string, f Filter, limit int) ([]CandidateRow, error) {
	if limit < 1 {
		return nil, errLimit
	}
	statement, args := bm25SQL(query, f, limit)
	hits, err := scanScores(ctx, s.pool, statement, args, true)
	if err != nil {
		return nil, fmt.Errorf("store search: bm25: %w", err)
	}
	rows, err := locate(ctx, db.New(s.pool), hits)
	if err != nil {
		return nil, fmt.Errorf("store search: bm25: %w", err)
	}
	return rows, nil
}

// SearchCosineFiltered returns nearest chunks in one embedding set.
func (s *Store) SearchCosineFiltered(ctx context.Context, embeddingSetID int64, v pgvector.HalfVector, f Filter, limit int) ([]CandidateRow, error) {
	if limit < 1 {
		return nil, errLimit
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("store search: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SELECT set_config('hnsw.ef_search', $1, true)", strconv.Itoa(limit)); err != nil {
		return nil, fmt.Errorf("store search: ef_search: %w", err)
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('hnsw.iterative_scan', 'relaxed_order', true)"); err != nil {
		return nil, fmt.Errorf("store search: iterative_scan: %w", err)
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('hnsw.max_scan_tuples', '1000000', true)"); err != nil {
		return nil, fmt.Errorf("store search: max_scan_tuples: %w", err)
	}
	statement, args := vectorSQL(v, embeddingSetID, f, limit)
	hits, err := scanScores(ctx, tx, statement, args, false)
	if err != nil {
		return nil, fmt.Errorf("store search: cosine: %w", err)
	}
	rows, err := locate(ctx, db.New(tx), hits)
	if err != nil {
		return nil, fmt.Errorf("store search: cosine: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("store search: commit: %w", err)
	}
	return rows, nil
}

type scoredHit struct {
	id    int64
	score float64
}

type rowQuery interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func scanScores(ctx context.Context, q rowQuery, statement string, args []any, withDoc bool) ([]scoredHit, error) {
	pgRows, err := q.Query(ctx, statement, args...)
	if err != nil {
		return nil, err
	}
	defer pgRows.Close()
	hits := make([]scoredHit, 0)
	for pgRows.Next() {
		var hit scoredHit
		var err error
		if withDoc {
			var doc int64
			err = pgRows.Scan(&hit.id, &doc, &hit.score)
		} else {
			err = pgRows.Scan(&hit.id, &hit.score)
		}
		if err != nil {
			return nil, err
		}
		hits = append(hits, hit)
	}
	if err := pgRows.Err(); err != nil {
		return nil, err
	}
	return hits, nil
}

func locate(ctx context.Context, q db.Querier, hits []scoredHit) ([]CandidateRow, error) {
	if len(hits) == 0 {
		return []CandidateRow{}, nil
	}
	ids := make([]int64, len(hits))
	for i, hit := range hits {
		ids[i] = hit.id
	}
	located, err := q.ListChunksByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]db.ListChunksByIDsRow, len(located))
	for _, row := range located {
		byID[row.ID] = row
	}
	out := make([]CandidateRow, 0, len(hits))
	for _, hit := range hits {
		row, ok := byID[hit.id]
		if !ok {
			return nil, fmt.Errorf("missing chunk %d", hit.id)
		}
		out = append(out, CandidateRow{
			ChunkID: row.ID, DocumentID: row.DocumentID, Score: hit.score, Ordinal: int(row.Ordinal),
			Provider: row.FilterProvider, Source: row.FilterSource,
			SectionPath: append([]string(nil), row.SectionPath...),
			StartChar:   int4Ptr(row.StartChar), EndChar: int4Ptr(row.EndChar),
			StartMS: int8Ptr(row.StartMs), EndMS: int8Ptr(row.EndMs),
		})
	}
	return out, nil
}

func int8Ptr(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	n := v.Int64
	return &n
}
