//go:build integration

package store

import (
	"context"
	"testing"
)

// TestAShortenedTitleResolvesToTheOneWorkItMeans covers a plan naming a work the
// way a person says it aloud, where the corpus stores the full title. Exact
// matching missed it, so the work was neither scoped nor shown: the harvest never
// read it and the report cited one source while the card promised two.
//
// The documents are created here rather than taken from the ingested corpus. The
// earlier version asserted against real titles and skipped when they were absent,
// which meant it passed silently on a machine without that dataset and made the
// repo depend on database contents.
func TestAShortenedTitleResolvesToTheOneWorkItMeans(t *testing.T) {
	ctx := context.Background()
	p := newProvider(t)

	// A deliberately distinctive stem. The substring fallback only resolves when
	// exactly one document matches, so a phrase like "Economic Development" can
	// collide with an ingested title and make this test depend on database
	// contents — which is the thing this file exists to stop doing.
	const full = "Zephyrine Studies: Collected Essays"
	const short = "Zephyrine Studies"
	if _, err := testStore.CreateDocument(ctx, textDoc(p, "full-title", "A passage on growth and trade.")); err != nil {
		t.Fatal(err)
	}
	// textDoc has a fixed title; set the one this test needs.
	exec(t, "UPDATE documents SET title = $1 WHERE provider_id = (SELECT id FROM providers WHERE slug = $2)", full, p)

	exact, err := testStore.ResolveDocumentTitles(ctx, []string{full})
	if err != nil {
		t.Fatal(err)
	}
	want, ok := exact[full]
	if !ok {
		t.Fatalf("%q did not resolve exactly", full)
	}

	loose, err := testStore.ResolveDocumentTitles(ctx, []string{short})
	if err != nil {
		t.Fatal(err)
	}
	got, ok := loose[short]
	if !ok {
		t.Fatalf("%q resolved to nothing; the stored title is %q", short, full)
	}
	if got.ID != want.ID {
		t.Fatalf("%q resolved to %d, want %d", short, got.ID, want.ID)
	}
	// The stored title is what a citation shows, not the plan's short form.
	if got.Title != full {
		t.Fatalf("resolved title = %q, want the stored title", got.Title)
	}
}

// TestAnAmbiguousTitleResolvesToNothing guards the fallback. A substring matching
// several works is not a resolution: scoping to a guess would read a work nobody
// asked for and cite it, which is worse than searching corpus-wide.
func TestAnAmbiguousTitleResolvesToNothing(t *testing.T) {
	ctx := context.Background()
	p := newProvider(t)

	if _, err := testStore.CreateDocument(ctx, textDoc(p, "first", "A passage on growth.")); err != nil {
		t.Fatal(err)
	}
	if _, err := testStore.CreateDocument(ctx, textDoc(p, "second", "A passage on trade.")); err != nil {
		t.Fatal(err)
	}
	exec(t, "UPDATE documents SET title = 'Zephyrine Notes' WHERE provider_id = (SELECT id FROM providers WHERE slug = $1) AND external_id = 'first'", p)
	exec(t, "UPDATE documents SET title = 'Zephyrine and Trade' WHERE provider_id = (SELECT id FROM providers WHERE slug = $1) AND external_id = 'second'", p)

	// A fragment both titles contain must not pick one.
	const shared = "Zephyrine"
	found, err := testStore.ResolveDocumentTitles(ctx, []string{shared})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := found[shared]; ok {
		t.Fatalf("%q resolved to one of two matching works; an ambiguous title must not resolve", shared)
	}

	// A fragment only one of them contains still resolves, so the guard is about
	// ambiguity rather than about substrings being rejected.
	const unique = "Zephyrine and"
	found, err = testStore.ResolveDocumentTitles(ctx, []string{unique})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := found[unique]; !ok {
		t.Fatalf("%q resolved to nothing; only one title contains it", unique)
	}
}
