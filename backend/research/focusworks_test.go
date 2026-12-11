package research

import (
	"fmt"
	"testing"
)

// TestMergeFocusWorksStopsAtTheSourceCap is the claim that the merge cannot produce a
// plan the validator would refuse. Without the cap, pinning twelve works on a plan that
// already names one would draft a valid plan and then store thirteen sources, which
// every later read would reject.
func TestMergeFocusWorksStopsAtTheSourceCap(t *testing.T) {
	plan := samplePlan()
	plan.Concepts = []Concept{
		{ID: "c1", Term: "a first idea", Kind: "concept", Gloss: "the idea", Sense: "what it argues"},
	}
	// One more than the cap, all distinct.
	works := make([]string, 0, maxSources+2)
	for i := 0; i < maxSources+2; i++ {
		works = append(works, fmt.Sprintf("Work %d", i))
	}
	got := mergeFocusWorks(plan, works)

	sources := 0
	for _, concept := range got.Concepts {
		if isSourceKind(concept.Kind) {
			sources++
		}
	}
	if sources != maxSources {
		t.Fatalf("sources = %d, want the cap %d", sources, maxSources)
	}
	if err := Validate(got, []string{"literature-review"}); err != nil {
		t.Fatalf("the capped plan is invalid: %v", err)
	}
	// The ones that survived are the earliest, so the reader's first choices win.
	if got.Concepts[len(got.Concepts)-1].Term != fmt.Sprintf("Work %d", maxSources-1) {
		t.Fatalf("kept %q, want the first %d works", got.Concepts[len(got.Concepts)-1].Term, maxSources)
	}
}

// TestMergeFocusWorksDoesNotDuplicateAWorkTheModelNamed keeps the merge idempotent: a
// planner that already named the pinned work must not produce it twice, which would be
// two sources for one text and a plan the validator refuses.
func TestMergeFocusWorksDoesNotDuplicateAWorkTheModelNamed(t *testing.T) {
	plan := samplePlan()
	plan.Concepts = []Concept{
		{ID: "w1", Term: "The Named Work", Kind: "work"},
	}
	got := mergeFocusWorks(plan, []string{"the named work"})
	if len(got.Concepts) != 1 {
		t.Fatalf("concepts = %+v, want the one the model named", got.Concepts)
	}
	if got.Concepts[0].AddedByReader {
		t.Fatal("a planner-chosen work was relabelled as reader-added")
	}
}
