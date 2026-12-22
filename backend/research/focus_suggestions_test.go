package research

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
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
		},
	}
}

func TestSuggestFocusWorksSplitsBooksAndArticlesAndExcludesNamedWorks(t *testing.T) {
	catalogue := &focusSearchStore{
		works: map[string][]store.DocumentTitle{
			"book": {
				{ID: 1, Title: "A Named Work", Author: []string{"A. Writer"}, Year: 1990},
				{ID: 2, Title: "Extraction and Empire", Author: []string{"B. Writer"}, Year: 2001},
			},
			"article": {
				{ID: 3, Title: "The Colonial Economy Revisited", Author: []string{"C. Writer"}, Year: 2010},
			},
		},
	}
	svc := &Service{Harvest: HarvestDeps{Store: catalogue}}
	job := store.ResearchJob{ID: uuid.New(), Question: "How did extraction shape the colonial economy?", FocusWorks: []string{"An Existing Focus"}}
	suggestions := svc.suggestFocusWorks(context.Background(), job, focusPlan())
	if len(suggestions.Books) != 1 || suggestions.Books[0].Title != "Extraction and Empire" {
		t.Fatalf("books = %+v", suggestions.Books)
	}
	if len(suggestions.Articles) != 1 || suggestions.Articles[0].Title != "The Colonial Economy Revisited" {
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
	if suggestions.Summary == "" {
		t.Fatal("no summary for suggested works")
	}
	if suggestions.NoneReason != "" {
		t.Fatalf("none reason set when works were found: %q", suggestions.NoneReason)
	}
}

func TestSuggestFocusWorksUsesRetrieverOverMultipleQueriesAndRanksByHitCount(t *testing.T) {
	retriever := &queryRetriever{
		byKind: map[string][][]search.Hit{
			"book": {
				{
					{DocumentID: 2, Title: "One Hit Book", Kind: "book"},
					{DocumentID: 3, Title: "Two Hit Book", Kind: "book"},
				},
				{{DocumentID: 3, Title: "Two Hit Book", Kind: "book"}},
			},
			"article": {{}},
		},
	}
	svc := &Service{Harvest: HarvestDeps{Retriever: retriever}}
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
	if suggestions.Summary != "" {
		t.Fatalf("summary = %q, want empty when nothing matched", suggestions.Summary)
	}
}

func TestSplitRationalePointsBreaksOneParagraph(t *testing.T) {
	got := splitRationalePoints("These works ground the argument. The second point adds context. A third follows.")
	want := "These works ground the argument.\nThe second point adds context.\nA third follows."
	if got != want {
		t.Fatalf("splitRationalePoints = %q, want %q", got, want)
	}
}

func TestSplitRationalePointsKeepsExplicitLines(t *testing.T) {
	got := splitRationalePoints("- First point\n- Second point")
	want := "First point\nSecond point"
	if got != want {
		t.Fatalf("splitRationalePoints = %q, want %q", got, want)
	}
}

func TestSuggestFocusWorksCarriesOutboundLinks(t *testing.T) {
	retriever := &queryRetriever{
		byKind: map[string][][]search.Hit{
			"book": {{
				{DocumentID: 2, Title: "A Linked Book", Kind: "book", CanonicalURL: "https://example.org/page", SourceLink: "https://example.org/book.epub"},
			}},
			"article": {{
				{DocumentID: 3, Title: "A Linked Article", Kind: "article", CanonicalURL: "https://example.org/article"},
			}},
		},
	}
	svc := &Service{Harvest: HarvestDeps{Retriever: retriever}}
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
