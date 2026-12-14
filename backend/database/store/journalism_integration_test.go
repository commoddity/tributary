//go:build integration

package store

import (
	"fmt"
	"testing"
)

func TestNewsFilterDropsOnlyMarkedDocuments(t *testing.T) {
	ctx := t.Context()
	p := newProvider(t)
	const term = "qxjnewsmarker"
	unmarked := insertJournalismPage(t, p, term, false)
	marked := insertJournalismPage(t, p, term, true)

	included, err := testStore.SearchBM25Filtered(ctx, term, Filter{}, 20)
	if err != nil {
		t.Fatal(err)
	}
	if !allIn(included, union(unmarked, marked)) {
		t.Fatalf("without the filter both pages must be reachable: %v", docIDs(included))
	}
	if len(included) != 20 {
		t.Fatalf("unfiltered page = %d, want 20", len(included))
	}

	excluded, err := testStore.SearchBM25Filtered(ctx, term, Filter{ExcludeNews: true}, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(excluded) == 0 {
		t.Fatal("excluding news returned nothing; the unmarked page should still fill the page")
	}
	if !allIn(excluded, unmarked) {
		t.Fatalf("excluded page = %v, want only the unmarked documents %v", docIDs(excluded), keys(unmarked))
	}
}

func TestNewsOnlyFilterKeepsOnlyMarkedDocuments(t *testing.T) {
	ctx := t.Context()
	p := newProvider(t)
	const term = "qxjnewsonlymarker"
	unmarked := insertJournalismPage(t, p, term, false)
	marked := insertJournalismPage(t, p, term, true)

	only, err := testStore.SearchBM25Filtered(ctx, term, Filter{NewsOnly: true}, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(only) == 0 {
		t.Fatal("news only returned nothing; the marked pages should fill the page")
	}
	if !allIn(only, marked) {
		t.Fatalf("news only = %v, want only the marked documents %v", docIDs(only), keys(marked))
	}
	if len(unmarked) == 0 {
		t.Fatal("the fixture seeded no unmarked page, so the filter proves nothing")
	}
}

func insertJournalismPage(t *testing.T, provider, term string, marked bool) map[int64]struct{} {
	t.Helper()
	ids := make(map[int64]struct{}, 10)
	for i := range 10 {
		external := fmt.Sprintf("news-%t-%02d", marked, i)
		text := fmt.Sprintf("%s note %d", term, i)
		in := textDoc(provider, external, text)
		in.Doc.IsJournalism = marked
		in.Doc.Title = external
		in.Chunks[0].ContentHash = hashOf(external + text)
		in.Chunks[0].Header = "article | " + external
		in.Chunks[0].SearchText = in.Chunks[0].Header + "\n" + text
		in.Chunks[0].EndChar = ptr(len([]rune(text)))
		id, err := testStore.CreateDocument(t.Context(), in)
		if err != nil {
			t.Fatal(err)
		}
		ids[id] = struct{}{}
	}
	return ids
}

func union(a, b map[int64]struct{}) map[int64]struct{} {
	out := make(map[int64]struct{}, len(a)+len(b))
	for id := range a {
		out[id] = struct{}{}
	}
	for id := range b {
		out[id] = struct{}{}
	}
	return out
}

func keys(m map[int64]struct{}) []int64 {
	out := make([]int64, 0, len(m))
	for id := range m {
		out = append(out, id)
	}
	return out
}
