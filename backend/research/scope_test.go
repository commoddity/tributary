package research

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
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

func TestResolveScopeConfinesAQuestionToTheNamedWorks(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{
		"A Study of Uneven Growth": 781,
		"Economic Development":     1438,
	}}
	plan := Plan{FocusOnly: true, Concepts: []Concept{
		{ID: "c1", Term: "A. Writer", Kind: "actor"},
		{ID: "c2", Term: "A Study of Uneven Growth", Kind: "work"},
		{ID: "c3", Term: "Economic Development", Kind: "work"},
		{ID: "c4", Term: "colonial extraction", Kind: "concept"},
	}}
	svc := &Service{}
	scope := svc.resolveScope(context.Background(), resolver, plan)
	if scope == nil {
		t.Fatal("two named works under the switch were not scoped")
	}
	if len(scope.DocumentIDs) != 2 || scope.DocumentIDs[0] != 781 || scope.DocumentIDs[1] != 1438 {
		t.Fatalf("scope ids = %v", scope.DocumentIDs)
	}
	if len(resolver.calls) != 2 {
		t.Fatalf("resolved %v", resolver.calls)
	}
}

func TestOneHeldWorkDoesNotScopeWithoutTheSwitch(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{"A Study of Uneven Growth": 781}}
	plan := Plan{Concepts: []Concept{
		{ID: "c1", Term: "A Study of Uneven Growth", Kind: "work"},
		{ID: "c2", Term: "Class in a Small Economy", Kind: "work"},
	}}
	if scope := (&Service{}).resolveScope(context.Background(), resolver, plan); scope != nil {
		t.Fatalf("scoped to %v with the switch off", scope.DocumentIDs)
	}
}

func TestResolveScopeUnderTheSwitchScopesWhatTheLibraryHolds(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{
		"A Study of Uneven Growth": 783,
	}}
	plan := Plan{FocusOnly: true, Concepts: []Concept{
		{ID: "c1", Term: "A Study of Uneven Growth", Kind: "work"},
		{ID: "c2", Term: "Class in a Small Economy", Kind: "work"},
		{ID: "c3", Term: "Expansion in the Modern Era", Kind: "work"},
		{ID: "c4", Term: "domestic trading class", Kind: "concept"},
	}}
	scope := (&Service{}).resolveScope(context.Background(), resolver, plan)
	if scope == nil || len(scope.DocumentIDs) != 1 || scope.DocumentIDs[0] != 783 {
		t.Fatalf("scope = %+v, want the one work the library holds", scope)
	}
}

// TestResolveScopeSkipsAWorkTheCorpusLacks keeps the default honest: no match
// means corpus-wide search, never an empty scope that would find nothing.
func TestResolveScopeSkipsAWorkTheCorpusLacks(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{}}
	plan := Plan{Concepts: []Concept{{ID: "c1", Term: "A Work We Do Not Hold", Kind: "work"}}}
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
	if first.MaxPerDocument != search.MaxPerDocumentUnlimited {
		t.Fatalf("per-document cap = %d, want unlimited for a scoped search", first.MaxPerDocument)
	}
	if !first.ProseOnly {
		t.Fatal("a research search did not exclude non-prose sections")
	}
	if first.Limit <= harvestCandidates {
		t.Fatalf("scoped candidate window = %d, want more than the unscoped %d", first.Limit, harvestCandidates)
	}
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

func TestAStrictScopeNeverFallsBackToTheCorpus(t *testing.T) {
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
		Scope:     &SubQuestionScope{Titles: []string{"The Book"}, DocumentIDs: []int64{42}, OnlyNamedWorks: true},
		Config:    HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	}
	if _, err := Harvest(context.Background(), testResearchJob(t), plan, deps); err != nil {
		t.Fatal(err)
	}
	if len(retriever.calls) == 0 {
		t.Fatal("the strict scope made no search at all")
	}
	for _, call := range retriever.calls {
		if len(call.DocumentIDs) == 0 {
			t.Fatal("a strict scope widened to the whole corpus after an empty search")
		}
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
	prompt := shortlistPrompt("base prompt", store.ResearchJob{Question: "q"}, sub, "literature-review", nil, "a query", hits, "", false)

	if len(prompt) > shortlistBudget+shortlistClip+4000 {
		t.Fatalf("shortlist prompt is %d characters, budget is %d", len(prompt), shortlistBudget)
	}
	if limit := shortlistBudget/shortlistClip + 2; strings.Count(prompt, "- chunk ") > limit {
		t.Fatalf("shortlist showed %d candidates, want at most %d", strings.Count(prompt, "- chunk "), limit)
	}
	if !strings.Contains(prompt, "further results were not shown") {
		t.Fatal("the shortlist did not say it was truncated")
	}
}

func TestScopeDecisionIsTheSameOneTheCardReports(t *testing.T) {
	known := map[string]int64{
		"A Study of Uneven Growth": 781,
		"Economic Development":     1438,
	}
	svc := &Service{}
	cases := []struct {
		name      string
		terms     []string
		focusOnly bool
		scoped    bool
	}{
		{name: "every work held, switch off", terms: []string{"A Study of Uneven Growth", "Economic Development"}},
		{name: "one work missing, switch off", terms: []string{"A Study of Uneven Growth", "A Book We Lack"}},
		{name: "no works named, switch off"},
		{name: "every work held, switch on", terms: []string{"A Study of Uneven Growth", "Economic Development"}, focusOnly: true, scoped: true},
		{name: "one work missing, switch on", terms: []string{"A Study of Uneven Growth", "A Book We Lack"}, focusOnly: true, scoped: true},
		{name: "none held, switch on", terms: []string{"A Book We Lack"}, focusOnly: true},
		{name: "no works named, switch on", focusOnly: true},
	}
	for _, c := range cases {
		plan := Plan{FocusOnly: c.focusOnly}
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

func TestThePreviewSearchesThePlanAndListsDistinctWorks(t *testing.T) {
	retriever := &capturingRetriever{hits: []search.Hit{
		{DocumentID: 1, Title: "First Work", Authors: []string{"A. Author"}},
		{DocumentID: 1, Title: "First Work", Authors: []string{"A. Author"}},
		{DocumentID: 2, Title: "Second Work"},
		{DocumentID: 0, Title: ""},
	}}
	svc := &Service{Harvest: HarvestDeps{Retriever: retriever}}
	plan := Plan{Concepts: []Concept{
		{ID: "c1", Term: "domestic trading class", Kind: "concept"},
		{ID: "c2", Term: "intermediary class", Kind: "concept"},
		{ID: "w1", Term: "A Named Book", Kind: "work"},
		{ID: "a1", Term: "A. Writer", Kind: "actor"},
	}}

	got := svc.expectedSources(context.Background(), plan, nil, store.DefaultScope())

	if retriever.queries == 0 {
		t.Fatal("the preview did not search; the card has nothing to preview with")
	}
	if len(got) != 2 {
		t.Fatalf("listed %d works, want 2 distinct: %+v", len(got), got)
	}
	if strings.Contains(retriever.lastQuery, "A Named Book") {
		t.Fatalf("the preview query included a named work: %q", retriever.lastQuery)
	}
	if !strings.Contains(retriever.lastQuery, "domestic trading class") {
		t.Fatalf("the preview query missed the plan's idea: %q", retriever.lastQuery)
	}
	if len(retriever.lastScope) != 0 {
		t.Fatalf("an unconfined preview was filtered to %v", retriever.lastScope)
	}
}

func TestThePreviewListsARepublishedWorkOnce(t *testing.T) {
	recent := time.Date(2026, 2, 12, 0, 0, 0, 0, time.UTC)
	earlier := time.Date(2025, 12, 22, 0, 0, 0, 0, time.UTC)
	retriever := &capturingRetriever{hits: []search.Hit{
		{DocumentID: 985, Title: "European Russophobia", Authors: []string{"Jeffrey D. Sachs"}, PublishedAt: &recent},
		{DocumentID: 1366, Title: "European  Russophobia", Authors: []string{"Jeffrey D. Sachs"}, PublishedAt: &earlier},
		{DocumentID: 2017, Title: "The War in Ukraine", Authors: []string{"Thomas I Palley"}},
	}}
	svc := &Service{Harvest: HarvestDeps{Retriever: retriever}}
	plan := Plan{Concepts: []Concept{{ID: "c1", Term: "NATO expansion", Kind: "concept"}}}

	got := svc.expectedSources(context.Background(), plan, nil, store.DefaultScope())

	if len(got) != 2 {
		t.Fatalf("listed %d works, want 2 (one entry for the republished work): %+v", len(got), got)
	}
	if got[0].Title != "European Russophobia" || got[0].Year != 2026 {
		t.Fatalf("first work = %+v, want the first copy kept with its year", got[0])
	}
}

func TestThePreviewStaysInsideAConfinedSearch(t *testing.T) {
	retriever := &capturingRetriever{hits: []search.Hit{{DocumentID: 781, Title: "The Wretched of the Earth"}}}
	svc := &Service{Harvest: HarvestDeps{Retriever: retriever}}
	plan := Plan{FocusOnly: true, Concepts: []Concept{
		{ID: "c1", Term: "uneven growth", Kind: "concept"},
		{ID: "w1", Term: "The Wretched of the Earth", Kind: "work"},
	}}
	svc.expectedSources(context.Background(), plan, &SubQuestionScope{
		Titles: []string{"The Wretched of the Earth"}, DocumentIDs: []int64{781}, OnlyNamedWorks: true,
	}, store.DefaultScope())
	if len(retriever.lastScope) != 1 || retriever.lastScope[0] != 781 {
		t.Fatalf("the preview searched %v, want only the confined work", retriever.lastScope)
	}
}

// TestAPreviewFailureIsNotAnError keeps the checkpoint safe. The preview is a
// convenience; a retrieval fault must not stop a reader approving a good plan.
func TestThePreviewCarriesTheJobScope(t *testing.T) {
	retriever := &capturingRetriever{hits: []search.Hit{{DocumentID: 9, Title: "A News Piece"}}}
	svc := &Service{Harvest: HarvestDeps{Retriever: retriever}}
	plan := Plan{Concepts: []Concept{{ID: "c1", Term: "NATO expansion", Kind: "concept"}}}
	after := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	before := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	scope := store.JobScope{
		Kinds: []string{"article"}, NewsMode: store.NewsOnly, IncludeJournalism: true,
		PublishedAfter: &after, PublishedBefore: &before,
	}
	svc.expectedSources(context.Background(), plan, nil, scope)
	got := retriever.lastRequest
	if !slices.Equal(got.Kinds, []string{"article"}) {
		t.Fatalf("preview kinds = %v, want [article]", got.Kinds)
	}
	if !got.NewsOnly {
		t.Fatal("preview did not carry NewsOnly")
	}
	if got.ExcludeNews {
		t.Fatal("preview carried ExcludeNews with news only")
	}
	if got.PublishedAfter == nil || !got.PublishedAfter.Equal(after) || got.PublishedBefore == nil || !got.PublishedBefore.Equal(before) {
		t.Fatalf("preview date bounds = %v..%v, want %v..%v", got.PublishedAfter, got.PublishedBefore, after, before)
	}
}

func TestAPreviewFailureIsNotAnError(t *testing.T) {
	svc := &Service{Harvest: HarvestDeps{Retriever: &capturingRetriever{err: errors.New("index down")}}}
	plan := Plan{Concepts: []Concept{{ID: "c1", Term: "an idea", Kind: "concept"}}}
	if got := svc.expectedSources(context.Background(), plan, nil, store.DefaultScope()); got != nil {
		t.Fatalf("got %+v, want nothing", got)
	}
}

// capturingRetriever records the preview query and answers with fixed hits.
type capturingRetriever struct {
	hits        []search.Hit
	err         error
	queries     int
	lastQuery   string
	lastScope   []int64
	lastRequest search.SearchRequest
}

func (c *capturingRetriever) Search(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
	c.queries++
	c.lastQuery = req.Query
	c.lastScope = req.DocumentIDs
	c.lastRequest = req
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
