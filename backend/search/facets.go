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
	Documents int64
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
	// Authors and the oldest works are optional: they feed the suggestion writer, and an
	// instance whose store predates those queries should still serve the facets the rest of
	// the app reads. A failure leaves the list empty rather than failing the request.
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
		Counts: FacetCounts{Documents: n},
	}, nil
}
