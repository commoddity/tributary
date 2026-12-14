package store

import (
	"context"
	"fmt"

	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// TopicFacet is one topic and how many documents carry it.
type TopicFacet struct {
	Slug, Name, Category string
	Count                int64
}

// SourceFacet is one source external id and its document count.
type SourceFacet struct {
	ID, Name string
	Count    int64
}

// KindFacet is one document kind and its document count.
type KindFacet struct {
	Kind  string
	Count int64
}

// MonthFacet is one UTC publication month and its document count.
type MonthFacet struct {
	Month string
	Count int64
}

// AuthorFacet is one person behind the corpus and how many works carry their name.
type AuthorFacet struct {
	Name  string
	Count int64
}

// FoundationalFacet is one of the library's oldest works.
type FoundationalFacet struct {
	Title   string
	Authors []string
	Year    int
}

// WorkFacet is one work a comparison may name, of any kind rather than books alone.
type WorkFacet struct {
	Title   string
	Authors []string
	Year    int
	Kind    string
}

// CountDocuments returns the number of stored documents.
func (s *Store) CountDocuments(ctx context.Context) (int64, error) {
	n, err := db.New(s.pool).CountDocuments(ctx)
	if err != nil {
		return 0, fmt.Errorf("store: count documents: %w", err)
	}
	return n, nil
}

// CountDocumentsByProvider counts the documents stored under one provider.
func (s *Store) CountDocumentsByProvider(ctx context.Context, provider string) (int64, error) {
	n, err := db.New(s.pool).CountDocumentsByProvider(ctx, provider)
	if err != nil {
		return 0, fmt.Errorf("store: count documents by provider: %w", err)
	}
	return n, nil
}

// FacetTopics returns topics ordered by slug.
func (s *Store) FacetTopics(ctx context.Context) ([]TopicFacet, error) {
	rows, err := db.New(s.pool).FacetTopics(ctx)
	if err != nil {
		return nil, fmt.Errorf("store: facet topics: %w", err)
	}
	out := make([]TopicFacet, len(rows))
	for i, row := range rows {
		out[i] = TopicFacet{Slug: row.Slug, Name: row.Name, Category: row.Category, Count: row.DocumentCount}
	}
	return out, nil
}

// FacetSources returns sources ordered by external id.
func (s *Store) FacetSources(ctx context.Context) ([]SourceFacet, error) {
	rows, err := db.New(s.pool).FacetSources(ctx)
	if err != nil {
		return nil, fmt.Errorf("store: facet sources: %w", err)
	}
	out := make([]SourceFacet, len(rows))
	for i, row := range rows {
		out[i] = SourceFacet{ID: row.ExternalID, Name: row.Name, Count: row.DocumentCount}
	}
	return out, nil
}

// FacetKinds returns kinds ordered by kind.
func (s *Store) FacetKinds(ctx context.Context) ([]KindFacet, error) {
	rows, err := db.New(s.pool).FacetKinds(ctx)
	if err != nil {
		return nil, fmt.Errorf("store: facet kinds: %w", err)
	}
	out := make([]KindFacet, len(rows))
	for i, row := range rows {
		out[i] = KindFacet{Kind: row.Kind, Count: row.DocumentCount}
	}
	return out, nil
}

// FacetMonths returns publication months ordered by month.
func (s *Store) FacetMonths(ctx context.Context) ([]MonthFacet, error) {
	rows, err := db.New(s.pool).FacetMonths(ctx)
	if err != nil {
		return nil, fmt.Errorf("store: facet months: %w", err)
	}
	out := make([]MonthFacet, len(rows))
	for i, row := range rows {
		out[i] = MonthFacet{Month: row.Month, Count: row.DocumentCount}
	}
	return out, nil
}

// FacetAuthors returns the people behind the corpus, most prolific first.
func (s *Store) FacetAuthors(ctx context.Context) ([]AuthorFacet, error) {
	rows, err := db.New(s.pool).FacetAuthors(ctx)
	if err != nil {
		return nil, fmt.Errorf("store: facet authors: %w", err)
	}
	out := make([]AuthorFacet, len(rows))
	for i, row := range rows {
		out[i] = AuthorFacet{Name: row.Name, Count: row.DocumentCount}
	}
	return out, nil
}

// FacetFoundational returns the library's oldest books, oldest first.
func (s *Store) FacetFoundational(ctx context.Context) ([]FoundationalFacet, error) {
	rows, err := db.New(s.pool).FacetFoundational(ctx)
	if err != nil {
		return nil, fmt.Errorf("store: facet foundational: %w", err)
	}
	out := make([]FoundationalFacet, len(rows))
	for i, row := range rows {
		out[i] = FoundationalFacet{Title: row.Title, Authors: row.Authors, Year: int(row.Year)}
	}
	return out, nil
}

// FacetWorks returns the works a comparison may name, by title, up to max.
func (s *Store) FacetWorks(ctx context.Context, max int) ([]WorkFacet, error) {
	rows, err := db.New(s.pool).FacetWorks(ctx, int32(max))
	if err != nil {
		return nil, fmt.Errorf("store: facet works: %w", err)
	}
	out := make([]WorkFacet, len(rows))
	for i, row := range rows {
		out[i] = WorkFacet{Title: row.Title, Authors: row.Authors, Year: int(row.Year), Kind: row.Kind}
	}
	return out, nil
}
