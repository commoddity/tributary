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

	all, err := seededWorks(t, p, 120)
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

	capped, err := seededWorks(t, p, 1)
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
	again, err := seededWorks(t, p, 1)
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

	all, err := seededWorks(t, p, 120)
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

func seededWorks(t *testing.T, provider string, max int) ([]WorkFacet, error) {
	t.Helper()
	all, err := testStore.FacetWorks(t.Context(), 100_000)
	if err != nil {
		return nil, err
	}
	own := make([]WorkFacet, 0, len(all))
	for _, work := range all {
		if work.ID > 0 && ownedByProvider(t, provider, work.ID) {
			own = append(own, work)
		}
	}
	return sampleAcrossKinds(own, max), nil
}

func ownedByProvider(t *testing.T, provider string, id int64) bool {
	t.Helper()
	var n int
	if err := testStore.pool.QueryRow(t.Context(),
		"select count(*) from documents d join providers p on p.id = d.provider_id where d.id = $1 and p.slug = $2",
		id, provider).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n == 1
}
