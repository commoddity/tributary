package store

import (
	"context"
	"fmt"
	"time"

	"github.com/commoddity/tributary/backend/contract"
	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// BrowsedDocument is one card in the right panel's corpus browser or favourites list.
type BrowsedDocument struct {
	ID            int64
	Title         string
	Authors       []string
	Kind          contract.Kind
	SourceName    string
	PublishedAt   *time.Time
	DatePrecision contract.DatePrecision
	CanonicalURL  string
	MediaURL      string
	FavouritedAt  *time.Time
	Score         float64
}

// DocumentBrowseQuery selects one page of documents ordered by publication date
// going back in time, optionally narrowed by a substring over title, authors,
// source and subjects, and by kind.
type DocumentBrowseQuery struct {
	Text    string
	Kinds   []string
	Sort    string
	Page    int
	PerPage int
}

// DocumentBrowseSort returns the normalised sort column for a browse or
// favourites query. Unknown values fall back to newest first.
func DocumentBrowseSort(raw string) string {
	switch raw {
	case "author", "publication", "title", "date_asc", "date_desc":
		return raw
	default:
		return "date_desc"
	}
}

// DocumentBrowsePage is one page of documents plus the total matching the query.
type DocumentBrowsePage struct {
	Documents []BrowsedDocument
	Total     int64
}

// ListDocumentsBrowse returns documents ordered by published_at descending.
func (s *Store) ListDocumentsBrowse(ctx context.Context, q DocumentBrowseQuery) (DocumentBrowsePage, error) {
	per := q.PerPage
	if per <= 0 {
		per = 32
	}
	page := max(q.Page, 1)
	offset := (page - 1) * per
	rows, err := db.New(s.pool).ListDocumentsBrowse(ctx, db.ListDocumentsBrowseParams{
		Q: q.Text, Kinds: q.Kinds, Sort: DocumentBrowseSort(q.Sort), RowOffset: int32(offset), RowLimit: int32(per),
	})
	if err != nil {
		return DocumentBrowsePage{}, fmt.Errorf("store: list documents: %w", err)
	}
	out := make([]BrowsedDocument, 0, len(rows))
	var total int64
	for i, row := range rows {
		out = append(out, BrowsedDocument{
			ID: row.ID, Title: row.Title, Authors: append([]string{}, row.Authors...),
			Kind: contract.Kind(row.Kind), SourceName: row.SourceName,
			PublishedAt: timestamptzPtr(row.PublishedAt), DatePrecision: contract.DatePrecision(row.DatePrecision),
			CanonicalURL: row.CanonicalUrl, MediaURL: row.MediaUrl,
		})
		if i == 0 {
			total = row.TotalMatched
		}
	}
	return DocumentBrowsePage{Documents: out, Total: total}, nil
}

// ListFavourites returns the documents one subject favourited, newest first.
func (s *Store) ListFavourites(ctx context.Context, owner string, sort string, page, per int) (DocumentBrowsePage, error) {
	if per <= 0 {
		per = 32
	}
	page = max(page, 1)
	offset := (page - 1) * per
	q := db.New(s.pool)
	total, err := q.CountFavourites(ctx, owner)
	if err != nil {
		return DocumentBrowsePage{}, fmt.Errorf("store: count favourites: %w", err)
	}
	rows, err := q.ListFavourites(ctx, db.ListFavouritesParams{
		OwnerSubject: owner, Sort: DocumentBrowseSort(sort), RowOffset: int32(offset), RowLimit: int32(per),
	})
	if err != nil {
		return DocumentBrowsePage{}, fmt.Errorf("store: list favourites: %w", err)
	}
	out := make([]BrowsedDocument, 0, len(rows))
	for _, row := range rows {
		fav := timestamptzPtr(row.FavouritedAt)
		out = append(out, BrowsedDocument{
			ID: row.ID, Title: row.Title, Authors: append([]string{}, row.Authors...),
			Kind: contract.Kind(row.Kind), SourceName: row.SourceName,
			PublishedAt: timestamptzPtr(row.PublishedAt), DatePrecision: contract.DatePrecision(row.DatePrecision),
			CanonicalURL: row.CanonicalUrl, MediaURL: row.MediaUrl, FavouritedAt: fav,
		})
	}
	return DocumentBrowsePage{Documents: out, Total: total}, nil
}

// AddFavourite saves a document for one subject. Adding twice is a no-op.
func (s *Store) AddFavourite(ctx context.Context, owner string, documentID int64) error {
	if _, err := db.New(s.pool).AddFavourite(ctx, db.AddFavouriteParams{
		OwnerSubject: owner, DocumentID: documentID,
	}); err != nil {
		return fmt.Errorf("store: add favourite: %w", err)
	}
	return nil
}

// RemoveFavourite deletes a document from one subject's favourites.
func (s *Store) RemoveFavourite(ctx context.Context, owner string, documentID int64) error {
	if _, err := db.New(s.pool).RemoveFavourite(ctx, db.RemoveFavouriteParams{
		OwnerSubject: owner, DocumentID: documentID,
	}); err != nil {
		return fmt.Errorf("store: remove favourite: %w", err)
	}
	return nil
}
