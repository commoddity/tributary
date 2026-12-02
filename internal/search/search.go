package search

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/pgvector/pgvector-go"
	"golang.org/x/sync/errgroup"

	"github.com/commoddity/tributary/internal/embed"
	"github.com/commoddity/tributary/internal/logx"
	"github.com/commoddity/tributary/internal/store"
)

// Retriever is the internal search surface.
type Retriever interface {
	Search(ctx context.Context, req SearchRequest) (SearchResponse, error)
}

// SearchResponse is one diversified result list.
type SearchResponse struct {
	Hits []Hit
}

// Settings are the limits for one retriever. T12 does not read rerank candidates.
type Settings struct {
	BM25Limit      int
	VectorLimit    int
	RRFK           int
	Keep           int
	MaxPerDocument int
	MaxPerSource   int
	MaxQueryBytes  int
}

// Service runs BM25 and vector search, fuses them, and diversifies the hits.
type Service struct {
	store   searchStore
	embed   queryEmbedder
	log     *slog.Logger
	options Settings
}

type searchStore interface {
	ActiveEmbeddingSet(ctx context.Context) (store.EmbeddingSet, error)
	SearchBM25Filtered(ctx context.Context, query string, f store.Filter, limit int) ([]store.CandidateRow, error)
	SearchCosineFiltered(ctx context.Context, embeddingSetID int64, v pgvector.HalfVector, f store.Filter, limit int) ([]store.CandidateRow, error)
}

type queryEmbedder interface {
	EmbedQuery(ctx context.Context, query string) ([]float32, error)
}

// New returns a retriever. log may be nil.
func New(st searchStore, em queryEmbedder, log *slog.Logger, options Settings) *Service {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Service{store: st, embed: em, log: logx.WithComponent(log.Handler(), "search"), options: options}
}

var _ Retriever = (*Service)(nil)

const shortQueryAlnum = 3

// Search validates req, fuses BM25 with vectors, and diversifies the top hits.
func (s *Service) Search(ctx context.Context, req SearchRequest) (SearchResponse, error) {
	req, err := Validate(req, s.options.MaxQueryBytes)
	if err != nil {
		s.logFailure(err)
		return SearchResponse{}, err
	}
	start := time.Now()
	filter := storeFilter(req)
	short := AlnumCount(req.Query) < shortQueryAlnum
	var bm25Rows, vectorRows []store.CandidateRow
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(2)
	g.Go(func() error {
		rows, err := s.store.SearchBM25Filtered(gctx, req.Query, filter, s.options.BM25Limit)
		if err != nil {
			return err
		}
		bm25Rows = rows
		return nil
	})
	if !short {
		g.Go(func() error {
			rows, err := s.vectorCandidates(gctx, req.Query, filter)
			if err != nil {
				return err
			}
			vectorRows = rows
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		s.logFailure(err)
		return SearchResponse{}, err
	}
	fused, err := Fuse(s.options.RRFK, toCandidates(bm25Rows), toCandidates(vectorRows))
	if err != nil {
		s.logFailure(err)
		return SearchResponse{}, err
	}
	hits := Diversify(fused, s.options.Keep, s.options.MaxPerDocument, s.options.MaxPerSource)
	s.log.Info("search",
		"took_ms", time.Since(start).Milliseconds(),
		"bm25_candidates", len(bm25Rows),
		"vector_candidates", len(vectorRows),
		"reranked", false,
		"degradation", "",
	)
	s.log.Debug("search", "query", req.Query)
	return SearchResponse{Hits: hits}, nil
}

func (s *Service) vectorCandidates(ctx context.Context, query string, filter store.Filter) ([]store.CandidateRow, error) {
	set, err := s.store.ActiveEmbeddingSet(ctx)
	if err != nil {
		return nil, err
	}
	vec, err := s.embed.EmbedQuery(ctx, query)
	if err != nil {
		return nil, err
	}
	if len(vec) != embed.Dimensions {
		return nil, fmt.Errorf("search: embedding dimensions %d", len(vec))
	}
	return s.store.SearchCosineFiltered(ctx, set.ID, pgvector.NewHalfVector(vec), filter, s.options.VectorLimit)
}

func (s *Service) logFailure(err error) {
	s.log.Info("search", "outcome", "failure", "operation", "search", "error_class", errorClass(err))
}

func errorClass(err error) string {
	var se *Error
	if errors.As(err, &se) {
		return string(se.Code)
	}
	return "internal"
}

func storeFilter(req SearchRequest) store.Filter {
	return store.Filter{
		Kinds: req.Kinds, PublishedAfter: req.PublishedAfter, PublishedBefore: req.PublishedBefore,
		Topics: req.Topics, Sources: req.Sources, Language: req.Language,
		Provider: req.Provider, DocumentIDs: req.DocumentIDs,
	}
}

func toCandidates(rows []store.CandidateRow) []Candidate {
	out := make([]Candidate, len(rows))
	for i, row := range rows {
		out[i] = Candidate{
			ChunkID: row.ChunkID, DocumentID: row.DocumentID, Score: row.Score, Ordinal: row.Ordinal,
			Provider: row.Provider, Source: row.Source, SectionPath: row.SectionPath,
			StartChar: row.StartChar, EndChar: row.EndChar, StartMS: row.StartMS, EndMS: row.EndMS,
		}
	}
	return out
}
