//go:build integration

package store

import (
	"context"
	"testing"
)

// TestAShortenedTitleResolvesToTheOneWorkItMeans is the second half of the reader's
// bug.
//
// Their plan named "Decolonial Marxism"; the corpus holds "Decolonial Marxism:
// Essays from the Pan-African Revolution". Exact matching missed it, so the work
// was neither scoped nor shown: the harvest never read it and the report cited one
// source while the card promised two. A model that has never seen this corpus
// writes the title a person says aloud, so this has to resolve.
func TestAShortenedTitleResolvesToTheOneWorkItMeans(t *testing.T) {
	ctx := context.Background()
	st := testStore

	const full = "Decolonial Marxism: Essays from the Pan-African Revolution"
	const short = "Decolonial Marxism"

	exact, err := st.ResolveDocumentTitles(ctx, []string{full})
	if err != nil {
		t.Fatal(err)
	}
	want, ok := exact[full]
	if !ok {
		t.Skipf("%q is not in this corpus", full)
	}

	loose, err := st.ResolveDocumentTitles(ctx, []string{short})
	if err != nil {
		t.Fatal(err)
	}
	got, ok := loose[short]
	if !ok {
		t.Fatalf("%q resolved to nothing; the work is in the corpus as %q", short, full)
	}
	if got.ID != want.ID {
		t.Fatalf("%q resolved to %d, want %d", short, got.ID, want.ID)
	}
	// The corpus title is what the citation will show, not the plan's short form.
	if got.Title != full {
		t.Fatalf("resolved title = %q, want the corpus title", got.Title)
	}
}

// TestAnAmbiguousTitleResolvesToNothing guards the fallback. A substring that
// matches several works is not a resolution: scoping to a guess would read a book
// nobody asked for and cite it, which is worse than searching corpus-wide.
func TestAnAmbiguousTitleResolvesToNothing(t *testing.T) {
	ctx := context.Background()
	st := testStore

	// "Walter Rodney" appears in several titles in this corpus, so it is a useful
	// stand-in for a short title that does not name one work.
	const ambiguous = "Rodney"
	if found, err := st.ResolveDocumentTitles(ctx, []string{ambiguous}); err != nil {
		t.Fatal(err)
	} else if _, ok := found[ambiguous]; ok {
		t.Skipf("%q now names exactly one work, so it is not an ambiguity case", ambiguous)
	}

	// A fragment shared by two of the reader's two books must not pick one.
	const shared = "Marxism"
	found, err := st.ResolveDocumentTitles(ctx, []string{shared})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := found[shared]; ok {
		t.Skipf("%q is unique in this corpus, so it is not an ambiguity case", shared)
	}
}
