package research

import (
	"context"
	"errors"
	"testing"

	"github.com/commoddity/tributary/internal/reading"
	"github.com/commoddity/tributary/internal/search"
	"github.com/commoddity/tributary/internal/store"
)

// fakeTitles resolves a fixed set of titles.
type fakeTitles struct {
	known map[string]int64
	calls []string
}

func (f *fakeTitles) ResolveDocumentTitles(_ context.Context, titles []string) (map[string]store.DocumentTitle, error) {
	f.calls = append(f.calls, titles...)
	out := map[string]store.DocumentTitle{}
	for _, title := range titles {
		if id, ok := f.known[title]; ok {
			out[title] = store.DocumentTitle{ID: id, Title: title}
		}
	}
	return out, nil
}

// TestResolveScopeConfinesAQuestionToTheNamedWork is the bug that made a good
// question produce a report full of "the evidence does not contain...". The
// question named a book, the search matched articles about that book, and the
// model correctly found nothing quotable in commentary.
func TestResolveScopeConfinesAQuestionToTheNamedWork(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{"How Europe Underdeveloped Africa": 781}}
	plan := Plan{Concepts: []Concept{
		{ID: "c1", Term: "Walter Rodney", Kind: "actor"},
		{ID: "c2", Term: "How Europe Underdeveloped Africa", Kind: "work"},
		{ID: "c3", Term: "colonial extraction", Kind: "concept"},
	}}
	svc := &Service{}
	scope := svc.resolveScope(context.Background(), resolver, plan)
	if scope == nil {
		t.Fatal("a named work was not scoped")
	}
	if scope.DocumentID != 781 || scope.Title != "How Europe Underdeveloped Africa" {
		t.Fatalf("scope = %+v", scope)
	}
	// Only the work is looked up. Sending every concept as a candidate title
	// would risk scoping a question to a book that merely shares a word.
	if len(resolver.calls) != 1 {
		t.Fatalf("resolved %v", resolver.calls)
	}
}

// TestResolveScopeSkipsAWorkTheCorpusLacks keeps the default honest: no match
// means corpus-wide search, never an empty scope that would find nothing.
func TestResolveScopeSkipsAWorkTheCorpusLacks(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{}}
	plan := Plan{Concepts: []Concept{{ID: "c1", Term: "A Book We Do Not Have", Kind: "work"}}}
	if scope := (&Service{}).resolveScope(context.Background(), resolver, plan); scope != nil {
		t.Fatalf("scope = %+v, want none", scope)
	}
}

// TestResolveScopeIgnoresIdeas stops a subject word from becoming a scope: only
// a work is a document, and a concept is not.
func TestResolveScopeIgnoresIdeas(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{"colonial extraction": 12}}
	plan := Plan{Concepts: []Concept{{ID: "c1", Term: "colonial extraction", Kind: "concept"}}}
	if scope := (&Service{}).resolveScope(context.Background(), resolver, plan); scope != nil {
		t.Fatalf("an idea was scoped to document %d", scope.DocumentID)
	}
}

// recordingRetriever records each request and answers with nothing, which is
// what triggers the fallback path.
type recordingRetriever struct {
	calls []search.SearchRequest
}

func (r *recordingRetriever) Search(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
	r.calls = append(r.calls, req)
	return search.SearchResponse{}, nil
}

func (r *recordingRetriever) Fetch(context.Context, search.FetchRequest) (search.FetchResult, error) {
	return search.FetchResult{}, errors.New("not used")
}

func (r *recordingRetriever) Expand(context.Context, int64) (reading.Unit, error) {
	return reading.Unit{}, errors.New("not used")
}

func (r *recordingRetriever) ExpandWhole(context.Context, int64) (reading.Unit, int, error) {
	return reading.Unit{}, 0, errors.New("not used")
}

func (r *recordingRetriever) ListFacets(context.Context) (search.Facets, error) {
	return search.Facets{}, nil
}

// TestHarvestScopesTheSearchAndFallsBack covers both halves of the harvest
// behaviour: the scoped search runs with the document id, and an empty scoped
// result falls back to the corpus once so scoping sharpens rather than caps.
func TestHarvestScopesTheSearchAndFallsBack(t *testing.T) {
	retriever := &recordingRetriever{}
	plan := Plan{
		Version: "v1", Method: "literature-review",
		SubQuestions: []SubQuestion{{
			ID: "q1", Text: "What does the book argue?", Queries: []string{"the argument"},
			Rationale: "Locates the argument.",
		}},
		Concepts:  []Concept{{ID: "c1", Term: "The Book", Kind: "work"}},
		Relations: []Relation{},
	}
	deps := HarvestDeps{
		Retriever: retriever,
		Model:     &scriptModel{repeat: `[]`},
		Store:     newEvidenceMem(),
		Scope:     &SubQuestionScope{Title: "The Book", DocumentID: 42},
		Config:    HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	}
	if _, err := Harvest(context.Background(), testResearchJob(t), plan, deps); err != nil {
		t.Fatal(err)
	}
	if len(retriever.calls) != 2 {
		t.Fatalf("searches = %d, want the scoped one and the fallback", len(retriever.calls))
	}
	if got := retriever.calls[0].DocumentIDs; len(got) != 1 || got[0] != 42 {
		t.Fatalf("first search scope = %v", got)
	}
	if got := retriever.calls[1].DocumentIDs; len(got) != 0 {
		t.Fatalf("fallback search was still scoped: %v", got)
	}
}

// TestHarvestWithoutScopeSearchesTheCorpus pins the default: no named work
// means no document filter, not a broken filter.
func TestHarvestWithoutScopeSearchesTheCorpus(t *testing.T) {
	retriever := &recordingRetriever{}
	plan := Plan{
		Version: "v1", Method: "literature-review",
		SubQuestions: []SubQuestion{{
			ID: "q1", Text: "What is argued?", Queries: []string{"the argument"},
			Rationale: "Locates the argument.",
		}},
		Concepts: []Concept{{ID: "c1", Term: "an idea", Kind: "concept"}},
	}
	deps := HarvestDeps{
		Retriever: retriever,
		Model:     &scriptModel{repeat: `[]`},
		Store:     newEvidenceMem(),
		Config:    HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	}
	if _, err := Harvest(context.Background(), testResearchJob(t), plan, deps); err != nil {
		t.Fatal(err)
	}
	if len(retriever.calls) != 1 {
		t.Fatalf("searches = %d, want one", len(retriever.calls))
	}
	if len(retriever.calls[0].DocumentIDs) != 0 {
		t.Fatalf("an unscoped question was filtered: %v", retriever.calls[0].DocumentIDs)
	}
}

func testResearchJob(t *testing.T) store.ResearchJob {
	t.Helper()
	return store.ResearchJob{ID: uuidMust(t), State: string(Harvesting), Question: "What does the book argue?"}
}
