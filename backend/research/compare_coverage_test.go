package research

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
)

func TestCompareSuggestionRequiresBothWorksInSearchHits(t *testing.T) {
	works := []search.Work{
		{ID: 1, Title: "The Social Cancer", Authors: []string{"J. Rizal"}, Year: 1912, Kind: "book"},
		{ID: 2, Title: "The Underdogs", Authors: []string{"M. Azuela"}, Year: 1915, Kind: "book"},
	}
	deps := compareDeps(compareAnswer(aClaim, aGeneralQuestion, "The Social Cancer", "The Underdogs"))
	deps.Works = func(context.Context) ([]search.Work, error) { return works, nil }
	deps.Search = func(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
		switch req.DocumentIDs[0] {
		case 1:
			return search.SearchResponse{Hits: []search.Hit{{DocumentID: 1, Title: "The Social Cancer", Passage: aGeneralQuestion}}}, nil
		case 2:
			return search.SearchResponse{Hits: []search.Hit{{DocumentID: 2, Title: "The Underdogs", Passage: "a passage unrelated to the topic"}}}, nil
		}
		return search.SearchResponse{}, nil
	}
	_, err := GenerateSuggestions(t.Context(), deps, methodCompareSources, search.Facets{}, works)
	if err == nil {
		t.Fatal("a pair whose second work never contained a question term was accepted")
	}
}

func TestCompareSuggestionAcceptsAPairBothOfWhichSearchReturns(t *testing.T) {
	works := []search.Work{
		{ID: 1, Title: "The Social Cancer", Authors: []string{"J. Rizal"}, Year: 1912, Kind: "book"},
		{ID: 2, Title: "The Underdogs", Authors: []string{"M. Azuela"}, Year: 1915, Kind: "book"},
	}
	deps := compareDeps(compareAnswer(aClaim, aGeneralQuestion, "The Social Cancer", "The Underdogs"))
	deps.Works = func(context.Context) ([]search.Work, error) { return works, nil }
	deps.Search = func(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
		switch req.DocumentIDs[0] {
		case 1:
			return search.SearchResponse{Hits: []search.Hit{{DocumentID: 1, Title: "The Social Cancer", Passage: aGeneralQuestion}}}, nil
		case 2:
			return search.SearchResponse{Hits: []search.Hit{{DocumentID: 2, Title: "The Underdogs", Passage: aGeneralQuestion}}}, nil
		}
		return search.SearchResponse{}, nil
	}
	got, err := GenerateSuggestions(t.Context(), deps, methodCompareSources, search.Facets{}, works)
	if err != nil {
		t.Fatalf("a pair both works support was refused: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d examples, want one", len(got))
	}
}

func TestCompareSuggestionFallbackRefusesATopicThatMatchesNeitherWork(t *testing.T) {
	works := []search.Work{
		{ID: 1, Title: "The Social Cancer", Topics: []string{"philippines", "colonialism"}, Sections: []string{"Chapter One"}},
		{ID: 2, Title: "The Underdogs", Topics: []string{"mexico", "revolution"}, Sections: []string{"Part One"}},
	}
	deps := compareDeps(compareAnswer(aClaim, aGeneralQuestion, "The Social Cancer", "The Underdogs"))
	deps.Works = func(context.Context) ([]search.Work, error) { return works, nil }
	if _, err := GenerateSuggestions(t.Context(), deps, methodCompareSources, search.Facets{}, works); err == nil {
		t.Fatal("a pair with no topic or section overlap with the question was accepted without search")
	}
}

func TestCompareSuggestionFallbackAcceptsSharedTopicOrSectionTerms(t *testing.T) {
	works := []search.Work{
		{ID: 1, Title: "The Social Cancer", Topics: []string{"philippines"}, Sections: []string{"The Commune and the Colony"}},
		{ID: 2, Title: "The Underdogs", Topics: []string{"mexico"}, Sections: []string{"After the Commune"}},
	}
	question := "Does the Commune show workers can govern?"
	deps := compareDeps(compareAnswer(aClaim, question, "The Social Cancer", "The Underdogs"))
	deps.Works = func(context.Context) ([]search.Work, error) { return works, nil }
	got, err := GenerateSuggestions(t.Context(), deps, methodCompareSources, search.Facets{}, works)
	if err != nil {
		t.Fatalf("a pair whose sections match the question was refused: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d examples, want one", len(got))
	}
}

type coverageRetriever struct {
	byDocument map[int64][]search.Hit
	all        []search.Hit
}

func (r *coverageRetriever) Search(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
	if len(req.DocumentIDs) == 1 {
		return search.SearchResponse{Hits: r.byDocument[req.DocumentIDs[0]]}, nil
	}
	if len(req.DocumentIDs) > 1 {
		var hits []search.Hit
		for _, id := range req.DocumentIDs {
			hits = append(hits, r.byDocument[id]...)
		}
		return search.SearchResponse{Hits: hits}, nil
	}
	return search.SearchResponse{Hits: r.all}, nil
}

func (r *coverageRetriever) Fetch(context.Context, search.FetchRequest) (search.FetchResult, error) {
	return search.FetchResult{}, nil
}

func (r *coverageRetriever) Expand(context.Context, int64) (reading.Unit, error) {
	return reading.Unit{}, nil
}

func (r *coverageRetriever) ExpandWhole(context.Context, int64) (reading.Unit, int, error) {
	return reading.Unit{}, 0, nil
}

func (r *coverageRetriever) ListFacets(context.Context) (search.Facets, error) {
	return search.Facets{}, nil
}

func TestAConfinedComparisonRefusesAWorkWithNoEvidence(t *testing.T) {
	retriever := &coverageRetriever{
		byDocument: map[int64][]search.Hit{
			781: {{DocumentID: 781, Title: "A Study of Uneven Growth"}},
		},
		all: []search.Hit{
			{DocumentID: 781, Title: "A Study of Uneven Growth"},
			{DocumentID: 1438, Title: "Economic Development"},
			{DocumentID: 2001, Title: "Paris Commune 150"},
		},
	}
	svc := &Service{Harvest: HarvestDeps{
		Store:     titledStore{&fakeTitles{known: map[string]int64{"A Study of Uneven Growth": 781, "Economic Development": 1438}}},
		Retriever: retriever,
		Model:     &scriptModel{repeat: `[]`},
	}}
	raw, err := json.Marshal(Plan{
		Method:    methodCompareSources,
		FocusOnly: true,
		Concepts: []Concept{
			{ID: "w1", Term: "A Study of Uneven Growth", Kind: "work"},
			{ID: "w2", Term: "Economic Development", Kind: "work"},
		},
		SubQuestions: []SubQuestion{{ID: "q1", Text: "How do they compare?", Queries: []string{"compare works"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	step, err := svc.harvestStep(context.Background(), store.ResearchJob{
		ID: uuid.New(), Question: "Does the Commune show workers can govern?", Plan: raw,
	})
	if err != nil {
		t.Fatalf("harvestStep: %v", err)
	}
	if step.Next != Failed || !strings.HasPrefix(step.Reason, "compare_work_uncovered") {
		t.Fatalf("next=%v reason=%q, want a coverage failure", step.Next, step.Reason)
	}
	if !strings.Contains(step.Reason, "Economic Development") {
		t.Fatalf("the failed work is not named: %q", step.Reason)
	}
	if !strings.Contains(step.Reason, "Paris Commune 150") {
		t.Fatalf("the alternative works were not surfaced: %q", step.Reason)
	}
	sentence := FailureSentence(methodCompareSources, step.Reason)
	if !strings.Contains(sentence, "Paris Commune 150") {
		t.Fatalf("the failure sentence did not surface the alternatives: %q", sentence)
	}
	if code := FailureCode(step.Reason); code != "compare_work_uncovered" {
		t.Fatalf("FailureCode = %q, want compare_work_uncovered", code)
	}
}

func TestAConfinedComparisonWithEvidenceFromBothWorksProceeds(t *testing.T) {
	retriever := &coverageRetriever{
		byDocument: map[int64][]search.Hit{
			781:  {{DocumentID: 781, Title: "A Study of Uneven Growth"}},
			1438: {{DocumentID: 1438, Title: "Economic Development"}},
		},
	}
	svc := &Service{Harvest: HarvestDeps{
		Store:     titledStore{&fakeTitles{known: map[string]int64{"A Study of Uneven Growth": 781, "Economic Development": 1438}}},
		Retriever: retriever,
		Model:     &scriptModel{repeat: `[]`},
	}}
	raw, err := json.Marshal(Plan{
		Method:    methodCompareSources,
		FocusOnly: true,
		Concepts: []Concept{
			{ID: "w1", Term: "A Study of Uneven Growth", Kind: "work"},
			{ID: "w2", Term: "Economic Development", Kind: "work"},
		},
		SubQuestions: []SubQuestion{{ID: "q1", Text: "How do they compare?", Queries: []string{"compare works"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	step, err := svc.harvestStep(context.Background(), store.ResearchJob{
		ID: uuid.New(), Question: "How do they compare?", Plan: raw,
	})
	if err != nil {
		t.Fatalf("harvestStep: %v", err)
	}
	if step.Next == Failed && strings.HasPrefix(step.Reason, "compare_work_uncovered") {
		t.Fatalf("a pair both works support was refused: %q", step.Reason)
	}
}
