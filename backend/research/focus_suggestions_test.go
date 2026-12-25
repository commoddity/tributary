package research

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
)

type focusSearchStore struct {
	EvidenceStore
	queries []store.SourceQuery
	works   map[string][]store.DocumentTitle
	err     error
}

func (s *focusSearchStore) SearchDocuments(_ context.Context, q store.SourceQuery) (store.SourcePage, error) {
	s.queries = append(s.queries, q)
	if s.err != nil {
		return store.SourcePage{}, s.err
	}
	return store.SourcePage{Works: s.works[q.Kinds[0]]}, nil
}

type queryRetriever struct {
	queries []search.SearchRequest
	byKind  map[string][][]search.Hit
}

func (r *queryRetriever) Search(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
	index := 0
	for _, q := range r.queries {
		if len(q.Kinds) == 1 && len(req.Kinds) == 1 && q.Kinds[0] == req.Kinds[0] {
			index++
		}
	}
	r.queries = append(r.queries, req)
	perQuery := r.byKind[req.Kinds[0]]
	if index >= len(perQuery) {
		return search.SearchResponse{}, nil
	}
	return search.SearchResponse{Hits: perQuery[index]}, nil
}

func (r *queryRetriever) Fetch(context.Context, search.FetchRequest) (search.FetchResult, error) {
	return search.FetchResult{}, errors.New("not used")
}
func (r *queryRetriever) Expand(context.Context, int64) (reading.Unit, error) {
	return reading.Unit{}, errors.New("not used")
}
func (r *queryRetriever) ExpandWhole(context.Context, int64) (reading.Unit, int, error) {
	return reading.Unit{}, 0, errors.New("not used")
}
func (r *queryRetriever) ListFacets(context.Context) (search.Facets, error) {
	return search.Facets{}, nil
}

func focusPlan() Plan {
	return Plan{
		SubQuestions: []SubQuestion{
			{ID: "sq1", Text: "How was the colonial economy structured around extraction?"},
		},
		Concepts: []Concept{
			{ID: "w1", Term: "A Named Work", Kind: "work"},
			{ID: "c1", Term: "colonial extraction", Kind: "concept"},
			{ID: "p1", Term: "Extraction", Kind: "place"},
		},
	}
}

func focusJudgeFake(t *testing.T, works map[string]float64) model.Model {
	t.Helper()
	parts := make([]string, 0, len(works))
	for title, score := range works {
		parts = append(parts, fmt.Sprintf(`{"title":%q,"score":%v,"why":"why %s"}`, title, score, title))
	}
	return model.NewFake([]model.FakeStep{{Text: `{"works":[` + strings.Join(parts, ",") + `]}`, Repeat: true}}, nil)
}

func focusAnchoredBook(docID int64, title string) search.Hit {
	return search.Hit{DocumentID: docID, Title: title, Kind: "book", Passage: "Extraction shaped the colonial economy."}
}

func TestSuggestFocusWorksSplitsBooksAndArticlesAndExcludesNamedWorks(t *testing.T) {
	catalogue := &focusSearchStore{
		works: map[string][]store.DocumentTitle{
			"book": {
				{ID: 1, Title: "A Named Work", Author: []string{"A. Writer"}, Year: 1990},
				{ID: 2, Title: "Extraction and Empire", Author: []string{"B. Writer"}, Year: 2001},
			},
			"article": {
				{ID: 3, Title: "Colonial Extraction Revisited", Author: []string{"C. Writer"}, Year: 2010},
			},
		},
	}
	svc := &Service{Harvest: HarvestDeps{Store: catalogue}}
	job := store.ResearchJob{ID: uuid.New(), Question: "How did extraction shape the colonial economy?", FocusWorks: []string{"An Existing Focus"}}
	suggestions := svc.suggestFocusWorks(context.Background(), job, focusPlan())
	if len(suggestions.Books) != 1 || suggestions.Books[0].Title != "Extraction and Empire" {
		t.Fatalf("books = %+v", suggestions.Books)
	}
	if len(suggestions.Articles) != 1 || suggestions.Articles[0].Title != "Colonial Extraction Revisited" {
		t.Fatalf("articles = %+v", suggestions.Articles)
	}
	if len(catalogue.queries) == 0 {
		t.Fatal("catalogue search was not used")
	}
	for _, query := range catalogue.queries {
		for _, excluded := range query.Excluded {
			if excluded != "A Named Work" && excluded != "An Existing Focus" {
				t.Fatalf("unexpected exclusion %q", excluded)
			}
		}
	}
	if suggestions.NoneReason != "" {
		t.Fatalf("none reason set when works were found: %q", suggestions.NoneReason)
	}
}

func TestSuggestFocusWorksUsesCatalogueGateAndJudgeForWhy(t *testing.T) {
	catalogue := &focusSearchStore{
		works: map[string][]store.DocumentTitle{
			"book": {
				{ID: 2, Title: "Extraction and Empire", Author: []string{"B. Writer"}, Year: 2001},
			},
		},
	}
	svc := &Service{
		Harvest: HarvestDeps{Store: catalogue},
		Model: focusJudgeFake(t, map[string]float64{
			"Extraction and Empire": 0.9,
		}),
	}
	suggestions := svc.suggestFocusWorks(context.Background(),
		store.ResearchJob{ID: uuid.New(), Question: "How did extraction shape the colonial economy?"}, focusPlan())
	if len(suggestions.Books) != 1 {
		t.Fatalf("books = %+v, want one judged work", suggestions.Books)
	}
	if suggestions.Books[0].Why == "" || suggestions.Books[0].Score == 0 {
		t.Fatalf("book = %+v, want why and score from the judge", suggestions.Books[0])
	}
}

func TestSuggestFocusWorksUsesRetrieverOverMultipleQueriesAndRanksByHitCount(t *testing.T) {
	retriever := &queryRetriever{
		byKind: map[string][][]search.Hit{
			"book": {
				{
					focusAnchoredBook(2, "One Hit Book"),
					focusAnchoredBook(3, "Two Hit Book"),
				},
				{focusAnchoredBook(3, "Two Hit Book")},
			},
			"article": {{}},
		},
	}
	svc := &Service{
		Harvest: HarvestDeps{Retriever: retriever},
		Model: focusJudgeFake(t, map[string]float64{
			"One Hit Book": 0.75, "Two Hit Book": 0.9,
		}),
	}
	plan := focusPlan()
	plan.SubQuestions[0].Queries = []string{"colonial extraction economy", "extraction colonial trade"}
	suggestions := svc.suggestFocusWorks(context.Background(), store.ResearchJob{ID: uuid.New(), Question: "q"}, plan)
	if len(suggestions.Books) != 2 {
		t.Fatalf("books = %+v, want two", suggestions.Books)
	}
	if suggestions.Books[0].Title != "Two Hit Book" {
		t.Fatalf("books = %+v, want the work surfaced by both queries first", suggestions.Books)
	}
	if len(retriever.queries) < 2 {
		t.Fatalf("retriever called %d times, want multiple queries", len(retriever.queries))
	}
	for _, req := range retriever.queries {
		if req.MaxPerDocument != search.MaxPerDocumentUnlimited {
			t.Fatalf("focus search MaxPerDocument = %d, want unlimited so a limit above search.keep is accepted", req.MaxPerDocument)
		}
	}
}

func TestSuggestFocusWorksFallsBackToCatalogueWhenRetrieverFindsNothing(t *testing.T) {
	retriever := &queryRetriever{byKind: map[string][][]search.Hit{}}
	catalogue := &focusSearchStore{
		works: map[string][]store.DocumentTitle{
			"book": {{ID: 2, Title: "Extraction and Empire", Author: []string{"B. Writer"}, Year: 2001}},
		},
	}
	svc := &Service{Harvest: HarvestDeps{Retriever: retriever, Store: catalogue}}
	suggestions := svc.suggestFocusWorks(context.Background(), store.ResearchJob{ID: uuid.New(), Question: "q"}, focusPlan())
	if len(suggestions.Books) != 1 || suggestions.Books[0].Title != "Extraction and Empire" {
		t.Fatalf("books = %+v", suggestions.Books)
	}
	if len(catalogue.queries) == 0 {
		t.Fatal("catalogue fallback was not used")
	}
}

func TestSuggestFocusWorksSaysWhenNothingIsFound(t *testing.T) {
	search := &focusSearchStore{err: errors.New("search down")}
	svc := &Service{Harvest: HarvestDeps{Store: search}}
	suggestions := svc.suggestFocusWorks(context.Background(), store.ResearchJob{ID: uuid.New(), Question: "q"}, focusPlan())
	if suggestions.NoneReason == "" {
		t.Fatal("no explicit none message when nothing matched")
	}
}

func TestSuggestFocusWorksCarriesOutboundLinks(t *testing.T) {
	retriever := &queryRetriever{
		byKind: map[string][][]search.Hit{
			"book": {{
				{DocumentID: 2, Title: "A Linked Book", Kind: "book", CanonicalURL: "https://example.org/page", SourceLink: "https://example.org/book.epub", Passage: "Extraction shaped the colonial economy."},
			}},
			"article": {{
				{DocumentID: 3, Title: "A Linked Article", Kind: "article", CanonicalURL: "https://example.org/article", Passage: "Extraction shaped the colonial economy."},
			}},
		},
	}
	svc := &Service{
		Harvest: HarvestDeps{Retriever: retriever},
		Model: focusJudgeFake(t, map[string]float64{
			"A Linked Book": 0.9, "A Linked Article": 0.9,
		}),
	}
	suggestions := svc.suggestFocusWorks(context.Background(), store.ResearchJob{ID: uuid.New(), Question: "q"}, focusPlan())
	if len(suggestions.Books) != 1 || suggestions.Books[0].URL != "https://example.org/book.epub" {
		t.Fatalf("books = %+v, want media link", suggestions.Books)
	}
	if len(suggestions.Articles) != 1 || suggestions.Articles[0].URL != "https://example.org/article" {
		t.Fatalf("articles = %+v, want canonical link", suggestions.Articles)
	}
}

func TestWorkURLPrefersMediaForBooksAndCanonicalForArticles(t *testing.T) {
	if got := workURL("book", "https://example.org/page", "https://example.org/book.epub"); got != "https://example.org/book.epub" {
		t.Fatalf("book url = %q", got)
	}
	if got := workURL("book", "https://example.org/book.epub", ""); got != "https://example.org/book.epub" {
		t.Fatalf("book fallback url = %q", got)
	}
	if got := workURL("article", "https://example.org/article", "https://example.org/other"); got != "https://example.org/article" {
		t.Fatalf("article url = %q", got)
	}
	if got := workURL("article", "", "https://example.org/other"); got != "https://example.org/other" {
		t.Fatalf("article fallback url = %q", got)
	}
}

func TestFocusAnchorsUseKindsAndProperNouns(t *testing.T) {
	plan := Plan{Concepts: []Concept{
		{Term: "Southern Cone", Kind: "place"},
		{Term: "Operation Condor", Kind: "concept"},
		{Term: "FRELIMO", Kind: "actor"},
	}}
	anchors := focusAnchors(plan, "How did Mozambique's liberation movement turn into a ruling party?")
	joined := strings.Join(anchors, ",")
	for _, want := range []string{"southern cone", "frelimo", "mozambique"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("anchors = %v, want %q", anchors, want)
		}
	}
}

func TestFocusRoundRobinQueriesCoverAllSubQuestions(t *testing.T) {
	plan := Plan{SubQuestions: []SubQuestion{
		{ID: "sq1", Text: "First idea", Queries: []string{"first query a", "first query b"}},
		{ID: "sq2", Text: "Second idea", Queries: []string{"second query a"}},
		{ID: "sq3", Text: "Third idea", Queries: []string{"third query a"}},
	}}
	queries := focusRoundRobinQueries(plan, "The original question")
	if len(queries) > maxFocusQueries {
		t.Fatalf("got %d queries, cap is %d", len(queries), maxFocusQueries)
	}
	joined := strings.Join(queries, "|")
	if !strings.Contains(joined, "first query a") || !strings.Contains(joined, "second query a") || !strings.Contains(joined, "third query a") {
		t.Fatalf("queries = %v, want queries from every sub-question", queries)
	}
	if queries[0] != "the original question" && !strings.Contains(queries[0], "question") {
		t.Fatalf("first query = %q, want the question first", queries[0])
	}
}

func TestFocusGateRejectsOffTopicAndAcceptsAnchored(t *testing.T) {
	candidates := map[string]*focusCandidate{
		"off": {work: planWork{Title: "History of the Communist Party"}, passages: []string{"Party discipline and congress"}},
		"on":  {work: planWork{Title: "Mozambican Women in the Revolution"}, passages: []string{"FRELIMO built a social base"}},
	}
	plan := Plan{Concepts: []Concept{{Term: "Mozambique", Kind: "place"}}}
	queryPlan := focusQueryPlanFor(plan, "How did Mozambique's liberation movement turn into a ruling party?")
	gated := gateFocusCandidates(candidates, queryPlan)
	if len(gated) != 1 || gated[0].work.Title != "Mozambican Women in the Revolution" {
		t.Fatalf("gated = %+v, want only the anchored work", gated)
	}
}

func TestFocusJudgeKeepsRelevantRegionalBookWhenNoBookClearsTheFloor(t *testing.T) {
	works := map[string]float64{
		"Off Topic History":          0.0,
		"Arab Spring, Libyan Winter": 0.3,
	}
	candidates := []*focusCandidate{
		{work: planWork{Title: "Off Topic History"}},
		{work: planWork{Title: "Arab Spring, Libyan Winter"}},
	}
	svc := &Service{Model: focusJudgeFake(t, works)}
	got, ok := svc.judgeFocusCandidates(context.Background(), store.ResearchJob{ID: uuid.New(), Question: "q"}, Plan{}, "book", candidates)
	if !ok {
		t.Fatal("judge did not return scores")
	}
	if len(got) != 1 || got[0].Title != "Arab Spring, Libyan Winter" {
		t.Fatalf("books = %+v, want the regional book surfaced by the fallback floor", got)
	}
}

func TestSuggestFocusWorksReturnsSeveralRelevantArticles(t *testing.T) {
	retriever := &queryRetriever{
		byKind: map[string][][]search.Hit{
			"book": {{}},
			"article": {{
				{DocumentID: 2, Title: "Yemen: The Silent War", Kind: "article", Passage: "Extraction shaped the colonial economy."},
				{DocumentID: 3, Title: "Why the Houthis Are Impossible to Defeat", Kind: "article", Passage: "Extraction shaped the colonial economy."},
				{DocumentID: 4, Title: "The Yemen Trap", Kind: "article", Passage: "Extraction shaped the colonial economy."},
			}},
		},
	}
	svc := &Service{
		Harvest: HarvestDeps{Retriever: retriever},
		Model: focusJudgeFake(t, map[string]float64{
			"Yemen: The Silent War":                    0.6,
			"Why the Houthis Are Impossible to Defeat": 0.6,
			"The Yemen Trap":                           0.55,
		}),
	}
	suggestions := svc.suggestFocusWorks(context.Background(), store.ResearchJob{ID: uuid.New(), Question: "q"}, focusPlan())
	if len(suggestions.Articles) != 3 {
		t.Fatalf("articles = %+v, want three relevant articles", suggestions.Articles)
	}
}

func TestFocusJudgeFiltersLowScoresAndRaisesCapForManyHighScores(t *testing.T) {
	works := map[string]float64{
		"Book One": 0.9, "Book Two": 0.9, "Book Three": 0.9, "Book Four": 0.9,
		"Book Five": 0.8, "Book Six": 0.2,
	}
	candidates := []*focusCandidate{
		{work: planWork{Title: "Book One"}}, {work: planWork{Title: "Book Two"}},
		{work: planWork{Title: "Book Three"}}, {work: planWork{Title: "Book Four"}},
		{work: planWork{Title: "Book Five"}}, {work: planWork{Title: "Book Six"}},
	}
	svc := &Service{Model: focusJudgeFake(t, works)}
	got, ok := svc.judgeFocusCandidates(context.Background(), store.ResearchJob{ID: uuid.New(), Question: "q"}, Plan{}, "book", candidates)
	if !ok {
		t.Fatal("judge did not return scores")
	}
	if len(got) != 5 {
		t.Fatalf("got %d works, want 5 when four score highly", len(got))
	}
	for _, work := range got {
		if work.Title == "Book Six" {
			t.Fatal("low-scoring work was kept")
		}
		if work.Why == "" || work.Score == 0 {
			t.Fatalf("work %+v missing why or score", work)
		}
	}
}

func TestFocusJudgeFailureFallsBackToGatedCandidatesWithoutWhy(t *testing.T) {
	retriever := &queryRetriever{byKind: map[string][][]search.Hit{
		"book":    {{focusAnchoredBook(2, "Extraction and Empire")}},
		"article": {{}},
	}}
	svc := &Service{
		Harvest: HarvestDeps{Retriever: retriever},
		Model:   model.NewFake([]model.FakeStep{{Err: errors.New("down"), Repeat: true}}, nil),
	}
	suggestions := svc.suggestFocusWorks(context.Background(), store.ResearchJob{ID: uuid.New(), Question: "Extraction question"}, focusPlan())
	if len(suggestions.Books) != 1 || suggestions.Books[0].Title != "Extraction and Empire" {
		t.Fatalf("books = %+v, want anchor-gated fallback", suggestions.Books)
	}
	if suggestions.Books[0].Why != "" {
		t.Fatalf("why = %q, want empty on fallback", suggestions.Books[0].Why)
	}
}

func TestFocusAnchorlessUsesConceptTerms(t *testing.T) {
	candidates := map[string]*focusCandidate{
		"generic": {work: planWork{Title: "History of the Communist Party"}},
		"concept": {work: planWork{Title: "Vanguard Party Formation"}},
	}
	plan := Plan{Concepts: []Concept{{Term: "vanguard party", Kind: "concept"}}}
	queryPlan := focusQueryPlanFor(plan, "How did a liberation movement become a ruling party?")
	if len(queryPlan.anchors) != 0 {
		t.Fatalf("anchors = %v, want none", queryPlan.anchors)
	}
	gated := gateFocusCandidates(candidates, queryPlan)
	if len(gated) != 1 || gated[0].work.Title != "Vanguard Party Formation" {
		t.Fatalf("gated = %+v, want concept match only", gated)
	}
}

func TestFocusJudgeMatchesCandidatesByIndexWhenTitlesAreOmitted(t *testing.T) {
	candidates := []*focusCandidate{
		{work: planWork{Title: "Hezbollah and Syrian Army Liberate Large Islamic State Group Enclave"}},
		{work: planWork{Title: "Egypt Bombs Islamic State Targets In Libya After Beheadings"}},
	}
	svc := &Service{Model: model.NewFake([]model.FakeStep{{Text: `{"works":[{"index":1,"score":0.9,"why":"direct account of the battle"},{"index":2,"score":0.8,"why":"related Islamic State action"}]}`, Repeat: true}}, nil)}
	scored, ok := svc.askFocusJudge(context.Background(), store.ResearchJob{ID: uuid.New(), Question: "q"}, focusPlan(), "article", candidates)
	if !ok {
		t.Fatal("judge parse failed for index-keyed entries")
	}
	if scored[strings.ToLower(candidates[0].work.Title)].Score != 0.9 {
		t.Fatalf("scored = %+v, want first candidate matched by index", scored)
	}
	if scored[strings.ToLower(candidates[1].work.Title)].Score != 0.8 {
		t.Fatalf("scored = %+v, want second candidate matched by index", scored)
	}
}

func TestFocusRankingPrefersTitleAnchorsOverPassageHitCount(t *testing.T) {
	gated := []*focusCandidate{
		{work: planWork{Title: "Off-Topic Syria Roundup"}, hits: 5, titleAnchors: 0},
		{work: planWork{Title: "Hezbollah and Syrian Army Liberate Large Islamic State Group Enclave"}, hits: 1, titleAnchors: 2},
	}
	ranked := rankFocusCandidateList(gated, 2)
	if ranked[0].titleAnchors != 2 {
		t.Fatalf("ranked = %+v, want the title-anchored work first", ranked)
	}
}

func TestFocusCandidateMatchesMultiWordAnchorByWord(t *testing.T) {
	text := "why the west is whitewashing terrorism in vietnam and myanmar"
	if !focusCandidateMatches(text, []string{"southern vietnam", "1975 to 1986", "vietnam war"}, nil) {
		t.Fatal("expected Vietnam article to pass gate via anchor word")
	}
}

func TestFocusSuggestionsMessageNamesThresholdAndManualOption(t *testing.T) {
	search := &focusSearchStore{err: errors.New("search down")}
	svc := &Service{Harvest: HarvestDeps{Store: search}}
	suggestions := svc.suggestFocusWorks(context.Background(), store.ResearchJob{ID: uuid.New(), Question: "q"}, focusPlan())
	if !strings.Contains(suggestions.NoneReason, "scored high enough") {
		t.Fatalf("none reason = %q, want threshold wording", suggestions.NoneReason)
	}
	if !strings.Contains(suggestions.NoneReason, "manually") {
		t.Fatalf("none reason = %q, want manual fallback hint", suggestions.NoneReason)
	}
}

func TestFocusJudgeKeepsBorderlineWorkAboveLoweredThreshold(t *testing.T) {
	retriever := &queryRetriever{
		byKind: map[string][][]search.Hit{
			"book":    {{focusAnchoredBook(1, "Borderline Yemen Book")}},
			"article": {{}},
		},
	}
	svc := &Service{
		Harvest: HarvestDeps{Retriever: retriever},
		Model: focusJudgeFake(t, map[string]float64{
			"Borderline Yemen Book": 0.66,
		}),
	}
	suggestions := svc.suggestFocusWorks(context.Background(), store.ResearchJob{ID: uuid.New(), Question: "q"}, focusPlan())
	if len(suggestions.Books) != 1 || suggestions.Books[0].Title != "Borderline Yemen Book" {
		t.Fatalf("books = %+v, want borderline work kept at 0.66", suggestions.Books)
	}
}
