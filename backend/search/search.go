package search

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"
	"golang.org/x/sync/errgroup"

	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/embed"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/rerank"
)

// Retriever is the internal search surface.
type Retriever interface {
	Search(ctx context.Context, req SearchRequest) (SearchResponse, error)
	Fetch(ctx context.Context, req FetchRequest) (FetchResult, error)
	Expand(ctx context.Context, chunkID int64) (reading.Unit, error)
	// ExpandWhole returns the chunk's parent text without clipping it to the
	// reading cap, together with its token count, so a caller assembling a
	// bounded prompt can decide whether to include it. Expand keeps its
	// single-unit cap because it serves clients that display one passage.
	ExpandWhole(ctx context.Context, chunkID int64) (reading.Unit, int, error)
	ListFacets(ctx context.Context) (Facets, error)
}

// SearchResponse is one diversified result list.
type SearchResponse struct {
	Hits     []Hit
	Warnings []string
	Reranked bool
	TookMS   int64
}

// Settings are the limits for one retriever.
type Settings struct {
	BM25Limit        int
	VectorLimit      int
	RRFK             int
	Keep             int
	MaxPerDocument   int
	MaxPerSource     int
	MaxQueryBytes    int
	TranscriptPad    time.Duration
	OmitReaderLink   bool
	DenyHosts        []string
	RerankCandidates int
	RerankTimeout    time.Duration
	Reranker         rerank.Reranker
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
	GetReadingChunk(ctx context.Context, id int64) (store.ReadingChunk, error)
	ListReadingSections(ctx context.Context, documentID int64) ([]store.ReadingSection, error)
	ListReadingSegments(ctx context.Context, documentID int64) ([]store.ReadingSegment, error)
	ListChunkTexts(ctx context.Context, ids []int64) ([]store.ChunkText, error)
	GetDocumentMeta(ctx context.Context, id int64) (store.DocumentMeta, error)
	CountDocuments(ctx context.Context) (int64, error)
	FacetTopics(ctx context.Context) ([]store.TopicFacet, error)
	FacetSources(ctx context.Context) ([]store.SourceFacet, error)
	FacetKinds(ctx context.Context) ([]store.KindFacet, error)
	FacetMonths(ctx context.Context) ([]store.MonthFacet, error)
}

// suggestionFacets is the optional half of the store that the suggestion writer uses.
//
// Separate from `searchStore` so every test fake in this package does not have to implement
// it: a store without it simply reports no authors, and the prompt falls back to topics.
type suggestionFacets interface {
	FacetAuthors(ctx context.Context) ([]store.AuthorFacet, error)
	FacetFoundational(ctx context.Context) ([]store.FoundationalFacet, error)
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

// rerankMinimumCandidates is the fused-list size below which the reranker is
// skipped. A few dozen rows cost about two cents per thousand requests at the
// default window, and reordering fewer than this buys nothing a reader notices
// while still billing every passage twice.
const rerankMinimumCandidates = 20

// Search validates req, fuses BM25 with vectors, and diversifies the top hits.
func (s *Service) Search(ctx context.Context, req SearchRequest) (SearchResponse, error) {
	req, err := Validate(req, s.options.MaxQueryBytes)
	if err != nil {
		s.logFailure(err)
		return SearchResponse{}, err
	}
	// A request that lifts the per-document cap also needs a wider keep, or the
	// extra passages of one document are pruned before they reach the caller:
	// keep is the size of the diversified list, and it defaults to 12 because a
	// broad query wants a dozen documents, not sixty chunks of one.
	keep := s.options.Keep
	maxPerDocument := s.options.MaxPerDocument
	maxPerSource := s.options.MaxPerSource
	if req.MaxPerDocument != 0 {
		maxPerDocument = req.MaxPerDocument
		if maxPerDocument <= 0 {
			if req.Limit > keep {
				keep = req.Limit
			}
			// A scoped request reads one work, and one work is by definition one
			// source. Leaving the source cap in place limited a 410-chunk book to
			// four passages *total*: 200 candidates went in and two results came
			// out. The source cap exists to stop one publication filling a broad
			// result set, which is the same goal as the document cap and wrong
			// for the same reason when the reader named the work.
			maxPerSource = MaxPerDocumentUnlimited
		}
	}
	if req.Limit > keep {
		err := &Error{Code: CodeInvalidLimit}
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
	var window []Fused
	var reranked, degraded bool
	if req.SkipRerank {
		// Caller asked for fused order. Do not call the reranker at all: a
		// harvest search that spent ten seconds per query waiting for a remote
		// reranker is what pushed the harvest past its lease.
		window = fused
	} else {
		window, reranked, degraded, err = s.rerankFused(ctx, req.Query, fused)
	}
	if err != nil {
		s.logFailure(err)
		return SearchResponse{}, err
	}
	if s.options.Reranker != nil && len(window) > keep {
		window = window[:keep]
	}
	hits := Diversify(window, keep, maxPerDocument, maxPerSource)
	if req.Limit > 0 && len(hits) > req.Limit {
		hits = hits[:req.Limit]
	}
	hits, err = s.attachLinks(ctx, hits)
	if err != nil {
		s.logFailure(err)
		return SearchResponse{}, err
	}
	warnings := []string{}
	degradation := ""
	if degraded {
		warnings = append(warnings, rerank.Degraded)
		degradation = rerank.Degraded
	}
	took := time.Since(start).Milliseconds()
	s.log.Info("search",
		"took_ms", took,
		"bm25_candidates", len(bm25Rows),
		"vector_candidates", len(vectorRows),
		"reranked", reranked,
		"degradation", degradation,
		// Shape, never the text: an all-zero result is indistinguishable from an
		// over-filtered or over-long query without these, and that ambiguity cost
		// a debugging session.
		"query_runes", utf8.RuneCountInString(req.Query),
		"filters", filterCount(filter),
	)
	s.log.Debug("search", "query", req.Query)
	return SearchResponse{Hits: hits, Warnings: warnings, Reranked: reranked, TookMS: took}, nil
}

// rerankFused scores the leading window. A reranker failure degrades to fused order.
// A missing passage or a store error is returned and is not a degradation.
func (s *Service) rerankFused(ctx context.Context, query string, fused []Fused) ([]Fused, bool, bool, error) {
	if s.options.Reranker == nil || len(fused) == 0 {
		return fused, false, false, nil
	}
	// A short fused list is already a precise answer: reranking it would bill
	// every candidate twice (once in query x documents, once as document
	// tokens) to reorder a handful of rows. The floor is deliberately below the
	// configured window, so a narrow query costs nothing.
	if len(fused) < rerankMinimumCandidates {
		return fused, false, false, nil
	}
	n := s.options.RerankCandidates
	if n > len(fused) {
		n = len(fused)
	}
	if n <= 0 || s.options.RerankTimeout <= 0 {
		if n <= 0 {
			return nil, false, true, nil
		}
		return fused[:n], false, true, nil
	}
	window := fused[:n]
	ids := make([]int64, len(window))
	for i, row := range window {
		ids[i] = row.ChunkID
	}
	rows, err := s.store.ListChunkTexts(ctx, ids)
	if err != nil {
		return nil, false, false, err
	}
	byID := make(map[int64]string, len(rows))
	for _, row := range rows {
		byID[row.ID] = row.Text
	}
	cands := make([]rerank.Candidate, len(window))
	for i, row := range window {
		text, ok := byID[row.ChunkID]
		if !ok {
			return nil, false, false, fmt.Errorf("search: chunk text: %w", errMissingChunkText)
		}
		cands[i] = rerank.Candidate{ChunkID: row.ChunkID, Text: text}
	}
	rctx, cancel := context.WithTimeout(ctx, s.options.RerankTimeout)
	defer cancel()
	scored, err := s.options.Reranker.Rerank(rctx, query, cands)
	if err != nil {
		return window, false, true, nil
	}
	ranked, err := applyRerank(window, scored)
	if err != nil {
		return window, false, true, nil
	}
	return ranked, true, false, nil
}

func (s *Service) attachLinks(ctx context.Context, hits []Hit) ([]Hit, error) {
	if len(hits) == 0 {
		return hits, nil
	}
	ids := make([]int64, 0, len(hits))
	for _, hit := range hits {
		ids = append(ids, hit.ChunkIDs...)
	}
	rows, err := s.store.ListChunkTexts(ctx, ids)
	if err != nil {
		return nil, err
	}
	metas := make(map[int64]store.ReadingDoc, len(hits))
	for _, hit := range hits {
		if _, ok := metas[hit.DocumentID]; ok {
			continue
		}
		if len(hit.ChunkIDs) == 0 {
			return nil, fmt.Errorf("search: chunk text: %w", errMissingChunkText)
		}
		row, err := s.store.GetReadingChunk(ctx, hit.ChunkIDs[0])
		if err != nil {
			return nil, err
		}
		metas[hit.DocumentID] = store.ReadingDoc{
			Kind: row.Kind, Title: row.Title, Authors: row.Authors, PublishedAt: row.PublishedAt,
			CanonicalURL: row.CanonicalURL, MediaURL: row.MediaURL,
			SourceName: row.SourceName, SourceURL: row.SourceURL, Summary: row.Summary,
		}
	}
	return Assemble(hits, rows, metas, s.options.DenyHosts, s.options.OmitReaderLink)
}

func (s *Service) vectorCandidates(ctx context.Context, query string, filter store.Filter) ([]store.CandidateRow, error) {
	if s.embed == nil {
		return nil, ErrNotConfigured
	}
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

// Expand returns the parent reading unit for one stored chunk. The unit text is the full parent. Display policy does not apply here.
func (s *Service) Expand(ctx context.Context, chunkID int64) (reading.Unit, error) {
	start := time.Now()
	unit, err := s.expand(ctx, chunkID)
	s.logExpand(start, chunkID, err)
	return unit, err
}

func (s *Service) expand(ctx context.Context, chunkID int64) (reading.Unit, error) {
	row, err := s.loadReadingChunk(ctx, chunkID)
	if err != nil {
		return reading.Unit{}, err
	}
	doc, err := s.readingDocument(ctx, row)
	if err != nil {
		return reading.Unit{}, err
	}
	ch := readingChunk(row)
	text, span, truncated, err := reading.Select(doc, ch, s.options.TranscriptPad, nil)
	if err != nil {
		return reading.Unit{}, err
	}
	return s.unit(row, chunkID, text, span, truncated), nil
}

// ExpandWhole returns the chunk's parent text without clipping it to
// reading.MaxTokens.
//
// It exists for prompt assembly, which has its own total budget and must choose
// between a whole section and nothing rather than accept a silently shortened
// one. The second return is the text's token count, so a caller can budget
// before spending. Expand stays the single-unit surface for the API and MCP,
// where one passage is displayed and the cap is the right behaviour.
func (s *Service) ExpandWhole(ctx context.Context, chunkID int64) (reading.Unit, int, error) {
	start := time.Now()
	unit, tokens, err := s.expandWhole(ctx, chunkID)
	s.logExpand(start, chunkID, err)
	return unit, tokens, err
}

func (s *Service) expandWhole(ctx context.Context, chunkID int64) (reading.Unit, int, error) {
	row, err := s.loadReadingChunk(ctx, chunkID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return reading.Unit{}, 0, reading.ErrNotFound
		}
		return reading.Unit{}, 0, err
	}
	doc, err := s.readingDocument(ctx, row)
	if err != nil {
		return reading.Unit{}, 0, err
	}
	ch := readingChunk(row)
	text, span, _, err := reading.SelectWhole(doc, ch, s.options.TranscriptPad, nil, 0)
	if err != nil {
		return reading.Unit{}, 0, err
	}
	tokens, err := reading.CountTokens(text)
	if err != nil {
		return reading.Unit{}, 0, err
	}
	return s.unit(row, chunkID, text, span, false), tokens, nil
}

func (s *Service) loadReadingChunk(ctx context.Context, chunkID int64) (store.ReadingChunk, error) {
	row, err := s.store.GetReadingChunk(ctx, chunkID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return store.ReadingChunk{}, reading.ErrNotFound
		}
		return store.ReadingChunk{}, err
	}
	return row, nil
}

func readingChunk(row store.ReadingChunk) chunk.Chunk {
	return chunk.Chunk{
		Text: row.Text, TokenCount: row.TokenCount, SectionPath: row.SectionPath,
		SectionIndex: row.SectionIndex, StartChar: row.StartChar, EndChar: row.EndChar,
		StartMs: row.StartMs, EndMs: row.EndMs, SegmentStart: row.SegmentStart, SegmentEnd: row.SegmentEnd,
	}
}

func (s *Service) unit(row store.ReadingChunk, chunkID int64, text string, span reading.Span, truncated bool) reading.Unit {
	links := reading.Link(reading.LinkInput{
		Kind: row.Kind, Title: row.Title, CanonicalURL: row.CanonicalURL, MediaURL: row.MediaURL,
		DocumentID: row.DocumentID, SectionPath: span.SectionPath, Passage: row.Text,
		StartChar: span.StartChar, EndChar: span.EndChar, StartMs: span.StartMs, EndMs: span.EndMs,
		ChunkID: chunkID, DenyHosts: s.options.DenyHosts, OmitReaderLink: s.options.OmitReaderLink,
	})
	return reading.Unit{
		ChunkID: chunkID, Kind: row.Kind, Title: row.Title, Text: text, CanonicalURL: row.CanonicalURL,
		Locator: reading.LocatorFrom(row.DocumentID, span), DeepLink: links.DeepLink,
		Citation: links.Citation, SourceLink: links.SourceLink, Truncated: truncated,
	}
}

func (s *Service) readingDocument(ctx context.Context, row store.ReadingChunk) (contract.Document, error) {
	doc := contract.Document{Kind: row.Kind, Title: row.Title}
	if row.ContentKind == "segments" {
		segments, err := s.store.ListReadingSegments(ctx, row.DocumentID)
		if err != nil {
			return contract.Document{}, err
		}
		doc.Segments = make([]contract.Segment, len(segments))
		for i, seg := range segments {
			doc.Segments[i] = contract.Segment{StartMs: seg.StartMs, EndMs: seg.EndMs, Text: seg.Text}
		}
		return doc, nil
	}
	sections, err := s.store.ListReadingSections(ctx, row.DocumentID)
	if err != nil {
		return contract.Document{}, err
	}
	doc.Sections = make([]contract.Section, len(sections))
	for i, sec := range sections {
		doc.Sections[i] = contract.Section{
			Path: append([]string{}, sec.Path...), Title: sec.Title, Text: sec.Text,
			StartChar: sec.StartChar, EndChar: sec.EndChar,
		}
	}
	return doc, nil
}

func (s *Service) logExpand(start time.Time, chunkID int64, err error) {
	took := time.Since(start).Milliseconds()
	if err != nil {
		class := "internal"
		if errors.Is(err, reading.ErrNotFound) {
			class = "not_found"
		}
		s.log.Info("expand", "outcome", "failure", "operation", "expand", "error_class", class, "took_ms", took, "chunk_id", chunkID)
		return
	}
	s.log.Info("expand", "took_ms", took, "chunk_id", chunkID)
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

// filterCount is how many filter dimensions narrowed a query. It lets a zero
// result be attributed to filtering without logging any filter value.
func filterCount(f store.Filter) int {
	n := 0
	for _, set := range []int{len(f.Kinds), len(f.Topics), len(f.Sources), len(f.DocumentIDs)} {
		if set > 0 {
			n++
		}
	}
	if f.PublishedAfter != nil || f.PublishedBefore != nil {
		n++
	}
	if f.Language != "" {
		n++
	}
	if f.Provider != "" {
		n++
	}
	return n
}

func storeFilter(req SearchRequest) store.Filter {
	return store.Filter{
		Kinds: req.Kinds, PublishedAfter: req.PublishedAfter, PublishedBefore: req.PublishedBefore,
		Topics: req.Topics, Sources: req.Sources, Language: req.Language,
		Provider: req.Provider, DocumentIDs: req.DocumentIDs,
		ProseOnly: req.ProseOnly,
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
