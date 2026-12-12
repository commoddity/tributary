package research

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
)

// TestAReaderAddedWorkDoesNotNarrowTheCorpus is the regression for a report that
// cited two works where the plan named four mechanisms.
//
// The reader added three focus works to a survey question. All three were in the
// corpus, so the old rule — "two or more held named works confines the search" —
// applied, and the harvest read only those three documents. One of them yielded
// nothing, so the report could cite two works and said nothing about the mechanism no
// added work covered. Adding a work means "read this as well", not "stop reading
// everything else".
func TestAReaderAddedWorkDoesNotNarrowTheCorpus(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{
		"A Held Book":      42,
		"A Held Article":   99,
		"A Second Article": 77,
	}}
	plan := Plan{Concepts: []Concept{
		{ID: "c1", Term: "finance capital", Kind: "concept"},
		{ID: "w1", Term: "A Held Book", Kind: "work", AddedByReader: true},
		{ID: "w2", Term: "A Held Article", Kind: "work", AddedByReader: true},
		{ID: "w3", Term: "A Second Article", Kind: "work", AddedByReader: true},
	}}
	svc := &Service{}
	if scope := svc.resolveScope(context.Background(), resolver, plan); scope != nil {
		t.Fatalf("reader-added works narrowed the search to %v", scope.DocumentIDs)
	}
}

// TestFocusOnlyConfinesToEveryNamedWork is the reader's own choice: with the switch on,
// the named works are the shelf, including the ones they added and including a single one.
func TestFocusOnlyConfinesToEveryNamedWork(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{
		"A Held Book":           781,
		"Another Held Book":     1438,
		"A Work We Do Not Hold": 0,
	}}
	plan := Plan{FocusOnly: true, Concepts: []Concept{
		{ID: "w1", Term: "A Held Book", Kind: "work"},
		{ID: "w2", Term: "Another Held Book", Kind: "work", AddedByReader: true},
	}}
	svc := &Service{}
	scope := svc.resolveScope(context.Background(), resolver, plan)
	if scope == nil {
		t.Fatal("focus-only did not confine the search")
	}
	if len(scope.DocumentIDs) != 2 {
		t.Fatalf("scope = %v, want both named works", scope.DocumentIDs)
	}
}

// TestFocusOnlyScopesASingleWork keeps the switch honest for the one-work case: the
// two-work floor exists to stop a survey collapsing into a monograph, and a reader who
// asked for exactly that must get it.
func TestFocusOnlyScopesASingleWork(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{"A Held Book": 781}}
	plan := Plan{FocusOnly: true, Concepts: []Concept{
		{ID: "w1", Term: "A Held Book", Kind: "work", AddedByReader: true},
	}}
	scope := (&Service{}).resolveScope(context.Background(), resolver, plan)
	if scope == nil || len(scope.DocumentIDs) != 1 || scope.DocumentIDs[0] != 781 {
		t.Fatalf("scope = %+v, want the single named work", scope)
	}
}

// titledStore is the test double for the two interfaces the harvest store must
// satisfy at once in production: it resolves titles and it persists evidence. The real
// *store.Store implements both, so a test of one half has to as well.
type titledStore struct {
	*fakeTitles
}

func (titledStore) SaveEvidence(context.Context, uuid.UUID, store.Evidence) error { return nil }

func (titledStore) FinishHarvest(context.Context, uuid.UUID, string, int, int) error { return nil }

func (titledStore) FinishedHarvests(context.Context, uuid.UUID) ([]string, error) { return nil, nil }

func (titledStore) CountEvidence(context.Context, uuid.UUID) (int, error) { return 0, nil }

func (titledStore) ListEvidence(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	return nil, nil
}

// TestAddedWorksAreSearchedInAdditionToTheCorpus is the other half of "read this as
// well": naming a work in the plan is not enough to get it read, because the
// sub-question's queries are about the plan's ideas. The harvest gets those document ids
// as an extra pass.
func TestAddedWorksAreSearchedInAdditionToTheCorpus(t *testing.T) {
	resolver := titledStore{&fakeTitles{known: map[string]int64{
		"A Work The Reader Added": 900,
		"A Planner Work":          901,
	}}}
	svc := &Service{Harvest: HarvestDeps{Store: resolver}}
	plan := Plan{Concepts: []Concept{
		{ID: "w1", Term: "A Planner Work", Kind: "work"},
		{ID: "w2", Term: "A Work The Reader Added", Kind: "work", AddedByReader: true},
	}}
	got := svc.extraWorks(context.Background(), plan)
	if len(got) != 1 || got[0] != 900 {
		t.Fatalf("extra works = %v, want only the reader-added document", got)
	}
	// Focus-only already searches these, so a second pass would be the same query twice.
	plan.FocusOnly = true
	if got := svc.extraWorks(context.Background(), plan); got != nil {
		t.Fatalf("extra works = %v under focus-only, want none", got)
	}
}

// TestAPlannerNamedWorkStillScopes keeps the original behaviour where it was right: a
// question that turns on two named texts is confined to them, so each gets depth rather
// than competing with every article about it.
func TestAPlannerNamedWorkStillScopes(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{
		"A Study of Uneven Growth": 781,
		"Economic Development":     1438,
	}}
	plan := Plan{Concepts: []Concept{
		{ID: "w1", Term: "A Study of Uneven Growth", Kind: "work"},
		{ID: "w2", Term: "Economic Development", Kind: "work"},
	}}
	scope := (&Service{}).resolveScope(context.Background(), resolver, plan)
	if scope == nil || len(scope.DocumentIDs) != 2 {
		t.Fatalf("scope = %+v, want both planner-named works", scope)
	}
}
