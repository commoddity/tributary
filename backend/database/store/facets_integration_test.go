//go:build integration

package store

import "testing"

func TestFacetWorksCapsTheCatalogue(t *testing.T) {
	ctx := t.Context()
	p := newProvider(t)

	titles := []string{"The Social Cancer", "The Underdogs", "Sadhana"}
	for _, title := range titles {
		doc := textDoc(p, "work-"+title, title+" is a work.")
		doc.Doc.Title = title
		doc.Chunks[0].Header = "article | " + title
		if _, err := testStore.CreateDocument(ctx, doc); err != nil {
			t.Fatal(err)
		}
	}

	all, err := testStore.FacetWorks(ctx, 120)
	if err != nil {
		t.Fatal(err)
	}
	held := map[string]bool{}
	for _, work := range all {
		held[work.Title] = true
		if work.Kind == "" {
			t.Fatalf("%q came back with no kind", work.Title)
		}
	}
	for _, title := range titles {
		if !held[title] {
			t.Fatalf("the catalogue omits %q: %v", title, held)
		}
	}

	capped, err := testStore.FacetWorks(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(capped) != 1 {
		t.Fatalf("a cap of one returned %d works", len(capped))
	}
	inAll := false
	for _, work := range all {
		if work.Title == capped[0].Title {
			inAll = true
			break
		}
	}
	if !inAll {
		t.Fatalf("the cap named %q, which is not in the catalogue", capped[0].Title)
	}
	again, err := testStore.FacetWorks(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 1 || again[0].Title != capped[0].Title {
		t.Fatalf("a capped catalogue is not stable: %q then %q", capped[0].Title, again[0].Title)
	}
}

func TestFacetWorksKeepsAWorkWithNoSummary(t *testing.T) {
	ctx := t.Context()
	p := newProvider(t)

	doc := textDoc(p, "work-no-summary", "The Underdogs is a work.")
	doc.Doc.Title = "The Underdogs"
	doc.Chunks[0].Header = "article | The Underdogs"
	if _, err := testStore.CreateDocument(ctx, doc); err != nil {
		t.Fatal(err)
	}

	all, err := testStore.FacetWorks(ctx, 120)
	if err != nil {
		t.Fatal(err)
	}
	for _, work := range all {
		if work.Title == "The Underdogs" {
			return
		}
	}
	t.Fatal("a work with no summary was dropped from the catalogue, so the writer cannot name it")
}
