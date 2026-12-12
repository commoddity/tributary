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

	first := []string{"Did enclosure change tenure?", "Where did the sources disagree?"}
	if err := testStore.ReplaceSuggestions(ctx, "fingerprint-a", first); err != nil {
		t.Fatal(err)
	}
	got, err := testStore.Suggestions(ctx, "fingerprint-a")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(first) {
		t.Fatalf("pool = %v, want %v", got, first)
	}
	for i := range first {
		if got[i] != first[i] {
			t.Fatalf("pool[%d] = %q, want %q", i, got[i], first[i])
		}
	}

	if err := testStore.ReplaceSuggestions(ctx, "fingerprint-b", []string{"What did the poor law do?"}); err != nil {
		t.Fatal(err)
	}
	if stale, err := testStore.Suggestions(ctx, "fingerprint-a"); err != nil || len(stale) != 0 {
		t.Fatalf("the previous corpus still holds %v, %v; want nothing", stale, err)
	}
	current, err := testStore.Suggestions(ctx, "fingerprint-b")
	if err != nil {
		t.Fatal(err)
	}
	if len(current) != 1 || current[0] != "What did the poor law do?" {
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

// The fingerprint has to change when the corpus does, or a stale pool is never replaced.
// Both halves matter: a count misses an edit in place, and the newest update misses a
// deletion that leaves the count the same.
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
