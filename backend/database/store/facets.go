package store

import (
	"context"
	"fmt"
	"slices"
	"strings"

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
	Summary string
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

// FacetWorks returns up to max works, sampled evenly across every kind the corpus holds.
//
// Evenly across kinds, not proportionally: books are three per cent of this library, so a
// proportional sample picks none of them, and a book beside a book is the comparison a
// reader understands fastest. A flat alphabetical head is worse still — 87 titles begin
// with "A ", so the first hundred and twenty were that letter's articles.
func (s *Store) FacetWorks(ctx context.Context, max int) ([]WorkFacet, error) {
	rows, err := db.New(s.pool).FacetWorkCatalogue(ctx)
	if err != nil {
		return nil, fmt.Errorf("store: facet work catalogue: %w", err)
	}
	all := make([]WorkFacet, len(rows))
	for i, row := range rows {
		all[i] = WorkFacet{
			Title: row.Title, Authors: row.Authors, Summary: row.Summary,
			Year: int(row.Year), Kind: row.Kind,
		}
	}
	return sampleAcrossKinds(all, max), nil
}

func sampleAcrossKinds(all []WorkFacet, max int) []WorkFacet {
	if max <= 0 || len(all) == 0 {
		return nil
	}
	byKind := make(map[string][]WorkFacet, 4)
	kinds := make([]string, 0, 4)
	for _, work := range all {
		if _, seen := byKind[work.Kind]; !seen {
			kinds = append(kinds, work.Kind)
		}
		byKind[work.Kind] = append(byKind[work.Kind], work)
	}
	slices.Sort(kinds)
	share := max / len(kinds)
	if share < 1 {
		share = 1
	}
	out := make([]WorkFacet, 0, max)
	for _, kind := range kinds {
		works := byKind[kind]
		if len(works) <= share {
			out = append(out, works...)
			continue
		}
		step := len(works) / share
		if step < 1 {
			step = 1
		}
		for i := 0; i < len(works) && len(out) < max; i += step {
			out = append(out, works[i])
		}
	}
	out = fillFromAll(out, all, max)
	if len(out) > max {
		out = out[:max]
	}
	slices.SortFunc(out, func(a, b WorkFacet) int { return strings.Compare(a.Title, b.Title) })
	return out
}

func fillFromAll(chosen, all []WorkFacet, max int) []WorkFacet {
	if len(chosen) >= max {
		return chosen
	}
	taken := make(map[string]bool, len(chosen))
	for _, work := range chosen {
		taken[work.Kind+"\x00"+work.Title] = true
	}
	for _, work := range all {
		if len(chosen) >= max {
			break
		}
		key := work.Kind + "\x00" + work.Title
		if !taken[key] {
			taken[key] = true
			chosen = append(chosen, work)
		}
	}
	return chosen
}
