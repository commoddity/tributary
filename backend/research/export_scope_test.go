package research

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
)

func TestAnExportedReportStillStatesItsScopeBecauseTheScopeLivesOnTheJob(t *testing.T) {
	plan := samplePlan()
	plan.Concepts = []Concept{
		{ID: "w1", Term: "Coastal Trade and Uneven Growth", Kind: "work"},
		{ID: "w2", Term: "Collected Essays on Development", Kind: "work"},
	}
	raw, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	job := store.ResearchJob{
		ID: uuid.New(), Method: "compare-sources", Plan: raw,
		Scope: store.JobScope{Kinds: []string{"book", "article"}, IncludeJournalism: false},
	}

	scope := storedReportScope(job)
	if scope == nil {
		t.Fatal("an export from the store lost its scope")
	}
	if len(scope.Works) != 2 || scope.NewsExcluded != true {
		t.Fatalf("the rebuilt scope is not the job's: %+v", scope)
	}
}

func TestAJobWithNoStoredPlanHasNoScopeLine(t *testing.T) {
	if scope := storedReportScope(store.ResearchJob{Method: "literature-review"}); scope != nil {
		t.Fatalf("a job with no plan produced a scope: %+v", scope)
	}
}
