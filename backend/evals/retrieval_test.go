package evals_test

import (
	"context"
	"testing"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/search"
)

// retrievalHarness records what the retrieval loop asked for, so a test can
// assert the request shape rather than only the score.
type retrievalHarness struct {
	asked []search.SearchRequest
	hits  []search.Hit
}

func (h *retrievalHarness) retriever() *search.FakeRetriever {
	return &search.FakeRetriever{
		SearchFn: func(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
			h.asked = append(h.asked, req)
			return search.SearchResponse{Hits: h.hits}, nil
		},
	}
}

// TestRetrieveOnly_widensTheRequest is the property that makes recall@20 mean
// anything: the default keep is 12, so a request that does not raise the limit
// measures the diversity cap instead of retrieval.
func TestRetrieveOnly_widensTheRequest(t *testing.T) {
	h := &retrievalHarness{hits: []search.Hit{{
		ChunkIDs: []int64{1}, DocumentID: 1, Score: 1, Provider: "sample", Kind: contract.KindBook,
	}}}
	set := evals.Set{
		Name: "s",
		Questions: []evals.Question{{
			ID: "q1", Kind: evals.KindLookup, Class: evals.ClassGeneral,
			Question: "What is X?",
			Gold:     []evals.GoldItem{{Provider: "sample", ExternalID: "pg-7166"}},
			Notes:    "It must say Y.",
		}},
	}
	run := evals.NewRetrievalRunner(evals.RetrievalOptions{
		Set:       set,
		Retriever: h.retriever(),
		Resolve: func(_ context.Context, _ []string) (map[string]evals.DocumentRef, error) {
			return map[string]evals.DocumentRef{
				"sample/pg-7166": {DocumentID: 1, Provider: "sample", ExternalID: "pg-7166"},
			}, nil
		},
	})
	if _, err := run.Run(t.Context()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(h.asked) != 1 {
		t.Fatalf("searches = %d, want 1", len(h.asked))
	}
	req := h.asked[0]
	if req.Limit < 20 {
		t.Fatalf("limit = %d, want at least the deepest cutoff (20)", req.Limit)
	}
	if req.Query != "What is X?" {
		t.Fatalf("query = %q", req.Query)
	}
	if req.ProseOnly != true {
		t.Fatal("retrieval scoring must ask for prose, or an index entry can answer a term-heavy question")
	}
}

// TestRetrieveOnly_makesNoModelCall checks the separation this task exists for:
// retrieval scoring is free apart from the retriever, so it must not answer or
// judge anything.
func TestRetrieveOnly_makesNoModelCall(t *testing.T) {
	h := &retrievalHarness{}
	run := evals.NewRetrievalRunner(evals.RetrievalOptions{
		Set: evals.Set{Name: "s", Questions: []evals.Question{{
			ID: "q1", Kind: evals.KindLookup, Class: evals.ClassGeneral, Question: "Q?",
			Gold: []evals.GoldItem{{Provider: "p", ExternalID: "d1"}}, Notes: "n",
		}}},
		Retriever: h.retriever(),
		Resolve:   emptyResolve,
	})
	report, err := run.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	// No model fields exist on this report; the assertion is that it completed
	// with no chain wired at all.
	if report == nil {
		t.Fatal("no report")
	}
}

// TestRetrieveOnly_skipsQuestionsWithNothingToFind checks that absent-work and
// unanswerable questions are recorded as not scored rather than dividing recall
// by a denominator that has no gold.
func TestRetrieveOnly_skipsQuestionsWithNothingToFind(t *testing.T) {
	h := &retrievalHarness{}
	run := evals.NewRetrievalRunner(evals.RetrievalOptions{
		Set: evals.Set{Name: "s", Questions: []evals.Question{
			{ID: "absent", Kind: evals.KindLookup, Class: evals.ClassWorkAbsent,
				ExpectedBehaviour: evals.BehaviourRefuse, Question: "Q?", Notes: "n"},
			{ID: "none", Kind: evals.KindUnanswerable, Class: evals.ClassGeneral,
				Question: "Q?", Notes: "n"},
		}},
		Retriever: h.retriever(),
		Resolve:   emptyResolve,
	})
	report, err := run.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(h.asked) != 0 {
		t.Fatalf("searches = %d, want 0: neither question has anything to find", len(h.asked))
	}
	if report.Scores.NotScored != 2 {
		t.Fatalf("not scored = %d, want 2", report.Scores.NotScored)
	}
	if len(report.NotScoredIDs) != 2 {
		t.Fatalf("not-scored ids = %v", report.NotScoredIDs)
	}
}

// TestRetrieveOnly_mapsGoldToRankedItems checks the join: gold is written as
// provider and external id, the retriever returns document ids, and the score
// must still recognise the hit.
func TestRetrieveOnly_mapsGoldToRankedItems(t *testing.T) {
	h := &retrievalHarness{hits: []search.Hit{
		{ChunkIDs: []int64{5}, DocumentID: 2, Score: 0.9, Ordinal: 3, Provider: "sample"},
		{ChunkIDs: []int64{6}, DocumentID: 1, Score: 0.8, Ordinal: 4, Provider: "sample"},
	}}
	run := evals.NewRetrievalRunner(evals.RetrievalOptions{
		Set: evals.Set{Name: "s", Questions: []evals.Question{{
			ID: "q1", Kind: evals.KindTheory, Class: evals.ClassWorkInCorpus,
			Question: "Q?",
			Gold:     []evals.GoldItem{{Provider: "sample", ExternalID: "pg-7166", ChunkOrdinals: []int{4}}},
			Notes:    "n",
		}}},
		Retriever: h.retriever(),
		Resolve: func(context.Context, []string) (map[string]evals.DocumentRef, error) {
			return map[string]evals.DocumentRef{
				"sample/pg-7166": {DocumentID: 1, Provider: "sample", ExternalID: "pg-7166"},
			}, nil
		},
	})
	report, err := run.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	// The gold document is at rank 2, and its gold chunk ordinal 4 is the chunk
	// the retriever reports for it.
	closeTo(t, "recall@5", report.Scores.Recall[5], 1)
	if report.Scores.MRR != 0.5 {
		t.Fatalf("mrr = %v, want 0.5", report.Scores.MRR)
	}
}

func emptyResolve(context.Context, []string) (map[string]evals.DocumentRef, error) {
	return map[string]evals.DocumentRef{}, nil
}
