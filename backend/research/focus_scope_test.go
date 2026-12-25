package research

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
)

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

func TestExcludedWorksAreRemovedFromScope(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{
		"A Held Book":       781,
		"Another Held Book": 1438,
	}}
	plan := Plan{FocusOnly: true, ExcludedWorks: []string{"Another Held Book"}, Concepts: []Concept{
		{ID: "w1", Term: "A Held Book", Kind: "work"},
		{ID: "w2", Term: "Another Held Book", Kind: "work"},
	}}
	svc := &Service{Harvest: HarvestDeps{Store: titledStore{resolver}}}
	scope := svc.resolveScope(context.Background(), resolver, plan)
	if scope == nil {
		t.Fatal("focus-only did not confine the search")
	}
	if len(scope.DocumentIDs) != 1 || scope.DocumentIDs[0] != 781 {
		t.Fatalf("scope = %v, want only the non-excluded work", scope.DocumentIDs)
	}
}

func TestExcludedDocumentsResolvesTitles(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{"Another Held Book": 1438}}
	plan := Plan{ExcludedWorks: []string{"Another Held Book", "Missing", "another held book"}}
	svc := &Service{Harvest: HarvestDeps{Store: titledStore{resolver}}}
	ids := svc.excludedDocuments(context.Background(), plan)
	if len(ids) != 1 || ids[0] != 1438 {
		t.Fatalf("excludedDocuments = %v, want [1438]", ids)
	}
}

// TestFocusOnlyScopesASingleWork keeps the switch honest for the one-work case: a
// reader who asked for exactly one work must get it, even though one book is not a
// comparison and the corpus is the default for everything else.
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

func (titledStore) FinishHarvest(context.Context, uuid.UUID, string, string, int, int) error {
	return nil
}

func (titledStore) FinishedHarvests(context.Context, uuid.UUID) (map[string]string, error) {
	return nil, nil
}

func (titledStore) CountEvidence(context.Context, uuid.UUID) (int, error) { return 0, nil }

func (titledStore) ListEvidence(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	return nil, nil
}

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
	plan.FocusOnly = true
	if got := svc.extraWorks(context.Background(), plan); got != nil {
		t.Fatalf("extra works = %v under focus-only, want none", got)
	}
}

// TestAPlannerNamedWorkDoesNotScope pins the switch as the only thing that
// confines a search. A planner naming two texts has chosen what to cite; when
// that became a shelf, a survey of a whole library searched two books' openings
// and never reached the rest.
func TestAPlannerNamedWorkDoesNotScope(t *testing.T) {
	resolver := &fakeTitles{known: map[string]int64{
		"A Study of Uneven Growth": 781,
		"Economic Development":     1438,
	}}
	plan := Plan{Concepts: []Concept{
		{ID: "w1", Term: "A Study of Uneven Growth", Kind: "work"},
		{ID: "w2", Term: "Economic Development", Kind: "work"},
	}}
	if scope := (&Service{}).resolveScope(context.Background(), resolver, plan); scope != nil {
		t.Fatalf("scope = %+v, want none: the reader did not ask to confine the search", scope)
	}
	plan.FocusOnly = true
	scope := (&Service{}).resolveScope(context.Background(), resolver, plan)
	if scope == nil || len(scope.DocumentIDs) != 2 {
		t.Fatalf("scope = %+v, want both named works once the switch is on", scope)
	}
}

func TestAFocusOnlyPlanWithNoHeldWorksFailsRatherThanReadingTheCorpus(t *testing.T) {
	svc := &Service{Harvest: HarvestDeps{
		Store:     titledStore{&fakeTitles{known: map[string]int64{}}},
		Retriever: &recordingRetriever{},
		Model:     &scriptModel{repeat: `[]`},
	}}
	raw, err := json.Marshal(Plan{FocusOnly: true, Concepts: []Concept{
		{ID: "w1", Term: "A Book The Library Lacks", Kind: "work"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	step, err := svc.harvestStep(context.Background(), store.ResearchJob{ID: uuid.New(), Plan: raw})
	if err != nil {
		t.Fatalf("harvestStep: %v", err)
	}
	if step.Next != Failed || step.Reason != "focus_works_unavailable" {
		t.Fatalf("next=%v reason=%q, want the job failed rather than reading the corpus",
			step.Next, step.Reason)
	}
}
