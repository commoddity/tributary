package search

import "context"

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

// Facets is the corpus breakdown. Slices are empty, never nil.
type Facets struct {
	Topics  []FacetTopic
	Sources []FacetSource
	Kinds   []FacetKind
	Dates   []FacetMonth
	Counts  FacetCounts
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
	return Facets{
		Topics: outTopics, Sources: outSources, Kinds: outKinds, Dates: outMonths,
		Counts: FacetCounts{Documents: n},
	}, nil
}
