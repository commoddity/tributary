package search

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"

	"github.com/commoddity/tributary/internal/contract"
	"github.com/commoddity/tributary/internal/store"
)

func TestPageText(t *testing.T) {
	text, next := PageText("aé", 1, 1)
	if text != "é" || next != nil {
		t.Fatalf("text %q next %v", text, next)
	}
	text, next = PageText("aé", 2, 1)
	if text != "" || next != nil {
		t.Fatalf("past end text %q next %v", text, next)
	}
}

func TestFetch(t *testing.T) {
	meta := store.DocumentMeta{
		Kind: contract.KindBook, ContentKind: "sections", Title: "The Social Cancer",
		Authors: []string{"José Rizal"}, Source: contract.Source{ID: "pg-6737", Name: "Press", URL: "https://example.test/book"},
		Language: strPtr("en"),
	}
	sections := []store.ReadingSection{{
		Ordinal: 0, Path: []string{"Chapter I"}, Text: "aéxxx",
	}}

	t.Run("metadata only", func(t *testing.T) {
		st := &fetchStore{meta: meta, sectionsErr: errors.New("sections called")}
		got, err := New(st, nil, nil, Settings{}).Fetch(t.Context(), FetchRequest{DocumentID: 7, MaxChars: 0})
		if err != nil {
			t.Fatal(err)
		}
		if got.Document.ID != 7 || got.Document.Title != "The Social Cancer" || got.Text != "" || got.NextOffset != nil {
			t.Fatalf("%+v", got)
		}
	})

	t.Run("section page", func(t *testing.T) {
		st := &fetchStore{meta: meta, sections: sections}
		got, err := New(st, nil, nil, Settings{}).Fetch(t.Context(), FetchRequest{
			DocumentID: 7, Section: []string{"Chapter I"}, Offset: 0, MaxChars: 2,
		})
		if err != nil {
			t.Fatal(err)
		}
		if got.Text != "aé" || got.NextOffset == nil || *got.NextOffset != 2 {
			t.Fatalf("text %q next %v", got.Text, got.NextOffset)
		}
	})

	t.Run("unknown section", func(t *testing.T) {
		st := &fetchStore{meta: meta, sections: sections}
		_, err := New(st, nil, nil, Settings{}).Fetch(t.Context(), FetchRequest{
			DocumentID: 7, Section: []string{"Missing"}, MaxChars: 2,
		})
		if !errors.Is(err, ErrSectionNotFound) {
			t.Fatalf("err %v", err)
		}
	})

	t.Run("missing document", func(t *testing.T) {
		st := &fetchStore{metaErr: fmt.Errorf("store: get document meta: %w", pgx.ErrNoRows)}
		_, err := New(st, nil, nil, Settings{}).Fetch(t.Context(), FetchRequest{DocumentID: 9, MaxChars: 0})
		if !errors.Is(err, ErrDocumentNotFound) {
			t.Fatalf("err %v", err)
		}
	})
}

func TestSearchNilEmbedder(t *testing.T) {
	st := &memStore{}
	_, err := New(st, nil, nil, searchSettings(nil, 100, 0)).Search(t.Context(), SearchRequest{Query: "abc"})
	if !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("err %v", err)
	}
}

func strPtr(s string) *string { return &s }

type fetchStore struct {
	meta        store.DocumentMeta
	metaErr     error
	sections    []store.ReadingSection
	sectionsErr error
}

func (f *fetchStore) GetDocumentMeta(context.Context, int64) (store.DocumentMeta, error) {
	if f.metaErr != nil {
		return store.DocumentMeta{}, f.metaErr
	}
	return f.meta, nil
}

func (f *fetchStore) ListReadingSections(context.Context, int64) ([]store.ReadingSection, error) {
	if f.sectionsErr != nil {
		return nil, f.sectionsErr
	}
	return f.sections, nil
}

func (f *fetchStore) ActiveEmbeddingSet(context.Context) (store.EmbeddingSet, error) {
	return store.EmbeddingSet{}, nil
}

func (f *fetchStore) SearchBM25Filtered(context.Context, string, store.Filter, int) ([]store.CandidateRow, error) {
	return nil, nil
}

func (f *fetchStore) SearchCosineFiltered(context.Context, int64, pgvector.HalfVector, store.Filter, int) ([]store.CandidateRow, error) {
	return nil, nil
}

func (f *fetchStore) GetReadingChunk(context.Context, int64) (store.ReadingChunk, error) {
	return store.ReadingChunk{}, pgx.ErrNoRows
}

func (f *fetchStore) ListReadingSegments(context.Context, int64) ([]store.ReadingSegment, error) {
	return nil, nil
}

func (f *fetchStore) ListChunkTexts(context.Context, []int64) ([]store.ChunkText, error) {
	return nil, nil
}

func (f *fetchStore) CountDocuments(context.Context) (int64, error) { return 0, nil }

func (f *fetchStore) FacetTopics(context.Context) ([]store.TopicFacet, error) { return nil, nil }

func (f *fetchStore) FacetSources(context.Context) ([]store.SourceFacet, error) {
	return nil, nil
}

func (f *fetchStore) FacetKinds(context.Context) ([]store.KindFacet, error) { return nil, nil }

func (f *fetchStore) FacetMonths(context.Context) ([]store.MonthFacet, error) { return nil, nil }
