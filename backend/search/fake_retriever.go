package search

import (
	"context"

	"github.com/commoddity/tributary/backend/reading"
)

// FakeRetriever is a scripted retriever for handler and engine tests.
type FakeRetriever struct {
	SearchFn      func(context.Context, SearchRequest) (SearchResponse, error)
	FetchFn       func(context.Context, FetchRequest) (FetchResult, error)
	ExpandFn      func(context.Context, int64) (reading.Unit, error)
	ExpandWholeFn func(context.Context, int64) (reading.Unit, int, error)
	ListFacetsFn  func(context.Context) (Facets, error)
	CorpusStatsFn func(context.Context) (CorpusStats, error)
	Called        int
	MaxQueryBytes int
}

func (f *FakeRetriever) Search(ctx context.Context, req SearchRequest) (SearchResponse, error) {
	f.Called++
	if f.SearchFn != nil {
		return f.SearchFn(ctx, req)
	}
	max := f.MaxQueryBytes
	if max == 0 {
		max = 2000
	}
	if _, err := Validate(req, max); err != nil {
		return SearchResponse{}, err
	}
	return SearchResponse{Hits: []Hit{}, Warnings: []string{}}, nil
}

func (f *FakeRetriever) Fetch(ctx context.Context, req FetchRequest) (FetchResult, error) {
	f.Called++
	if f.FetchFn != nil {
		return f.FetchFn(ctx, req)
	}
	return FetchResult{}, nil
}

func (f *FakeRetriever) Expand(ctx context.Context, chunkID int64) (reading.Unit, error) {
	f.Called++
	if f.ExpandFn != nil {
		return f.ExpandFn(ctx, chunkID)
	}
	return reading.Unit{}, nil
}

func (f *FakeRetriever) ExpandWhole(ctx context.Context, chunkID int64) (reading.Unit, int, error) {
	f.Called++
	if f.ExpandWholeFn != nil {
		return f.ExpandWholeFn(ctx, chunkID)
	}
	unit, err := f.Expand(ctx, chunkID)
	if err != nil {
		return reading.Unit{}, 0, err
	}
	n, cerr := reading.CountTokens(unit.Text)
	if cerr != nil {
		return reading.Unit{}, 0, cerr
	}
	return unit, n, nil
}

func (f *FakeRetriever) ListFacets(ctx context.Context) (Facets, error) {
	f.Called++
	if f.ListFacetsFn != nil {
		return f.ListFacetsFn(ctx)
	}
	return Facets{Topics: []FacetTopic{}, Sources: []FacetSource{}, Kinds: []FacetKind{}, Dates: []FacetMonth{}}, nil
}

func (f *FakeRetriever) CorpusStats(ctx context.Context) (CorpusStats, error) {
	f.Called++
	if f.CorpusStatsFn != nil {
		return f.CorpusStatsFn(ctx)
	}
	return CorpusStats{Kinds: []FacetKind{}}, nil
}

var _ Retriever = (*FakeRetriever)(nil)
var _ CorpusStatsSource = (*FakeRetriever)(nil)
