// Package store owns the Postgres pool, schema migrations and the
// per-document write transaction. Generated queries live in store/db.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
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

	"github.com/commoddity/tributary/internal/chunk"
	"github.com/commoddity/tributary/internal/contract"
	"github.com/commoddity/tributary/internal/store/db"
	"github.com/commoddity/tributary/migrations"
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
		for _, c := range in.Chunks {
			if err := q.InsertChunk(ctx, db.InsertChunkParams{
				DocumentID:     id,
				Ordinal:        int32(c.Ordinal),
				Header:         c.Header,
				Text:           c.Text,
				SearchText:     c.SearchText,
				TokenCount:     int32(c.TokenCount),
				ContentHash:    c.ContentHash,
				ChunkerVersion: c.ChunkerVersion,
				SectionPath:    c.SectionPath,
				SectionIndex:   int4(c.SectionIndex),
				StartChar:      int4(c.StartChar),
				EndChar:        int4(c.EndChar),
				StartMs:        bigint(c.StartMs),
				EndMs:          bigint(c.EndMs),
				SegmentStart:   int4(c.SegmentStart),
				SegmentEnd:     int4(c.SegmentEnd),
			}); err != nil {
				return fmt.Errorf("store: chunk %d: %w", c.Ordinal, err)
			}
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
func (s *Store) InsertChunkEmbedding(ctx context.Context, chunkID, embeddingSetID int64, v pgvector.HalfVector) error {
	if err := db.New(s.pool).InsertChunkEmbedding(ctx, db.InsertChunkEmbeddingParams{
		ChunkID: chunkID, EmbeddingSetID: embeddingSetID, Column3: v,
	}); err != nil {
		return fmt.Errorf("store: insert chunk embedding: %w", err)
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
	if _, err := tx.Exec(ctx, "SELECT set_config('hnsw.ef_search', $1, true)", strconv.Itoa(max(limit, efSearch))); err != nil {
		return nil, fmt.Errorf("store search: ef_search: %w", err)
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
