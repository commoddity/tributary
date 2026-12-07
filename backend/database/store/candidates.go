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

	"github.com/commoddity/tributary/backend/chunk"
	db "github.com/commoddity/tributary/backend/database/sqlc"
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
	// ProseOnly excludes chunks belonging to navigational apparatus: an index, a
	// table of contents, a bibliography.
	//
	// The exclusion is applied here rather than only at ingest so a corpus that
	// was imported before the rule existed still benefits. A book's index names
	// every term a question could contain and can never answer one, and it
	// outranked the argument for exactly the term-heavy questions a reader asks.
	// Set by the research harvest and by anything else that wants passages a
	// person could cite.
	ProseOnly bool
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
	// The join exists for the prose filter, which reads section_path: that column
	// is on chunks, not on chunk_embeddings. It is only added when needed, so the
	// common path stays one table.
	source := "chunk_embeddings"
	if f.ProseOnly {
		source = "chunk_embeddings e JOIN chunks c ON c.id = e.chunk_id"
	}
	fmt.Fprintf(&b, `WITH r AS MATERIALIZED (
  SELECT %s AS chunk_id, (embedding <=> $1::halfvec(1024))::float8 AS distance
  FROM %s
  WHERE embedding_set_id = $2`, chunkIDColumn(f.ProseOnly), source)
	n := writeFiltersFor(&b, &args, 3, f, f.ProseOnly)
	fmt.Fprintf(&b, `
  ORDER BY embedding <=> $1::halfvec(1024)
  LIMIT $%d
)
SELECT chunk_id, distance FROM r ORDER BY distance + 0, chunk_id`, n)
	args = append(args, int32(limit))
	return b.String(), args
}

// chunkIDColumn is how the vector query names a chunk id. The joined form has to
// qualify it, because `chunk_id` would otherwise be ambiguous.
func chunkIDColumn(joined bool) string {
	if joined {
		return "e.chunk_id"
	}
	return "chunk_id"
}

// writeFilters writes the shared predicates. See writeFiltersFor.
func writeFilters(b *strings.Builder, args *[]any, n int, f Filter) int {
	return writeFiltersFor(b, args, n, f, false)
}

// writeFiltersFor writes the filter predicates for one query shape.
//
// joined says the FROM clause has a chunks table aliased `c`, which only the
// vector query needs and only for prose filtering. The denormalised filter_*
// columns exist on both tables; section_path exists only on chunks.
func writeFiltersFor(b *strings.Builder, args *[]any, n int, f Filter, joined bool) int {
	// The joined form has a chunks alias `c` for prose filtering, which makes the
	// denormalised filter_* columns (present on both tables) ambiguous. One
	// prefix, applied to every predicate, is safer than remembering which
	// columns collide.
	col := ""
	if joined {
		col = "e."
	}
	if len(f.Kinds) > 0 {
		fmt.Fprintf(b, "\nAND %sfilter_kind = ANY($%d::text[])", col, n)
		*args = append(*args, f.Kinds)
		n++
	}
	if f.PublishedAfter != nil {
		fmt.Fprintf(b, "\nAND %sfilter_published_at >= $%d::timestamptz", col, n)
		*args = append(*args, *f.PublishedAfter)
		n++
	}
	if f.PublishedBefore != nil {
		fmt.Fprintf(b, "\nAND %sfilter_published_at <= $%d::timestamptz", col, n)
		*args = append(*args, *f.PublishedBefore)
		n++
	}
	for _, slug := range f.Topics {
		fmt.Fprintf(b, "\nAND $%d::text = ANY(%sfilter_topics)", n, col)
		*args = append(*args, slug)
		n++
	}
	if len(f.Sources) > 0 {
		fmt.Fprintf(b, "\nAND %sfilter_source = ANY($%d::text[])", col, n)
		*args = append(*args, f.Sources)
		n++
	}
	if f.Language != "" {
		fmt.Fprintf(b, "\nAND %sfilter_language = $%d", col, n)
		*args = append(*args, f.Language)
		n++
	}
	if f.Provider != "" {
		fmt.Fprintf(b, "\nAND %sfilter_provider = $%d", col, n)
		*args = append(*args, f.Provider)
		n++
	}
	if len(f.DocumentIDs) > 0 {
		fmt.Fprintf(b, "\nAND %sdocument_id = ANY($%d::bigint[])", col, n)
		*args = append(*args, f.DocumentIDs)
		n++
	}
	if f.ProseOnly {
		// Exclude navigational apparatus and label-sized chunks.
		//
		// Two rules, both mirroring chunk.IsProseChunk:
		//  - the last section-path element names apparatus (Index, Contents,
		//    Bibliography), or is an unread placeholder heading ("section 5");
		//  - the chunk is shorter than MinProseChars, which is how a title page
		//    and a dedication are caught. Short text also has a structural
		//    advantage in BM25, because the score is normalised by length, which
		//    is how a 46-character title page outranked a 2,000-character
		//    argument.
		//
		// Applied at query time as well as at ingest so a corpus imported before
		// the rule existed still benefits. The title list is imported from
		// internal/chunk so the halves cannot drift apart.
		sectionPrefix, textCol := "", "text"
		if joined {
			sectionPrefix, textCol = "c.", "c.text"
		}
		// Build the leaf expression once and reuse it, so the parens cannot drift.
		leaf := fmt.Sprintf(
			"lower(btrim(coalesce(%[1]ssection_path[array_length(%[1]ssection_path, 1)], ''), ' .:;,-'))",
			sectionPrefix,
		)
		fmt.Fprintf(b, `
AND NOT (%[1]s = ANY($%[2]d::text[]) OR %[1]s ~ '^section [0-9]+$')
AND length(%[3]s) >= $%[4]d`, leaf, n, textCol, n+1)
		*args = append(*args, chunk.NonProseTitles(), int32(chunk.MinProseChars))
		n += 2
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
