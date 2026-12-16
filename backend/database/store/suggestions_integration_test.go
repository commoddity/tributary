//go:build integration

package store

import (
	"context"
	"testing"
	"time"
)

func TestSuggestionsReplacePerCorpus(t *testing.T) {
	ctx := t.Context()
	t.Cleanup(func() {
		store := testStore
		if _, err := store.pool.Exec(context.Background(), "DELETE FROM research_suggestions"); err != nil {
			t.Errorf("discard suggestions: %v", err)
		}
	})

	if _, err := testStore.pool.Exec(ctx, "DELETE FROM research_suggestions"); err != nil {
		t.Fatal(err)
	}

	if got, err := testStore.Suggestions(ctx, "fingerprint-a"); err != nil || len(got) != 0 {
		t.Fatalf("an empty table returned %v, %v", got, err)
	}

	first := []Suggestion{{Question: "Did enclosure change tenure?"}, {Question: "Where did the sources disagree?"}}
	if err := testStore.ReplaceSuggestions(ctx, "fingerprint-a", "literature-review", first); err != nil {
		t.Fatal(err)
	}
	got, err := testStore.Suggestions(ctx, "fingerprint-a")
	if err != nil {
		t.Fatal(err)
	}
	if len(got["literature-review"]) != len(first) {
		t.Fatalf("pool = %v, want %v", got, first)
	}
	for i := range first {
		if got["literature-review"][i].Question != first[i].Question {
			t.Fatalf("pool[%d] = %q, want %q", i, got["literature-review"][i].Question, first[i].Question)
		}
	}

	second := []Suggestion{{Question: "What did the poor law do?"}}
	if err := testStore.ReplaceSuggestions(ctx, "fingerprint-b", "literature-review", second); err != nil {
		t.Fatal(err)
	}
	if stale, err := testStore.Suggestions(ctx, "fingerprint-a"); err != nil || len(stale) != 0 {
		t.Fatalf("the previous corpus still holds %v, %v; want nothing", stale, err)
	}
	current, err := testStore.Suggestions(ctx, "fingerprint-b")
	if err != nil {
		t.Fatal(err)
	}
	if len(current["literature-review"]) != 1 || current["literature-review"][0].Question != "What did the poor law do?" {
		t.Fatalf("pool = %v, want the single new question", current)
	}

	var total int
	if err := testStore.pool.QueryRow(ctx, "SELECT count(*) FROM research_suggestions").Scan(&total); err != nil {
		t.Fatal(err)
	}
	if total != 1 {
		t.Fatalf("the table holds %d rows, want one pool of one", total)
	}
}

func TestSuggestionsKeepTheWorksAComparisonNames(t *testing.T) {
	ctx := t.Context()
	const fingerprint = "fingerprint-works"
	t.Cleanup(func() {
		if _, err := testStore.pool.Exec(context.Background(), "DELETE FROM research_suggestions WHERE fingerprint = $1", fingerprint); err != nil {
			t.Errorf("discard suggestions: %v", err)
		}
	})

	compare := []Suggestion{
		{
			Question: "Which of the two accounts the famine leaves out?",
			Claim:    "Whether the famine was a failure of the market or of the state.",
			Works: []SuggestionWork{
				{Title: "The Social Cancer"}, {Title: "The Underdogs"},
			},
		},
		{Question: "What does one overturn in the other?", Works: []SuggestionWork{{Title: "Sadhana"}}},
	}
	if err := testStore.ReplaceSuggestions(ctx, fingerprint, "compare-sources", compare); err != nil {
		t.Fatal(err)
	}
	if err := testStore.ReplaceSuggestions(ctx, fingerprint, "build-a-timeline",
		[]Suggestion{{Question: "How did the idea change between 1912 and 1921?"}}); err != nil {
		t.Fatal(err)
	}

	got, err := testStore.Suggestions(ctx, fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	pool := got["compare-sources"]
	if len(pool) != 2 {
		t.Fatalf("compare pool holds %d examples, want 2: %v", len(pool), pool)
	}
	if len(pool[0].Works) != 2 || pool[0].Works[0].Title != "The Social Cancer" || pool[0].Works[1].Title != "The Underdogs" {
		t.Fatalf("the first example's works = %v, want both titles", pool[0].Works)
	}
	if len(pool[1].Works) != 1 || pool[1].Works[0].Title != "Sadhana" {
		t.Fatalf("the second example's works = %v, want the one title", pool[1].Works)
	}
	if timeline := got["build-a-timeline"]; len(timeline) != 1 || len(timeline[0].Works) != 0 {
		t.Fatalf("timeline pool = %v, want one example naming no works", timeline)
	}
	if pool[0].Claim != "Whether the famine was a failure of the market or of the state." {
		t.Fatalf("claim = %q, want the one written", pool[0].Claim)
	}
	if pool[1].Claim != "" {
		t.Fatalf("an example without a claim came back holding %q", pool[1].Claim)
	}
}

func TestSuggestionsReadTheWorksCreditsOncePerTitle(t *testing.T) {
	ctx := t.Context()
	const fingerprint = "fingerprint-credits"
	t.Cleanup(func() {
		if _, err := testStore.pool.Exec(context.Background(), "DELETE FROM research_suggestions WHERE fingerprint = $1", fingerprint); err != nil {
			t.Errorf("discard suggestions: %v", err)
		}
	})

	p := newProvider(t)
	const workTitle = "A Ledger of Salt and Rope"
	doc := textDoc(p, "work-credits", workTitle+" is a work.")
	doc.Doc.Title = workTitle
	doc.Doc.Authors = []string{"M. Azuela"}
	doc.Doc.Kind = "book"
	doc.Chunks[0].Header = "book | " + workTitle
	if _, err := testStore.CreateDocument(ctx, doc); err != nil {
		t.Fatal(err)
	}
	second := textDoc(p, "work-credits-second", workTitle+" is a work again.")
	second.Doc.Title = workTitle
	second.Doc.Authors = []string{"M. Azuela"}
	second.Doc.Kind = "book"
	second.Chunks[0].Header = "book | " + workTitle
	if _, err := testStore.CreateDocument(ctx, second); err != nil {
		t.Fatal(err)
	}

	if err := testStore.ReplaceSuggestions(ctx, fingerprint, "compare-sources", []Suggestion{
		{Question: "Which account leaves out the years?", Works: []SuggestionWork{{Title: workTitle}}},
	}); err != nil {
		t.Fatal(err)
	}

	got, err := testStore.Suggestions(ctx, fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	works := got["compare-sources"][0].Works
	if len(works) != 1 {
		t.Fatalf("works = %v, want one", works)
	}
	if len(works[0].Authors) != 1 || works[0].Authors[0] != "M. Azuela" {
		t.Fatalf("authors = %v, want the catalogue's author", works[0].Authors)
	}
	if works[0].Kind != "book" || works[0].Year == 0 {
		t.Fatalf("work = %+v, want the catalogue's kind and year", works[0])
	}
}

func TestReplacingOneMethodLeavesTheOthers(t *testing.T) {
	ctx := t.Context()
	const fingerprint = "fingerprint-methods"
	t.Cleanup(func() {
		if _, err := testStore.pool.Exec(context.Background(), "DELETE FROM research_suggestions WHERE fingerprint = $1", fingerprint); err != nil {
			t.Errorf("discard suggestions: %v", err)
		}
	})

	if err := testStore.ReplaceSuggestions(ctx, fingerprint, "literature-review",
		[]Suggestion{{Question: "Did enclosure change tenure?"}}); err != nil {
		t.Fatal(err)
	}
	if err := testStore.ReplaceSuggestions(ctx, fingerprint, "compare-sources",
		[]Suggestion{{Question: "Which account leaves out the years?", Works: []SuggestionWork{{Title: "A Work"}, {Title: "B Work"}}}}); err != nil {
		t.Fatal(err)
	}
	if err := testStore.ReplaceSuggestions(ctx, fingerprint, "compare-sources",
		[]Suggestion{{Question: "What does the reply overturn?", Works: []SuggestionWork{{Title: "C Work"}, {Title: "D Work"}}}}); err != nil {
		t.Fatal(err)
	}

	got, err := testStore.Suggestions(ctx, fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	if len(got["literature-review"]) != 1 {
		t.Fatalf("the survey's pool was lost: %v", got)
	}
	compare := got["compare-sources"]
	if len(compare) != 1 || compare[0].Question != "What does the reply overturn?" {
		t.Fatalf("compare pool = %v, want only the second write", compare)
	}
}

func TestCorpusFingerprintTracksTheCorpus(t *testing.T) {
	ctx := t.Context()
	p := newProvider(t)

	before, err := testStore.CorpusFingerprint(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := testStore.CreateDocument(ctx, textDoc(p, "fingerprint-doc", "Fog rolled over the breakwater.")); err != nil {
		t.Fatal(err)
	}
	added, err := testStore.CorpusFingerprint(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if added == before {
		t.Fatalf("the fingerprint did not change when a document was added: %q", added)
	}

	id, err := testStore.FindDocument(ctx, p, "fingerprint-doc")
	if err != nil {
		t.Fatal(err)
	}
	edited := textDoc(p, "fingerprint-doc", "Fog rolled over the breakwater once more.")
	edited.Doc.UpdatedAt = edited.Doc.UpdatedAt.Add(time.Hour)
	if err := testStore.UpdateDocumentMeta(ctx, id, edited.Doc, "embedded"); err != nil {
		t.Fatal(err)
	}
	afterEdit, err := testStore.CorpusFingerprint(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if afterEdit == added {
		t.Fatalf("the fingerprint did not change when a document was edited: %q", afterEdit)
	}
}
