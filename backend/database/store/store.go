// Package store owns the Postgres pool, schema migrations and the
// per-document write transaction. Generated queries live in store/db.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver for goose
	"github.com/pgvector/pgvector-go"
	pgxvec "github.com/pgvector/pgvector-go/pgx"
	"github.com/pressly/goose/v3"

	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/migrations"
	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// ErrUnavailable reports that the database could not be reached.
var ErrUnavailable = errors.New("store: database unavailable")

// Store is a connection pool plus the queries built on it.
type Store struct {
	pool *pgxpool.Pool
	url  string
}

// Open parses databaseURL and returns a lazily connecting pool with the
// pgvector types registered on every connection.
func Open(ctx context.Context, databaseURL string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("%w: parse url", ErrUnavailable)
	}
	cfg.AfterConnect = pgxvec.RegisterTypes
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("%w: new pool", ErrUnavailable)
	}
	return &Store{pool: pool, url: databaseURL}, nil
}

// Close closes the pool.
func (s *Store) Close() { s.pool.Close() }

// Migrate applies every embedded migration that is not yet applied.
func (s *Store) Migrate(ctx context.Context) error {
	if err := s.pool.Ping(ctx); err != nil {
		return fmt.Errorf("%w: ping", ErrUnavailable)
	}
	sqlDB, err := sql.Open("pgx", s.url)
	if err != nil {
		return fmt.Errorf("%w: open", ErrUnavailable)
	}
	defer func() { _ = sqlDB.Close() }()
	p, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		return fmt.Errorf("store: migrate: %w", err)
	}
	if _, err := p.Up(ctx); err != nil {
		// A connect error carries the host and port; report it without them.
		if _, ok := errors.AsType[*pgconn.ConnectError](err); ok {
			return fmt.Errorf("%w: connect", ErrUnavailable)
		}
		return fmt.Errorf("store: migrate: %w", err)
	}
	return nil
}

// Ready reports "ok" when the database answers and every embedded migration
// is applied, "migrations_pending" when it answers but is behind, and
// "unavailable" otherwise.
func (s *Store) Ready(ctx context.Context) string {
	target, err := migrations.Target()
	if err != nil {
		return "unavailable"
	}
	if err := s.pool.Ping(ctx); err != nil {
		return readyStatus(err, nil, 0, target)
	}
	var current int64
	err = s.pool.QueryRow(ctx, "SELECT coalesce(max(version_id), 0) FROM goose_db_version WHERE is_applied").Scan(&current)
	return readyStatus(nil, err, current, target)
}

func readyStatus(pingErr, queryErr error, current, target int64) string {
	if pingErr != nil {
		return "unavailable"
	}
	if queryErr != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](queryErr); ok && pgErr.Code == "42P01" {
			return "migrations_pending"
		}
		return "unavailable"
	}
	if current == target && target > 0 {
		return "ok"
	}
	return "migrations_pending"
}

// WithinTx runs fn in one transaction and commits when fn returns nil.
func (s *Store) WithinTx(ctx context.Context, fn func(q db.Querier) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("store: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(db.New(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("store: commit: %w", err)
	}
	return nil
}

// NewDocument is a validated, normalized document and its chunks.
type NewDocument struct {
	Doc            contract.Document
	Chunks         []chunk.Chunk
	EmbeddingState string // empty stores pending_embedding
}

type word struct {
	Text    string `json:"text"`
	StartMs int64  `json:"start_ms"`
	EndMs   int64  `json:"end_ms"`
}

// CreateDocument writes the document and everything below it in one
// transaction and returns the document id.
func (s *Store) CreateDocument(ctx context.Context, in NewDocument) (int64, error) {
	d := in.Doc
	state := in.EmbeddingState
	if state == "" {
		state = "pending_embedding"
	}
	contentKind := "sections"
	if d.Segments != nil {
		contentKind = "segments"
	}
	var id int64
	err := s.WithinTx(ctx, func(q db.Querier) error {
		providerID, err := q.UpsertProvider(ctx, d.Provider)
		if err != nil {
			return fmt.Errorf("store: provider: %w", err)
		}
		sourceID, err := q.UpsertSource(ctx, db.UpsertSourceParams{
			ProviderID: providerID, ExternalID: d.Source.ID, Name: d.Source.Name, Url: d.Source.URL,
		})
		if err != nil {
			return fmt.Errorf("store: source: %w", err)
		}
		authors := d.Authors
		if authors == nil {
			authors = []string{}
		}
		id, err = q.InsertDocument(ctx, db.InsertDocumentParams{
			ProviderID:     providerID,
			ExternalID:     d.ExternalID,
			Kind:           string(d.Kind),
			ContentKind:    contentKind,
			Title:          d.Title,
			Authors:        authors,
			SourceID:       sourceID,
			PublishedAt:    pgtype.Timestamptz{Time: d.PublishedAt, Valid: true},
			UpdatedAt:      pgtype.Timestamptz{Time: d.UpdatedAt, Valid: true},
			Language:       text(d.Language),
			CanonicalUrl:   text(d.CanonicalURL),
			MediaUrl:       text(d.MediaURL),
			DurationS:      int4(d.DurationS),
			Summary:        text(d.Summary),
			EmbeddingState: state,
		})
		if err != nil {
			return fmt.Errorf("store: document: %w", err)
		}
		if err := insertSectionsSegments(ctx, q, id, d); err != nil {
			return err
		}
		if err := insertChunks(ctx, q, id, d, in.Chunks); err != nil {
			return err
		}
		for _, t := range d.Topics {
			topicID, err := q.UpsertTopic(ctx, db.UpsertTopicParams{Slug: t.Slug, Name: t.Name, Category: t.Category})
			if err != nil {
				return fmt.Errorf("store: topic %s: %w", t.Slug, err)
			}
			if err := q.InsertDocumentTopic(ctx, db.InsertDocumentTopicParams{DocumentID: id, TopicID: topicID}); err != nil {
				return fmt.Errorf("store: document topic %s: %w", t.Slug, err)
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

func insertSectionsSegments(ctx context.Context, q db.Querier, id int64, d contract.Document) error {
	for i, sec := range d.Sections {
		if err := q.InsertSection(ctx, db.InsertSectionParams{
			DocumentID: id, Ordinal: int32(i), Path: sec.Path, Title: sec.Title, Text: sec.Text,
			StartChar: int32(sec.StartChar), EndChar: int32(sec.EndChar),
		}); err != nil {
			return fmt.Errorf("store: section %d: %w", i, err)
		}
	}
	for i, seg := range d.Segments {
		words := make([]word, len(seg.Words))
		for j, w := range seg.Words {
			words[j] = word{Text: w.Text, StartMs: w.StartMs, EndMs: w.EndMs}
		}
		b, err := json.Marshal(words)
		if err != nil {
			return fmt.Errorf("store: segment %d words: %w", i, err)
		}
		if err := q.InsertSegment(ctx, db.InsertSegmentParams{
			DocumentID: id, Ordinal: int32(i), StartMs: seg.StartMs, EndMs: seg.EndMs,
			Speaker: text(seg.Speaker), Text: seg.Text, Column7: b,
		}); err != nil {
			return fmt.Errorf("store: segment %d: %w", i, err)
		}
	}
	return nil
}

func insertChunks(ctx context.Context, q db.Querier, documentID int64, doc contract.Document, chunks []chunk.Chunk) error {
	for _, c := range chunks {
		if _, err := q.InsertChunk(ctx, chunkParams(documentID, doc, c)); err != nil {
			return fmt.Errorf("store: chunk %d: %w", c.Ordinal, err)
		}
	}
	return nil
}

func chunkParams(documentID int64, doc contract.Document, c chunk.Chunk) db.InsertChunkParams {
	topics := make([]string, len(doc.Topics))
	for i, topic := range doc.Topics {
		topics[i] = topic.Slug
	}
	slices.Sort(topics)
	lang := ""
	if doc.Language != nil {
		lang = *doc.Language
	}
	return db.InsertChunkParams{
		DocumentID: documentID, Ordinal: int32(c.Ordinal), Header: c.Header, Text: c.Text,
		SearchText: c.SearchText, TokenCount: int32(c.TokenCount), ContentHash: c.ContentHash,
		ChunkerVersion: c.ChunkerVersion, SectionPath: c.SectionPath, SectionIndex: int4(c.SectionIndex),
		StartChar: int4(c.StartChar), EndChar: int4(c.EndChar), StartMs: bigint(c.StartMs),
		EndMs: bigint(c.EndMs), SegmentStart: int4(c.SegmentStart), SegmentEnd: int4(c.SegmentEnd),
		FilterKind: string(doc.Kind), FilterPublishedAt: pgtype.Timestamptz{Time: doc.PublishedAt, Valid: true},
		FilterLanguage: lang, FilterSource: doc.Source.ID, FilterProvider: doc.Provider, FilterTopics: topics,
	}
}

func insertChunksWithKeep(ctx context.Context, q db.Querier, documentID, embeddingSetID int64, doc contract.Document, chunks []chunk.Chunk, keep map[string]pgvector.HalfVector) error {
	for _, c := range chunks {
		chunkID, err := q.InsertChunk(ctx, chunkParams(documentID, doc, c))
		if err != nil {
			return fmt.Errorf("store: chunk %d: %w", c.Ordinal, err)
		}
		if v, ok := keep[c.ContentHash]; ok {
			rows, err := q.InsertChunkEmbedding(ctx, db.InsertChunkEmbeddingParams{
				ChunkID: chunkID, EmbeddingSetID: embeddingSetID, Column3: v,
			})
			if err != nil {
				return fmt.Errorf("store: chunk embedding %d: %w", c.Ordinal, err)
			}
			if rows != 1 {
				return fmt.Errorf("store: chunk embedding %d: chunk %d vanished mid-write", c.Ordinal, chunkID)
			}
		}
	}
	return nil
}

// FindDocument returns the id of a provider's document. A missing document
// wraps pgx.ErrNoRows.
func (s *Store) FindDocument(ctx context.Context, provider, externalID string) (int64, error) {
	id, err := db.New(s.pool).FindDocument(ctx, db.FindDocumentParams{Slug: provider, ExternalID: externalID})
	if err != nil {
		return 0, fmt.Errorf("store: find document: %w", err)
	}
	return id, nil
}

// DeleteDocument deletes a document and, by cascade, everything below it.
func (s *Store) DeleteDocument(ctx context.Context, id int64) error {
	if err := db.New(s.pool).DeleteDocument(ctx, id); err != nil {
		return fmt.Errorf("store: delete document: %w", err)
	}
	return nil
}

// SetEmbeddingState sets a document's embedding state.
func (s *Store) SetEmbeddingState(ctx context.Context, id int64, state string) error {
	if err := db.New(s.pool).SetEmbeddingState(ctx, db.SetEmbeddingStateParams{ID: id, EmbeddingState: state}); err != nil {
		return fmt.Errorf("store: set embedding state: %w", err)
	}
	return nil
}

// CreateEmbeddingSet records an inactive embedding set and returns its id.
func (s *Store) CreateEmbeddingSet(ctx context.Context, modelID string, dimensions int, endpointLabel string) (int64, error) {
	id, err := db.New(s.pool).InsertEmbeddingSet(ctx, db.InsertEmbeddingSetParams{
		ModelID: modelID, Dimensions: int32(dimensions), EndpointLabel: endpointLabel,
	})
	if err != nil {
		return 0, fmt.Errorf("store: create embedding set: %w", err)
	}
	return id, nil
}

// EmbeddingSet is one model and endpoint whose vectors are comparable.
type EmbeddingSet struct {
	ID            int64
	ModelID       string
	Dimensions    int
	EndpointLabel string
	CreatedAt     time.Time
	Active        bool
}

func embeddingSet(r db.EmbeddingSet) EmbeddingSet {
	return EmbeddingSet{
		ID: r.ID, ModelID: r.ModelID, Dimensions: int(r.Dimensions), EndpointLabel: r.EndpointLabel,
		CreatedAt: r.CreatedAt.Time.UTC(), Active: r.Active,
	}
}

// embeddingDimensions is the only dimension the schema accepts.
const embeddingDimensions = 1024

// EnsureEmbeddingSet returns the id of the set for (modelID, endpointLabel),
// inserting an inactive one when none exists. It never activates a set.
func (s *Store) EnsureEmbeddingSet(ctx context.Context, modelID, endpointLabel string) (int64, error) {
	if modelID == "" || endpointLabel == "" {
		return 0, errors.New("store: ensure embedding set: empty model or endpoint label")
	}
	q := db.New(s.pool)
	key := db.GetEmbeddingSetByModelEndpointParams{ModelID: modelID, EndpointLabel: endpointLabel}
	row, err := q.GetEmbeddingSetByModelEndpoint(ctx, key)
	if err == nil {
		return row.ID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("store: ensure embedding set: %w", err)
	}
	id, err := q.InsertEmbeddingSet(ctx, db.InsertEmbeddingSetParams{
		ModelID: modelID, Dimensions: embeddingDimensions, EndpointLabel: endpointLabel,
	})
	if err == nil {
		return id, nil
	}
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); !ok || pgErr.Code != "23505" {
		return 0, fmt.Errorf("store: ensure embedding set: %w", err)
	}
	// Another writer inserted the same set first.
	row, err = q.GetEmbeddingSetByModelEndpoint(ctx, key)
	if err != nil {
		return 0, fmt.Errorf("store: ensure embedding set: %w", err)
	}
	return row.ID, nil
}

// ActiveEmbeddingSet returns the active set. None active wraps pgx.ErrNoRows.
func (s *Store) ActiveEmbeddingSet(ctx context.Context) (EmbeddingSet, error) {
	row, err := db.New(s.pool).GetActiveEmbeddingSet(ctx)
	if err != nil {
		return EmbeddingSet{}, fmt.Errorf("store: active embedding set: %w", err)
	}
	return embeddingSet(row), nil
}

// ActivateEmbeddingSet makes id the only active embedding set.
func (s *Store) ActivateEmbeddingSet(ctx context.Context, id int64) error {
	return s.WithinTx(ctx, func(q db.Querier) error {
		if err := q.ClearActiveEmbeddingSets(ctx); err != nil {
			return fmt.Errorf("store: clear active embedding sets: %w", err)
		}
		n, err := q.ActivateEmbeddingSet(ctx, id)
		if err != nil {
			return fmt.Errorf("store: activate embedding set: %w", err)
		}
		if n == 0 {
			return fmt.Errorf("store: activate embedding set %d: %w", id, pgx.ErrNoRows)
		}
		return nil
	})
}

// InsertChunkEmbedding stores one chunk's vector in an embedding set.
//
// The insert is an INSERT … SELECT, so a chunk id that does not exist writes
// zero rows and PostgreSQL still reports success. That is a real failure — the
// caller believes a vector is stored and the search later returns fewer rows
// than expected — so it is reported rather than ignored.
func (s *Store) InsertChunkEmbedding(ctx context.Context, chunkID, embeddingSetID int64, v pgvector.HalfVector) error {
	rows, err := db.New(s.pool).InsertChunkEmbedding(ctx, db.InsertChunkEmbeddingParams{
		ChunkID: chunkID, EmbeddingSetID: embeddingSetID, Column3: v,
	})
	if err != nil {
		return fmt.Errorf("store: insert chunk embedding: %w", err)
	}
	if rows != 1 {
		return fmt.Errorf("store: insert chunk embedding: chunk %d does not exist", chunkID)
	}
	return nil
}

var errLimit = errors.New("store search: limit")

// SearchBM25 returns chunks matching any term of query, best first.
func (s *Store) SearchBM25(ctx context.Context, query string, limit int) ([]db.SearchChunksBM25Row, error) {
	if limit < 1 {
		return nil, errLimit
	}
	rows, err := db.New(s.pool).SearchChunksBM25(ctx, db.SearchChunksBM25Params{SearchText: query, Limit: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("store search: bm25: %w", err)
	}
	return rows, nil
}

// vectorScanExec is the part of a transaction the vector-scan settings need, so the
// statements are testable without a database.
type vectorScanExec interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// applyVectorScanSettings configures pgvector for a nearest-neighbour scan of one
// embedding set.
//
// All three settings are needed together, and none is a tuning preference:
//
//   - ef_search sizes the initial candidate window.
//   - iterative_scan makes the scan keep walking when the `embedding_set_id` filter
//     rejects a candidate. HNSW post-filters, so without it the scan stops after
//     ef_search rows taken from the whole table and the filter can discard all of them —
//     a set holding hundreds of rows comes back short, or empty.
//   - max_scan_tuples bounds that continued walk, so a filter that matches almost
//     nothing cannot read the table to the end.
//
// One function for every call site because two implementations of this lookup had already
// drifted: SearchCosineFiltered set iterative_scan and SearchCosine did not, and the
// unguarded one is what returned fewer rows than its set held on a CI run.
func applyVectorScanSettings(ctx context.Context, tx vectorScanExec, efSearch int) error {
	if _, err := tx.Exec(ctx, "SELECT set_config('hnsw.ef_search', $1, true)", strconv.Itoa(efSearch)); err != nil {
		return fmt.Errorf("store search: ef_search: %w", err)
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('hnsw.iterative_scan', 'relaxed_order', true)"); err != nil {
		return fmt.Errorf("store search: iterative_scan: %w", err)
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('hnsw.max_scan_tuples', '1000000', true)"); err != nil {
		return fmt.Errorf("store search: max_scan_tuples: %w", err)
	}
	return nil
}

// SearchCosine returns the chunks nearest v in one embedding set, nearest first.
func (s *Store) SearchCosine(ctx context.Context, embeddingSetID int64, v pgvector.HalfVector, limit int) ([]db.SearchChunksByCosineRow, error) {
	if limit < 1 {
		return nil, errLimit
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("store search: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := applyVectorScanSettings(ctx, tx, max(limit, efSearch)); err != nil {
		return nil, err
	}
	rows, err := db.New(tx).SearchChunksByCosine(ctx, db.SearchChunksByCosineParams{
		Column1: v, EmbeddingSetID: embeddingSetID, Limit: int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("store search: cosine: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("store search: commit: %w", err)
	}
	return rows, nil
}

func text(p *string) pgtype.Text {
	if p == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *p, Valid: true}
}

func int4(p *int) pgtype.Int4 {
	if p == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*p), Valid: true}
}

func bigint(p *int64) pgtype.Int8 {
	if p == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *p, Valid: true}
}

// efSearch is pgvector's default hnsw.ef_search, which also caps result rows.
const efSearch = 40

// StoredChunk is one chunk row's id, ordinal, and content hash.
type StoredChunk struct {
	ID          int64
	Ordinal     int32
	ContentHash string
}

// ChunkVector pairs a content hash with its stored embedding.
type ChunkVector struct {
	ContentHash string
	Embedding   pgvector.HalfVector
}

// DocumentMeta is document metadata plus source and topics for comparisons.
type DocumentMeta struct {
	Kind           contract.Kind
	ContentKind    string
	Title          string
	Authors        []string
	Source         contract.Source
	PublishedAt    time.Time
	UpdatedAt      time.Time
	Language       *string
	CanonicalURL   *string
	MediaURL       *string
	DurationS      *int
	Summary        *string
	EmbeddingState string
	Topics         []contract.Topic
}

// ExternalRef is a provider document's external id and row id.
type ExternalRef struct {
	ExternalID string
	ID         int64
}

// Counts holds row counts below one document.
type Counts struct {
	Sections, Segments, Chunks, Embeddings int64
}

// IngestRun is one batch ingest run and its items.
type IngestRun struct {
	ID         int64
	Status     string
	StartedAt  time.Time
	FinishedAt *time.Time
	Items      []IngestRunItem
}

// IngestRunItem is one document outcome inside a run.
type IngestRunItem struct {
	ProviderSlug string
	ExternalID   string
	DocumentID   *int64
	Outcome      string
}

// ListChunks returns chunks for a document ordered by ordinal.
func (s *Store) ListChunks(ctx context.Context, documentID int64) ([]StoredChunk, error) {
	rows, err := db.New(s.pool).ListChunksByDocument(ctx, documentID)
	if err != nil {
		return nil, fmt.Errorf("store: list chunks: %w", err)
	}
	out := make([]StoredChunk, len(rows))
	for i, r := range rows {
		out[i] = StoredChunk{ID: r.ID, Ordinal: r.Ordinal, ContentHash: r.ContentHash}
	}
	return out, nil
}

// ListChunkVectors returns embeddings for chunks that have one in the set.
func (s *Store) ListChunkVectors(ctx context.Context, documentID, embeddingSetID int64) ([]ChunkVector, error) {
	rows, err := db.New(s.pool).ListChunkVectorsByDocument(ctx, db.ListChunkVectorsByDocumentParams{
		DocumentID: documentID, EmbeddingSetID: embeddingSetID,
	})
	if err != nil {
		return nil, fmt.Errorf("store: list chunk vectors: %w", err)
	}
	out := make([]ChunkVector, len(rows))
	for i, r := range rows {
		out[i] = ChunkVector{ContentHash: r.ContentHash, Embedding: r.Embedding}
	}
	return out, nil
}

// GetDocumentMeta loads metadata, source fields, and topics for a document.
func (s *Store) GetDocumentMeta(ctx context.Context, id int64) (DocumentMeta, error) {
	q := db.New(s.pool)
	row, err := q.GetDocumentMeta(ctx, id)
	if err != nil {
		return DocumentMeta{}, fmt.Errorf("store: get document meta: %w", err)
	}
	topicRows, err := q.ListDocumentTopics(ctx, id)
	if err != nil {
		return DocumentMeta{}, fmt.Errorf("store: list document topics: %w", err)
	}
	topics := make([]contract.Topic, len(topicRows))
	for i, t := range topicRows {
		topics[i] = contract.Topic{Slug: t.Slug, Name: t.Name, Category: t.Category}
	}
	return DocumentMeta{
		Kind:           contract.Kind(row.Kind),
		ContentKind:    row.ContentKind,
		Title:          row.Title,
		Authors:        row.Authors,
		Source:         contract.Source{ID: row.ExternalID, Name: row.Name, URL: row.Url},
		PublishedAt:    row.PublishedAt.Time.UTC(),
		UpdatedAt:      row.UpdatedAt.Time.UTC(),
		Language:       textPtr(row.Language),
		CanonicalURL:   textPtr(row.CanonicalUrl),
		MediaURL:       textPtr(row.MediaUrl),
		DurationS:      int4Ptr(row.DurationS),
		Summary:        textPtr(row.Summary),
		EmbeddingState: row.EmbeddingState,
		Topics:         topics,
	}, nil
}

func textPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

func int4Ptr(i pgtype.Int4) *int {
	if !i.Valid {
		return nil
	}
	v := int(i.Int32)
	return &v
}

// UpdateDocumentMeta updates metadata and topics without touching content rows.
func (s *Store) UpdateDocumentMeta(ctx context.Context, id int64, doc contract.Document, embeddingState string) error {
	contentKind := "sections"
	if doc.Segments != nil {
		contentKind = "segments"
	}
	authors := doc.Authors
	if authors == nil {
		authors = []string{}
	}
	return s.WithinTx(ctx, func(q db.Querier) error {
		providerID, err := q.UpsertProvider(ctx, doc.Provider)
		if err != nil {
			return fmt.Errorf("store: provider: %w", err)
		}
		sourceID, err := q.UpsertSource(ctx, db.UpsertSourceParams{
			ProviderID: providerID, ExternalID: doc.Source.ID, Name: doc.Source.Name, Url: doc.Source.URL,
		})
		if err != nil {
			return fmt.Errorf("store: source: %w", err)
		}
		if err := q.UpdateDocument(ctx, db.UpdateDocumentParams{
			ID: id, Kind: string(doc.Kind), ContentKind: contentKind, Title: doc.Title, Authors: authors,
			SourceID: sourceID, PublishedAt: pgtype.Timestamptz{Time: doc.PublishedAt, Valid: true},
			UpdatedAt: pgtype.Timestamptz{Time: doc.UpdatedAt, Valid: true}, Language: text(doc.Language),
			CanonicalUrl: text(doc.CanonicalURL), MediaUrl: text(doc.MediaURL), DurationS: int4(doc.DurationS),
			Summary: text(doc.Summary), EmbeddingState: embeddingState,
		}); err != nil {
			return fmt.Errorf("store: update document: %w", err)
		}
		if err := q.DeleteDocumentTopicsByDocument(ctx, id); err != nil {
			return fmt.Errorf("store: delete document topics: %w", err)
		}
		for _, t := range doc.Topics {
			topicID, err := q.UpsertTopic(ctx, db.UpsertTopicParams{Slug: t.Slug, Name: t.Name, Category: t.Category})
			if err != nil {
				return fmt.Errorf("store: topic %s: %w", t.Slug, err)
			}
			if err := q.InsertDocumentTopic(ctx, db.InsertDocumentTopicParams{DocumentID: id, TopicID: topicID}); err != nil {
				return fmt.Errorf("store: document topic %s: %w", t.Slug, err)
			}
		}
		if err := q.UpdateChunkFilters(ctx, id); err != nil {
			return fmt.Errorf("store: update chunk filters: %w", err)
		}
		if err := q.UpdateEmbeddingFilters(ctx, id); err != nil {
			return fmt.Errorf("store: update embedding filters: %w", err)
		}
		return nil
	})
}

// ReplaceDocumentContent replaces sections, segments, and chunks; copies vectors from keep.
func (s *Store) ReplaceDocumentContent(ctx context.Context, id int64, in NewDocument, keep map[string]pgvector.HalfVector, embeddingSetID int64) error {
	d := in.Doc
	state := in.EmbeddingState
	if state == "" {
		state = "pending_embedding"
	}
	contentKind := "sections"
	if d.Segments != nil {
		contentKind = "segments"
	}
	authors := d.Authors
	if authors == nil {
		authors = []string{}
	}
	return s.WithinTx(ctx, func(q db.Querier) error {
		providerID, err := q.UpsertProvider(ctx, d.Provider)
		if err != nil {
			return fmt.Errorf("store: provider: %w", err)
		}
		sourceID, err := q.UpsertSource(ctx, db.UpsertSourceParams{
			ProviderID: providerID, ExternalID: d.Source.ID, Name: d.Source.Name, Url: d.Source.URL,
		})
		if err != nil {
			return fmt.Errorf("store: source: %w", err)
		}
		if err := q.UpdateDocument(ctx, db.UpdateDocumentParams{
			ID: id, Kind: string(d.Kind), ContentKind: contentKind, Title: d.Title, Authors: authors,
			SourceID: sourceID, PublishedAt: pgtype.Timestamptz{Time: d.PublishedAt, Valid: true},
			UpdatedAt: pgtype.Timestamptz{Time: d.UpdatedAt, Valid: true}, Language: text(d.Language),
			CanonicalUrl: text(d.CanonicalURL), MediaUrl: text(d.MediaURL), DurationS: int4(d.DurationS),
			Summary: text(d.Summary), EmbeddingState: state,
		}); err != nil {
			return fmt.Errorf("store: update document: %w", err)
		}
		if err := q.DeleteChunksByDocument(ctx, id); err != nil {
			return fmt.Errorf("store: delete chunks: %w", err)
		}
		if err := q.DeleteSectionsByDocument(ctx, id); err != nil {
			return fmt.Errorf("store: delete sections: %w", err)
		}
		if err := q.DeleteSegmentsByDocument(ctx, id); err != nil {
			return fmt.Errorf("store: delete segments: %w", err)
		}
		if err := q.DeleteDocumentTopicsByDocument(ctx, id); err != nil {
			return fmt.Errorf("store: delete document topics: %w", err)
		}
		if err := insertSectionsSegments(ctx, q, id, d); err != nil {
			return err
		}
		if err := insertChunksWithKeep(ctx, q, id, embeddingSetID, d, in.Chunks, keep); err != nil {
			return err
		}
		for _, t := range d.Topics {
			topicID, err := q.UpsertTopic(ctx, db.UpsertTopicParams{Slug: t.Slug, Name: t.Name, Category: t.Category})
			if err != nil {
				return fmt.Errorf("store: topic %s: %w", t.Slug, err)
			}
			if err := q.InsertDocumentTopic(ctx, db.InsertDocumentTopicParams{DocumentID: id, TopicID: topicID}); err != nil {
				return fmt.Errorf("store: document topic %s: %w", t.Slug, err)
			}
		}
		return nil
	})
}

// ListExternalIDs returns every document id for a provider.
func (s *Store) ListExternalIDs(ctx context.Context, provider string) ([]ExternalRef, error) {
	rows, err := db.New(s.pool).ListExternalIDsByProvider(ctx, provider)
	if err != nil {
		return nil, fmt.Errorf("store: list external ids: %w", err)
	}
	out := make([]ExternalRef, len(rows))
	for i, r := range rows {
		out[i] = ExternalRef{ExternalID: r.ExternalID, ID: r.ID}
	}
	return out, nil
}

// DocumentCounts returns section, segment, chunk and embedding counts.
func (s *Store) DocumentCounts(ctx context.Context, id int64) (Counts, error) {
	q := db.New(s.pool)
	var c Counts
	var err error
	if c.Sections, err = q.CountSectionsByDocument(ctx, id); err != nil {
		return Counts{}, fmt.Errorf("store: count sections: %w", err)
	}
	if c.Segments, err = q.CountSegmentsByDocument(ctx, id); err != nil {
		return Counts{}, fmt.Errorf("store: count segments: %w", err)
	}
	if c.Chunks, err = q.CountChunksByDocument(ctx, id); err != nil {
		return Counts{}, fmt.Errorf("store: count chunks: %w", err)
	}
	if c.Embeddings, err = q.CountEmbeddingsByDocument(ctx, id); err != nil {
		return Counts{}, fmt.Errorf("store: count embeddings: %w", err)
	}
	return c, nil
}

// InsertRun starts an ingest run and returns its id.
func (s *Store) InsertRun(ctx context.Context, status string) (int64, error) {
	id, err := db.New(s.pool).InsertIngestRun(ctx, status)
	if err != nil {
		return 0, fmt.Errorf("store: insert run: %w", err)
	}
	return id, nil
}

// FinishRun sets the run status and finished_at.
func (s *Store) FinishRun(ctx context.Context, id int64, status string) error {
	if err := db.New(s.pool).FinishIngestRun(ctx, db.FinishIngestRunParams{ID: id, Status: status}); err != nil {
		return fmt.Errorf("store: finish run: %w", err)
	}
	return nil
}

// InsertRunItem records one document outcome in a run.
func (s *Store) InsertRunItem(ctx context.Context, runID int64, providerSlug, externalID, outcome string, documentID *int64) error {
	var docID pgtype.Int8
	if documentID != nil {
		docID = pgtype.Int8{Int64: *documentID, Valid: true}
	}
	if _, err := db.New(s.pool).InsertIngestRunItem(ctx, db.InsertIngestRunItemParams{
		IngestRunID: runID, ProviderSlug: providerSlug, ExternalID: externalID, DocumentID: docID, Outcome: outcome,
	}); err != nil {
		return fmt.Errorf("store: insert run item: %w", err)
	}
	return nil
}

// GetRun loads a run and its items.
func (s *Store) GetRun(ctx context.Context, id int64) (IngestRun, error) {
	q := db.New(s.pool)
	row, err := q.GetIngestRun(ctx, id)
	if err != nil {
		return IngestRun{}, fmt.Errorf("store: get run: %w", err)
	}
	itemRows, err := q.ListIngestRunItems(ctx, id)
	if err != nil {
		return IngestRun{}, fmt.Errorf("store: list run items: %w", err)
	}
	run := IngestRun{
		ID: id, Status: row.Status, StartedAt: row.StartedAt.Time.UTC(),
	}
	if row.FinishedAt.Valid {
		t := row.FinishedAt.Time.UTC()
		run.FinishedAt = &t
	}
	run.Items = make([]IngestRunItem, len(itemRows))
	for i, it := range itemRows {
		var docID *int64
		if it.DocumentID.Valid {
			v := it.DocumentID.Int64
			docID = &v
		}
		run.Items[i] = IngestRunItem{
			ProviderSlug: it.ProviderSlug, ExternalID: it.ExternalID, DocumentID: docID, Outcome: it.Outcome,
		}
	}
	return run, nil
}
