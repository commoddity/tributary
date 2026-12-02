package api

import (
	"context"

	"github.com/commoddity/tributary/internal/reading"
	"github.com/commoddity/tributary/internal/search"
)

// FakeRetriever is a scripted retriever for handler tests.
type FakeRetriever struct {
	SearchFn      func(context.Context, search.SearchRequest) (search.SearchResponse, error)
	FetchFn       func(context.Context, search.FetchRequest) (search.FetchResult, error)
	ExpandFn      func(context.Context, int64) (reading.Unit, error)
	ListFacetsFn  func(context.Context) (search.Facets, error)
	Called        int
	MaxQueryBytes int
}

func (f *FakeRetriever) Search(ctx context.Context, req search.SearchRequest) (search.SearchResponse, error) {
	f.Called++
	if f.SearchFn != nil {
		return f.SearchFn(ctx, req)
	}
	max := f.MaxQueryBytes
	if max == 0 {
		max = 2000
	}
	if _, err := search.Validate(req, max); err != nil {
		return search.SearchResponse{}, err
	}
	return search.SearchResponse{Hits: []search.Hit{}, Warnings: []string{}}, nil
}

func (f *FakeRetriever) Fetch(ctx context.Context, req search.FetchRequest) (search.FetchResult, error) {
	f.Called++
	if f.FetchFn != nil {
		return f.FetchFn(ctx, req)
	}
	return search.FetchResult{}, nil
}

func (f *FakeRetriever) Expand(ctx context.Context, chunkID int64) (reading.Unit, error) {
	f.Called++
	if f.ExpandFn != nil {
		return f.ExpandFn(ctx, chunkID)
	}
	return reading.Unit{}, nil
}

func (f *FakeRetriever) ListFacets(ctx context.Context) (search.Facets, error) {
	f.Called++
	if f.ListFacetsFn != nil {
		return f.ListFacetsFn(ctx)
	}
	return search.Facets{Topics: []search.FacetTopic{}, Sources: []search.FacetSource{}, Kinds: []search.FacetKind{}, Dates: []search.FacetMonth{}}, nil
}

var _ search.Retriever = (*FakeRetriever)(nil)
