//go:build integration

package research

import (
	"context"
	"testing"
)

// TestResolvingARealPlanScopesEveryNamedWork is the reader's bug, checked against
// the real corpus rather than a fake resolver.
//
// They added a second book to the plan. The card listed both under "Sources it
// will read", the harvest ran, and the report cited only the first — because the
// scope kept one document. The fake in the unit test can agree with a broken
// resolver; the store's exact title match cannot.
func TestResolvingARealPlanScopesEveryNamedWork(t *testing.T) {
	ctx := context.Background()
	st := openResearchDB(t)

	const (
		first  = "How Europe Underdeveloped Africa"
		second = "Decolonial Marxism: Essays from the Pan-African Revolution"
	)
	// Skip rather than fail on a corpus that does not hold these works: this
	// asserts the resolution logic, not the contents of one database.
	if found, err := st.ResolveDocumentTitles(ctx, []string{first, second}); err != nil {
		t.Fatal(err)
	} else if _, ok := found[first]; !ok {
		t.Skipf("%q is not in this corpus", first)
	} else if _, ok := found[second]; !ok {
		t.Skipf("%q is not in this corpus", second)
	}

	plan := Plan{Concepts: []Concept{
		{ID: "c1", Term: first, Kind: "work"},
		{ID: "c2", Term: second, Kind: "work"},
		{ID: "c3", Term: "colonial extraction", Kind: "concept"},
	}}
	var resolver titleResolver = st
	scope := (&Service{}).resolveScope(ctx, resolver, plan)
	if scope == nil {
		t.Fatal("a plan naming two works was not scoped")
	}
	if len(scope.DocumentIDs) != 2 {
		t.Fatalf("scoped to %v, want both works", scope.DocumentIDs)
	}
	for _, title := range []string{first, second} {
		if !contains(scope.Titles, title) {
			t.Fatalf("scope titles = %v, missing %q", scope.Titles, title)
		}
	}
	// The ids must be the real documents, not zeroes: the search filters on them.
	for _, id := range scope.DocumentIDs {
		if id <= 0 {
			t.Fatalf("scope ids = %v, want real document ids", scope.DocumentIDs)
		}
	}
}
