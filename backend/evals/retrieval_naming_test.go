package evals_test

import (
	"context"
	"testing"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/search"
)

// TestRetrieval_namesEveryRankedDocument is the difference between a score and a
// diagnosis.
//
// A run that reports "recall@5 = 0.33" leaves a reader unable to act. The same run
// reporting that the top five were three chunks of one work and two chunks of an
// adjacent one says exactly what went wrong. So every ranked item must carry the
// document it actually is, not only the gold items.
func TestRetrieval_namesEveryRankedDocument(t *testing.T) {
	hits := []search.Hit{
		{ChunkIDs: []int64{1}, DocumentID: 10, Score: 0.9, Ordinal: 0, Kind: contract.KindBook, Title: "A Book"},
		{ChunkIDs: []int64{2}, DocumentID: 11, Score: 0.8, Ordinal: 0, Kind: contract.KindArticle, Title: "An Article"},
		{ChunkIDs: []int64{3}, DocumentID: 12, Score: 0.7, Ordinal: 0, Kind: contract.KindBook, Title: "Another Book"},
	}
	retriever := &search.FakeRetriever{
		SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: hits}, nil
		},
	}
	// The resolver names every document the retriever can return, which is what a
	// real implementation does: it knows its own corpus.
	names := map[int64]evals.DocumentRef{
		10: {DocumentID: 10, Provider: "sample", ExternalID: "pg-1", Title: "A Book"},
		11: {DocumentID: 11, Provider: "sample", ExternalID: "pg-2", Title: "An Article"},
		12: {DocumentID: 12, Provider: "sample", ExternalID: "pg-3", Title: "Another Book"},
	}
	run := evals.NewRetrievalRunner(evals.RetrievalOptions{
		Set: evals.Set{Name: "s", Questions: []evals.Question{{
			ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral, Question: "Q?",
			Gold:  []evals.GoldItem{{Provider: "sample", ExternalID: "pg-1"}},
			Notes: "n",
		}}},
		Retriever: retriever,
		Resolve: func(context.Context, []string) (map[string]evals.DocumentRef, error) {
			out := make(map[string]evals.DocumentRef, len(names))
			for _, ref := range names {
				out[evals.DocumentKey(ref.Provider, ref.ExternalID)] = ref
			}
			return out, nil
		},
	})
	report, err := run.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	ranked := report.Questions[0].Ranked
	if len(ranked) != 3 {
		t.Fatalf("ranked = %d, want 3", len(ranked))
	}
	for i, want := range []string{"A Book", "An Article", "Another Book"} {
		if ranked[i].Title != want {
			t.Errorf("rank %d title = %q, want %q", i+1, ranked[i].Title, want)
		}
	}
	// A hit outside gold is the most useful thing in a failing report, so it must be
	// named too rather than left as a bare id.
	if ranked[1].ExternalID != "pg-2" {
		t.Errorf("non-gold hit external id = %q, want pg-2", ranked[1].ExternalID)
	}
}

// TestRetrieval_unnamedDocumentStillHasAnID checks the fallback: a document the
// resolver does not know must still be identifiable, never blank.
func TestRetrieval_unnamedDocumentStillHasAnID(t *testing.T) {
	retriever := &search.FakeRetriever{
		SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{
				{ChunkIDs: []int64{1}, DocumentID: 99, Score: 1, Ordinal: 0},
			}}, nil
		},
	}
	run := evals.NewRetrievalRunner(evals.RetrievalOptions{
		Set: evals.Set{Name: "s", Questions: []evals.Question{{
			ID: "q1", Kind: evals.KindLookup, Class: evals.ClassGeneral, Question: "Q?",
			Gold:  []evals.GoldItem{{Provider: "sample", ExternalID: "pg-1"}},
			Notes: "n",
		}}},
		Retriever: retriever,
		Resolve: func(context.Context, []string) (map[string]evals.DocumentRef, error) {
			return map[string]evals.DocumentRef{}, nil
		},
	})
	report, err := run.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	ranked := report.Questions[0].Ranked
	if len(ranked) != 1 || ranked[0].DocumentID != 99 {
		t.Fatalf("ranked = %+v, want the document id kept", ranked)
	}
}
