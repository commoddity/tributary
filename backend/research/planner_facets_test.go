package research

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/search"
)

func TestFacetLines_tellsThePlannerWhatKindsTheCorpusHolds(t *testing.T) {
	facets := search.Facets{
		Topics:  []search.FacetTopic{{Name: "a subject"}},
		Sources: []search.FacetSource{{Name: "A Provider"}},
		Kinds:   []search.FacetKind{{Kind: "book", Count: 150}, {Kind: "article", Count: 4426}},
	}
	got := facetLines(facets)

	for _, want := range []string{"a subject", "A Provider", "book", "article"} {
		if !strings.Contains(got, want) {
			t.Errorf("the planner is not told %q:\n%s", want, got)
		}
	}
	if !strings.Contains(got, "150") {
		t.Errorf("the kind counts are missing, so the planner cannot weigh them:\n%s", got)
	}
}

// TestFacetLines_emptyIsStatedNotBlank keeps an empty corpus from rendering as an empty
// list, which a model reads as "no constraint" rather than "nothing here".
func TestFacetLines_emptyIsStatedNotBlank(t *testing.T) {
	if got := facetLines(search.Facets{}); !strings.Contains(got, "(none)") {
		t.Fatalf("an empty corpus rendered as %q", got)
	}
}
