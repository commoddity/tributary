package research

import (
	"context"
	"errors"
	"fmt"
	"strings"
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

// TestResolveScopeConfinesAQuestionToTheNamedWorks covers the original bug: a
// question named a book, the search matched articles written about that book, and
// the model correctly found nothing quotable in commentary.
//
// Two works, not one. A single named work is a monograph rather than a comparison,
// and confining six sub-questions to it is what returned a one-source report for a
// six-source question; one held work now leaves the search corpus-wide.
func TestResolveScopeConfinesAQuestionToTheNamedWorks(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{
		"How Europe Underdeveloped Africa": 781,
		"Decolonial Marxism":               1438,
	}}
	plan := Plan{Concepts: []Concept{
		{ID: "c1", Term: "Walter Rodney", Kind: "actor"},
		{ID: "c2", Term: "How Europe Underdeveloped Africa", Kind: "work"},
		{ID: "c3", Term: "Decolonial Marxism", Kind: "work"},
		{ID: "c4", Term: "colonial extraction", Kind: "concept"},
	}}
	svc := &Service{}
	scope := svc.resolveScope(context.Background(), resolver, plan)
	if scope == nil {
		t.Fatal("two named works were not scoped")
	}
	if len(scope.DocumentIDs) != 2 || scope.DocumentIDs[0] != 781 || scope.DocumentIDs[1] != 1438 {
		t.Fatalf("scope ids = %v", scope.DocumentIDs)
	}
	// Only works are looked up. Sending every concept as a candidate title would
	// risk scoping a question to a book that merely shares a word.
	if len(resolver.calls) != 2 {
		t.Fatalf("resolved %v", resolver.calls)
	}
}

// TestOneHeldWorkDoesNotScope pins the floor. Confining a question to a single
// book is how a reader asking about six sources received a report on one.
func TestOneHeldWorkDoesNotScope(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{"How Europe Underdeveloped Africa": 781}}
	plan := Plan{Concepts: []Concept{
		{ID: "c1", Term: "How Europe Underdeveloped Africa", Kind: "work"},
		{ID: "c2", Term: "Class Struggles in Tanzania", Kind: "work"},
	}}
	if scope := (&Service{}).resolveScope(context.Background(), resolver, plan); scope != nil {
		t.Fatalf("scoped to %v with only one work held", scope.DocumentIDs)
	}
}

// TestResolveScopeGivesUpWhenFewerThanTwoNamedWorksAreHeld is the reader's report:
// a plan naming four books, of which the corpus held one, confined six
// sub-questions to that one book. They asked for a synthesis across several works
// and got a report on a single author with no articles at all.
func TestResolveScopeGivesUpWhenFewerThanTwoNamedWorksAreHeld(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{
		"The Wretched of the Earth": 783,
	}}
	plan := Plan{Concepts: []Concept{
		{ID: "c1", Term: "The Wretched of the Earth", Kind: "work"},
		{ID: "c2", Term: "Class Struggles in Tanzania", Kind: "work"},
		{ID: "c3", Term: "Imperialism: Pioneer of Capitalism", Kind: "work"},
		{ID: "c4", Term: "national bourgeoisie", Kind: "concept"},
	}}
	if scope := (&Service{}).resolveScope(context.Background(), resolver, plan); scope != nil {
		t.Fatalf("scoped to %v with three works missing; the search should stay corpus-wide", scope.DocumentIDs)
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
		t.Fatalf("an idea was scoped to documents %v", scope.DocumentIDs)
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

// TestHarvestScopesTheSearchAndFallsBack covers the harvest behaviour a scoped
// sub-question needs: the search runs against the document id, the per-document
// cap is lifted so a book is not limited to three of its passages, only prose is
// searched, and an empty scoped result still falls back to the corpus once.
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
		Scope:     &SubQuestionScope{Titles: []string{"The Book"}, DocumentIDs: []int64{42}},
		Config:    HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	}
	if _, err := Harvest(context.Background(), testResearchJob(t), plan, deps); err != nil {
		t.Fatal(err)
	}
	if len(retriever.calls) < 2 {
		t.Fatalf("searches = %d, want the scoped one and the fallback", len(retriever.calls))
	}
	first := retriever.calls[0]
	if got := first.DocumentIDs; len(got) != 1 || got[0] != 42 {
		t.Fatalf("first search scope = %v", got)
	}
	// A question about one work must be able to read more than three passages of
	// it: the configured cap is what limits a broad query, and applying it here
	// was the bug.
	if first.MaxPerDocument != search.MaxPerDocumentUnlimited {
		t.Fatalf("per-document cap = %d, want unlimited for a scoped search", first.MaxPerDocument)
	}
	// The index names every term a query contains and can never answer one.
	if !first.ProseOnly {
		t.Fatal("a research search did not exclude non-prose sections")
	}
	// The scoped window is wider than the corpus-wide one, which is the point.
	if first.Limit <= harvestCandidates {
		t.Fatalf("scoped candidate window = %d, want more than the unscoped %d", first.Limit, harvestCandidates)
	}
	// The fallback searches the corpus, and stays prose-only.
	found := false
	for _, call := range retriever.calls[1:] {
		if len(call.DocumentIDs) == 0 {
			found = true
			if !call.ProseOnly {
				t.Fatal("the corpus fallback searched non-prose sections")
			}
		}
	}
	if !found {
		t.Fatal("no corpus fallback was made")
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

// TestShortlistPromptStaysWithinItsBudget is the failure that made a whole job
// return no evidence: 24 candidates of the median length produced a prompt of
// about 44,000 characters, the model spent its whole output budget thinking and
// returned nothing, and every sub-question looked like a corpus with nothing to
// say. The bound is characters, not candidates, because chunk length varies by
// an order of magnitude.
func TestShortlistPromptStaysWithinItsBudget(t *testing.T) {
	hits := make([]search.Hit, 0, 40)
	passage := strings.Repeat("a passage of about two thousand characters. ", 50)
	for i := range 40 {
		hits = append(hits, search.Hit{
			ChunkIDs: []int64{int64(i + 1)}, Title: "A Book", Passage: passage,
			SectionPath: []string{"5"},
		})
	}
	sub := SubQuestion{ID: "q1", Text: "What does it argue?", Rationale: "Because."}
	prompt := shortlistPrompt("base prompt", store.ResearchJob{Question: "q"}, sub, "literature-review", nil, "a query", hits)

	// The passage portion must respect the budget. The prompt also carries the
	// method body and the instruction text, so the check is that the passages
	// alone did not exceed it plus one clip's worth of slack.
	if len(prompt) > shortlistBudget+shortlistClip+4000 {
		t.Fatalf("shortlist prompt is %d characters, budget is %d", len(prompt), shortlistBudget)
	}
	// And it must actually bound the work: 40 long candidates cannot all appear.
	if strings.Count(prompt, "- chunk ") > 20 {
		t.Fatalf("shortlist showed %d candidates", strings.Count(prompt, "- chunk "))
	}
	// The model is told the list was cut, so it judges from what it has rather
	// than assuming the results ended.
	if !strings.Contains(prompt, "further results were not shown") {
		t.Fatal("the shortlist did not say it was truncated")
	}
}

// TestScopeDecisionIsTheSameOneTheCardReports keeps the promise and the search in
// step. The card's note depends on whether the harvest is confined to the named
// works; if those two decisions were computed separately they would eventually
// disagree, and the reader would see a closed list while the search ranged over
// the whole corpus.
func TestScopeDecisionIsTheSameOneTheCardReports(t *testing.T) {
	known := map[string]int64{
		"How Europe Underdeveloped Africa": 781,
		"Decolonial Marxism":               1438,
	}
	svc := &Service{}
	cases := []struct {
		name   string
		terms  []string
		scoped bool
	}{
		{name: "every work held", terms: []string{"How Europe Underdeveloped Africa", "Decolonial Marxism"}, scoped: true},
		{name: "one work missing", terms: []string{"How Europe Underdeveloped Africa", "A Book We Lack"}, scoped: false},
		{name: "none held", terms: []string{"A Book We Lack"}, scoped: false},
		{name: "no works named", terms: nil, scoped: false},
	}
	for _, c := range cases {
		plan := Plan{}
		for i, term := range c.terms {
			plan.Concepts = append(plan.Concepts, Concept{ID: fmt.Sprintf("w%d", i), Term: term, Kind: "work"})
		}
		resolver := &fakeTitles{known: known}
		scope := svc.resolveScope(context.Background(), resolver, plan)
		if got := scope != nil; got != c.scoped {
			t.Errorf("%s: resolveScope scoped = %v, want %v", c.name, got, c.scoped)
		}
	}
}

// TestThePreviewSearchesThePlanAndListsDistinctWorks is the reader's report: the
// plan card showed one book under "Starting points", then the report cited
// thirty-eight works. The card was honest and useless — a reader approving a plan
// wants the shape of what will be read, not the titles the model happened to name.
func TestThePreviewSearchesThePlanAndListsDistinctWorks(t *testing.T) {
	retriever := &capturingRetriever{hits: []search.Hit{
		{DocumentID: 1, Title: "First Work", Authors: []string{"A. Author"}},
		{DocumentID: 1, Title: "First Work", Authors: []string{"A. Author"}},
		{DocumentID: 2, Title: "Second Work"},
		{DocumentID: 0, Title: ""},
	}}
	svc := &Service{Harvest: HarvestDeps{Retriever: retriever}}
	plan := Plan{Concepts: []Concept{
		{ID: "c1", Term: "national bourgeoisie", Kind: "concept"},
		{ID: "c2", Term: "comprador", Kind: "concept"},
		{ID: "w1", Term: "A Named Book", Kind: "work"},
		{ID: "a1", Term: "Walter Rodney", Kind: "actor"},
	}}

	got := svc.expectedSources(context.Background(), plan)

	if retriever.queries == 0 {
		t.Fatal("the preview did not search; the card has nothing to preview with")
	}
	// One work once, so the list is a set of sources rather than of hits.
	if len(got) != 2 {
		t.Fatalf("listed %d works, want 2 distinct: %+v", len(got), got)
	}
	// The query is the plan's ideas, not the titles it named: a title in the query
	// makes the book's own title page the best match, which is the thing scoped
	// search exists to avoid.
	if strings.Contains(retriever.lastQuery, "A Named Book") {
		t.Fatalf("the preview query included a named work: %q", retriever.lastQuery)
	}
	if !strings.Contains(retriever.lastQuery, "national bourgeoisie") {
		t.Fatalf("the preview query missed the plan's idea: %q", retriever.lastQuery)
	}
}

// TestAPreviewFailureIsNotAnError keeps the checkpoint safe. The preview is a
// convenience; a retrieval fault must not stop a reader approving a good plan.
func TestAPreviewFailureIsNotAnError(t *testing.T) {
	svc := &Service{Harvest: HarvestDeps{Retriever: &capturingRetriever{err: errors.New("index down")}}}
	plan := Plan{Concepts: []Concept{{ID: "c1", Term: "an idea", Kind: "concept"}}}
	if got := svc.expectedSources(context.Background(), plan); got != nil {
		t.Fatalf("got %+v, want nothing", got)
	}
}

// capturingRetriever records the preview query and answers with fixed hits.
type capturingRetriever struct {
	hits      []search.Hit
	err       error
	queries   int
	lastQuery string
}

func (c *capturingRetriever) Search(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
	c.queries++
	c.lastQuery = req.Query
	if c.err != nil {
		return search.SearchResponse{}, c.err
	}
	return search.SearchResponse{Hits: c.hits}, nil
}

func (c *capturingRetriever) Fetch(context.Context, search.FetchRequest) (search.FetchResult, error) {
	return search.FetchResult{}, nil
}

func (c *capturingRetriever) Expand(context.Context, int64) (reading.Unit, error) {
	return reading.Unit{}, nil
}

func (c *capturingRetriever) ExpandWhole(context.Context, int64) (reading.Unit, int, error) {
	return reading.Unit{}, 0, nil
}

func (c *capturingRetriever) ListFacets(context.Context) (search.Facets, error) {
	return search.Facets{}, nil
}

// TestResolveScopeSkipsAWorkTheCorpusLacks keeps the default honest: no match
