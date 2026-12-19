package evals_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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
	closeTo(t, "recall@5", report.Scores.Recall[5], 1)
	if report.Scores.MRR != 0.5 {
		t.Fatalf("mrr = %v, want 0.5", report.Scores.MRR)
	}
}

func emptyResolve(context.Context, []string) (map[string]evals.DocumentRef, error) {
	return map[string]evals.DocumentRef{}, nil
}

func TestRetrieveOnly_warnsAboutAbsentGoldWithoutZeroing(t *testing.T) {
	h := &retrievalHarness{hits: []search.Hit{{
		ChunkIDs: []int64{1}, DocumentID: 1, Score: 1, Provider: "sample", Kind: contract.KindBook,
	}}}
	set := evals.Set{Name: "s", Questions: []evals.Question{
		{
			ID: "q1", Kind: evals.KindLookup, Class: evals.ClassGeneral, Question: "What is X?",
			Gold:  []evals.GoldItem{{Provider: "sample", ExternalID: "pg-7166"}},
			Notes: "n",
		},
		{
			ID: "q2", Kind: evals.KindLookup, Class: evals.ClassGeneral, Question: "What is Y?",
			Gold:  []evals.GoldItem{{Provider: "sample", ExternalID: "pg-missing"}},
			Notes: "n",
		},
	}}
	run := evals.NewRetrievalRunner(evals.RetrievalOptions{
		Set:       set,
		Retriever: h.retriever(),
		Resolve: func(_ context.Context, _ []string) (map[string]evals.DocumentRef, error) {
			return map[string]evals.DocumentRef{
				"sample/pg-7166": {DocumentID: 1, Provider: "sample", ExternalID: "pg-7166"},
			}, nil
		},
	})
	report, err := run.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if report.Scores.ScoredCount != 1 {
		t.Fatalf("scored = %d, want 1 (the present-gold question only)", report.Scores.ScoredCount)
	}
	if len(report.MissingGold) != 1 || report.MissingGold[0] != "sample/pg-missing" {
		t.Fatalf("missing gold = %v, want [sample/pg-missing]", report.MissingGold)
	}
	if report.Scores.Recall[5] != 1 {
		t.Fatalf("recall@5 = %v, want 1: an absent-gold question must not change the present one", report.Scores.Recall[5])
	}
	foundWarning := false
	for _, w := range report.Warnings {
		if strings.Contains(w, "q2") && strings.Contains(w, "sample/pg-missing") {
			foundWarning = true
		}
	}
	if !foundWarning {
		t.Fatalf("warnings = %v, want one naming q2 and sample/pg-missing", report.Warnings)
	}
	for _, q := range report.Questions {
		if q.ID == "q2" {
			if q.Scored {
				t.Fatal("q2 was scored despite its gold document being absent")
			}
			if !strings.Contains(q.Failure, "sample/pg-missing") {
				t.Fatalf("q2 failure = %q, want the absent gold key named", q.Failure)
			}
		}
	}
}

func TestRetrieveOnly_absentGoldIsNotAZero(t *testing.T) {
	h := &retrievalHarness{hits: []search.Hit{{
		ChunkIDs: []int64{1}, DocumentID: 1, Score: 1, Provider: "sample", Kind: contract.KindBook,
	}}}
	run := evals.NewRetrievalRunner(evals.RetrievalOptions{
		Set: evals.Set{Name: "s", Questions: []evals.Question{{
			ID: "q1", Kind: evals.KindLookup, Class: evals.ClassGeneral, Question: "Q?",
			Gold:  []evals.GoldItem{{Provider: "sample", ExternalID: "pg-missing"}},
			Notes: "n",
		}}},
		Retriever: h.retriever(),
		Resolve:   emptyResolve,
	})
	report, err := run.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if report.Scores.ScoredCount != 0 {
		t.Fatalf("scored = %d, want 0: absent gold must not enter the scored denominator", report.Scores.ScoredCount)
	}
	if report.Scores.Recall[5] != 0 || report.Scores.NDCG != 0 || report.Scores.MRR != 0 {
		t.Fatalf("scores = %+v, want zeros only because nothing was scored, not a measured zero", report.Scores)
	}
	if len(report.MissingGold) != 1 {
		t.Fatalf("missing gold = %v, want one entry", report.MissingGold)
	}
	if report.Questions[0].Scored {
		t.Fatal("the question was marked scored with absent gold")
	}
}

func TestReportMarkdown_warnsAboutMissingGold(t *testing.T) {
	r := evals.Report{
		Set:       "public-sample",
		StartedAt: "2026-12-19T00:00:00Z",
		Warnings:  []string{"gold document sample/pg-missing for question q1 is absent from the local database"},
	}
	md := r.Markdown()
	if !strings.Contains(md, "**Warnings.**") {
		t.Fatalf("report does not render a warnings block:\n%s", md)
	}
	if !strings.Contains(md, "sample/pg-missing") {
		t.Fatalf("warning does not name the missing gold document:\n%s", md)
	}
}

func TestReportJSON_carriesWarnings(t *testing.T) {
	dir := t.TempDir()
	r := evals.Report{
		Set:       "public-sample",
		StartedAt: "2026-12-19T00:00:00Z",
		Warnings:  []string{"gold document sample/pg-missing is absent from the local database"},
	}
	if err := r.Write(dir); err != nil {
		t.Fatalf("Write: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got evals.Report
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Warnings) != 1 || !strings.Contains(got.Warnings[0], "sample/pg-missing") {
		t.Fatalf("warnings round trip = %v", got.Warnings)
	}
}

func TestMissingGoldWarnings_namesEachAbsentKey(t *testing.T) {
	set := evals.Set{Questions: []evals.Question{
		{ID: "q1", Gold: []evals.GoldItem{{Provider: "sample", ExternalID: "pg-1"}}},
		{ID: "q2", Gold: []evals.GoldItem{{Provider: "sample", ExternalID: "pg-missing"}}},
	}}
	found := map[string]evals.DocumentRef{
		"sample/pg-1": {DocumentID: 1, Provider: "sample", ExternalID: "pg-1"},
	}
	got := evals.MissingGoldWarnings(set, found)
	if len(got) != 1 || !strings.Contains(got[0], "sample/pg-missing") {
		t.Fatalf("warnings = %v, want one naming sample/pg-missing", got)
	}
	if got := evals.MissingGoldWarnings(set, map[string]evals.DocumentRef{
		"sample/pg-1": {DocumentID: 1}, "sample/pg-missing": {DocumentID: 2},
	}); len(got) != 0 {
		t.Fatalf("warnings = %v, want none when every gold key resolves", got)
	}
}
