package research

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

func actorOnlyComparePlan() Plan {
	plan := samplePlan()
	plan.Method = "compare-sources"
	plan.Concepts = []Concept{
		{ID: "c1", Term: "nonviolence", Kind: "concept", Sense: "the strategy of refusing violence", Gloss: "refuses violence"},
		{ID: "a1", Term: "A Public Figure", Kind: "actor"},
	}
	plan.Relations = nil
	return plan
}

func TestCompareSourcesActorCentredPlanRetriesWithWorkNames(t *testing.T) {
	bad, err := json.Marshal(actorOnlyComparePlan())
	if err != nil {
		t.Fatal(err)
	}
	good := samplePlan()
	good.Method = "compare-sources"
	good.Concepts = []Concept{
		{ID: "c1", Term: "nonviolence", Kind: "concept", Sense: "the strategy of refusing violence", Gloss: "refuses violence"},
		{ID: "w1", Term: "First Work", Kind: "work"},
		{ID: "w2", Term: "Second Work", Kind: "work"},
	}
	good.Relations = nil
	goodJSON, err := json.Marshal(good)
	if err != nil {
		t.Fatal(err)
	}
	fake := &scriptModel{texts: []string{string(bad), string(goodJSON)}, keepAllPrompts: true}
	plan, err := DraftPlan(context.Background(), fake, prompts.Loader{}, search.Facets{},
		"Compare how the figure and the movement describe nonviolence",
		"compare-sources", []string{"compare-sources"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Method != "compare-sources" {
		t.Fatalf("method %q", plan.Method)
	}
	if fake.calls != 2 {
		t.Fatalf("calls = %d, want a retry after the actor-only plan", fake.calls)
	}
	if len(fake.allPrompts) < 2 || !strings.Contains(fake.allPrompts[1], "name the works you will compare, not only the person") {
		t.Fatalf("retry prompt missing Work-name correction: %q", lastPrompt(fake.allPrompts))
	}
}

func lastPrompt(prompts []string) string {
	if len(prompts) == 0 {
		return ""
	}
	return prompts[len(prompts)-1]
}
