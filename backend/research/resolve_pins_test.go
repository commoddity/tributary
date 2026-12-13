package research

import (
	"context"
	"testing"
)

func TestResolvePinsTurnsATitleIntoTheDocumentTheCorpusHolds(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{"A Study of Uneven Growth": 781}}
	svc := &Service{}
	plan := samplePlan()
	plan.SubQuestions[0].PinnedWorks = []string{"A Study of Uneven Growth", "A Work The Corpus Lacks"}

	got := svc.resolvePins(context.Background(), resolver, plan)

	if len(got.SubQuestions[0].PinnedIDs) != 1 || got.SubQuestions[0].PinnedIDs[0] != 781 {
		t.Fatalf("pinned ids = %v, want [781]; a work the corpus lacks must drop, not widen", got.SubQuestions[0].PinnedIDs)
	}
	if len(got.SubQuestions[1].PinnedIDs) != 0 {
		t.Fatalf("a sibling line acquired pins %v", got.SubQuestions[1].PinnedIDs)
	}
}

func TestResolvePinsLeavesAPlanWithNoPinsUntouched(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{"A Study of Uneven Growth": 781}}
	svc := &Service{}
	got := svc.resolvePins(context.Background(), resolver, samplePlan())

	if len(resolver.calls) != 0 {
		t.Fatalf("an unpinned plan resolved %v, which is a lookup per question", resolver.calls)
	}
	if len(got.SubQuestions[0].PinnedIDs) != 0 {
		t.Fatalf("an unpinned line acquired %v", got.SubQuestions[0].PinnedIDs)
	}
}
