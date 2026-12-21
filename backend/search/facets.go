package search

import (
	"context"

	"github.com/commoddity/tributary/backend/database/store"
)

// FacetTopic is one topic and how many documents carry it.
type FacetTopic struct {
	Slug, Name, Category string
	Count                int64
}

// FacetSource is one source external id and its document count.
type FacetSource struct {
	ID, Name string
	Count    int64
}

// FacetKind is one document kind and its document count.
type FacetKind struct {
	Kind  string
	Count int64
}

// FacetMonth is one UTC publication month and its document count.
type FacetMonth struct {
	Month string
	Count int64
}

// FacetCounts is the corpus size.
type FacetCounts struct {
	Documents  int64
	Journalism int64
}

// CorpusStats is the corpus verification panel's storage and embedding health.
type CorpusStats struct {
	Documents         int64
	Chunks            int64
	EmbeddedChunks    int64
	PendingEmbedding  int64
	DatabaseSizeBytes int64
	Kinds             []FacetKind
	ActiveEmbedding   *EmbeddingSetInfo
}

// EmbeddingSetInfo describes the active vector model and endpoint.
type EmbeddingSetInfo struct {
	ModelID       string
	Dimensions    int
	EndpointLabel string
}

// FacetAuthor is one person behind the corpus and how many works carry their name.
type FacetAuthor struct {
	Name  string
	Count int64
}

// FacetFoundational is one of the library's oldest works.
//
// Age is the selection, not any tradition: these are the texts the newer work keeps
// returning to, and the title and writer are what the suggestion writer may name.
type FacetFoundational struct {
	Title   string
	Authors []string
	Year    int
}

// Work is one item of the catalogue a comparison may name its two works from.
type Work struct {
	ID       int64
	Title    string
	Authors  []string
	Topics   []string
	Sections []string
	Year     int
	Kind     string
	Summary  string
}

// Facets is the corpus breakdown. Slices are empty, never nil.
type Facets struct {
	Topics       []FacetTopic
	Sources      []FacetSource
	Kinds        []FacetKind
	Dates        []FacetMonth
	Authors      []FacetAuthor
	Foundational []FacetFoundational
	Counts       FacetCounts
}

// ListFacets returns document counts for topics, sources, kinds, and months.
func (s *Service) ListFacets(ctx context.Context) (Facets, error) {
	n, err := s.store.CountDocuments(ctx)
	if err != nil {
		return Facets{}, err
	}
	topics, err := s.store.FacetTopics(ctx)
	if err != nil {
		return Facets{}, err
	}
	sources, err := s.store.FacetSources(ctx)
	if err != nil {
		return Facets{}, err
	}
	kinds, err := s.store.FacetKinds(ctx)
	if err != nil {
		return Facets{}, err
	}
	months, err := s.store.FacetMonths(ctx)
	if err != nil {
		return Facets{}, err
	}
	journalism, err := s.store.CountJournalismDocuments(ctx)
	if err != nil {
		return Facets{}, err
	}
	var authors []store.AuthorFacet
	var foundational []store.FoundationalFacet
	if extra, ok := s.store.(suggestionFacets); ok {
		authors, _ = extra.FacetAuthors(ctx)
		foundational, _ = extra.FacetFoundational(ctx)
	}
	outTopics := make([]FacetTopic, 0, len(topics))
	for _, row := range topics {
		outTopics = append(outTopics, FacetTopic{Slug: row.Slug, Name: row.Name, Category: row.Category, Count: row.Count})
	}
	outSources := make([]FacetSource, 0, len(sources))
	for _, row := range sources {
		outSources = append(outSources, FacetSource{ID: row.ID, Name: row.Name, Count: row.Count})
	}
	outKinds := make([]FacetKind, 0, len(kinds))
	for _, row := range kinds {
		outKinds = append(outKinds, FacetKind{Kind: row.Kind, Count: row.Count})
	}
	outMonths := make([]FacetMonth, 0, len(months))
	for _, row := range months {
		outMonths = append(outMonths, FacetMonth{Month: row.Month, Count: row.Count})
	}
	outAuthors := make([]FacetAuthor, 0, len(authors))
	for _, row := range authors {
		outAuthors = append(outAuthors, FacetAuthor{Name: row.Name, Count: row.Count})
	}
	outFoundational := make([]FacetFoundational, 0, len(foundational))
	for _, row := range foundational {
		outFoundational = append(outFoundational, FacetFoundational{
			Title: row.Title, Authors: row.Authors, Year: row.Year,
		})
	}
	return Facets{
		Topics: outTopics, Sources: outSources, Kinds: outKinds, Dates: outMonths,
		Authors: outAuthors, Foundational: outFoundational,
		Counts: FacetCounts{Documents: n, Journalism: journalism},
	}, nil
}

// CorpusStats returns lightweight corpus counts and active embedding metadata.
func (s *Service) CorpusStats(ctx context.Context) (CorpusStats, error) {
	extra, ok := s.store.(corpusStatsStore)
	if !ok {
		return CorpusStats{}, nil
	}
	documents, err := extra.CountDocuments(ctx)
	if err != nil {
		return CorpusStats{}, err
	}
	chunks, err := extra.CountChunks(ctx)
	if err != nil {
		return CorpusStats{}, err
	}
	embedded, err := extra.CountEmbeddedChunks(ctx)
	if err != nil {
		return CorpusStats{}, err
	}
	pending, err := extra.CountPendingEmbeddingDocuments(ctx)
	if err != nil {
		return CorpusStats{}, err
	}
	size, err := extra.DatabaseSizeBytes(ctx)
	if err != nil {
		return CorpusStats{}, err
	}
	kinds, err := extra.FacetKinds(ctx)
	if err != nil {
		return CorpusStats{}, err
	}
	outKinds := make([]FacetKind, 0, len(kinds))
	for _, row := range kinds {
		outKinds = append(outKinds, FacetKind{Kind: row.Kind, Count: row.Count})
	}
	var active *EmbeddingSetInfo
	if set, err := s.store.ActiveEmbeddingSet(ctx); err == nil {
		active = &EmbeddingSetInfo{
			ModelID: set.ModelID, Dimensions: set.Dimensions, EndpointLabel: set.EndpointLabel,
		}
	}
	return CorpusStats{
		Documents: documents, Chunks: chunks, EmbeddedChunks: embedded,
		PendingEmbedding: pending, DatabaseSizeBytes: size, Kinds: outKinds,
		ActiveEmbedding: active,
	}, nil
}

// Works returns the catalogue a comparison may name its two works from.
//
// Not part of Facets: it is a hundred-odd titles with their summaries, and only the
// suggestion prompts need them, while /v1/facets answers every new chat's first paint.
func (s *Service) Works(ctx context.Context, max int) ([]Work, error) {
	extra, ok := s.store.(suggestionFacets)
	if !ok {
		return nil, nil
	}
	rows, err := extra.FacetWorks(ctx, max)
	if err != nil {
		return nil, err
	}
	out := make([]Work, 0, len(rows))
	for _, row := range rows {
		out = append(out, Work{
			ID: row.ID, Title: row.Title, Authors: row.Authors,
			Topics: row.Topics, Sections: row.Sections,
			Year: row.Year, Kind: row.Kind, Summary: row.Summary,
		})
	}
	return out, nil
}
