package research

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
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
	search := &focusSearchStore{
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
	svc := &Service{Harvest: HarvestDeps{Store: search}}
	job := store.ResearchJob{ID: uuid.New(), Question: "How did extraction shape the colonial economy?", FocusWorks: []string{"An Existing Focus"}}
	suggestions := svc.suggestFocusWorks(context.Background(), job, focusPlan())
	if len(suggestions.Books) != 2 || suggestions.Books[1].Title != "Extraction and Empire" {
		t.Fatalf("books = %+v", suggestions.Books)
	}
	if len(suggestions.Articles) != 1 || suggestions.Articles[0].Title != "The Colonial Economy Revisited" {
		t.Fatalf("articles = %+v", suggestions.Articles)
	}
	if len(search.queries) != 2 {
		t.Fatalf("queries = %d, want one per kind", len(search.queries))
	}
	if len(search.queries[0].Excluded) != 2 {
		t.Fatalf("excluded = %v, want the named work and existing focus", search.queries[0].Excluded)
	}
	if suggestions.Summary == "" {
		t.Fatal("no summary for suggested works")
	}
	if suggestions.NoneReason != "" {
		t.Fatalf("none reason set when works were found: %q", suggestions.NoneReason)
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
