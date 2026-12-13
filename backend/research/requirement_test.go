package research

import (
	"fmt"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/skills"
)

func requiringMethods() map[string]skills.Requirements {
	return map[string]skills.Requirements{
		"compare-sources": {
			MinWorks: 2,
			Message:  "Compare sources needs at least two works to compare, or none to compare against the whole corpus",
		},
		"build-a-timeline": {
			StatedRange: true,
			Message:     "Build a timeline needs a period chosen or all time stated before the research begins",
		},
	}
}

func oneWorkPlan(method string) Plan {
	plan := samplePlan()
	plan.Method = method
	plan.Concepts = []Concept{
		{ID: "c1", Term: "value", Kind: "concept", Sense: "mature", Gloss: "what labour creates"},
		{ID: "w1", Term: "A Study of Uneven Growth", Kind: "work"},
	}
	plan.Relations = nil
	return plan
}

func TestARequirementRefusesAPlanThatMissesIt(t *testing.T) {
	_, err := ValidateAgainst(oneWorkPlan("compare-sources"), []string{"compare-sources"}, requiringMethods())
	if err == nil {
		t.Fatal("a one-work comparison was accepted")
	}
	if !strings.Contains(err.Error(), "at least two works") {
		t.Fatalf("the refusal is not the declared message: %v", err)
	}
}

func TestARequirementAcceptsAPlanThatMeetsIt(t *testing.T) {
	plan := oneWorkPlan("compare-sources")
	plan.Concepts = append(plan.Concepts,
		Concept{ID: "w2", Term: "Another Work", Kind: "work"})
	if _, err := ValidateAgainst(plan, []string{"compare-sources"}, requiringMethods()); err != nil {
		t.Fatalf("a two-work comparison was refused: %v", err)
	}
}

func TestAMethodThatRequiresNothingIsUnchanged(t *testing.T) {
	plan := oneWorkPlan("literature-review")
	if _, err := ValidateAgainst(plan, []string{"literature-review"}, requiringMethods()); err != nil {
		t.Fatalf("a one-work survey was refused: %v", err)
	}
}

func TestAStatedRangeRequirementIsCheckedWhereTheScopeIsKnown(t *testing.T) {
	reqs := map[string]skills.Requirements{
		"build-a-timeline": requiringMethods()["build-a-timeline"],
	}
	scope := store.DefaultScope()
	scope.RangeStated = false
	err := RequireScope("build-a-timeline", reqs, scope)
	if err == nil {
		t.Fatal("a timeline scope with no stated range was accepted")
	}
	if !strings.Contains(err.Error(), "all time") {
		t.Fatalf("the refusal is not the declared message: %v", err)
	}
	scope.RangeStated = true
	if err := RequireScope("build-a-timeline", reqs, scope); err != nil {
		t.Fatalf("a stated range was refused: %v", err)
	}
}

func TestValidateStillEnforcesTheShippedDeclaration(t *testing.T) {
	err := Validate(oneWorkPlan("compare-sources"), []string{"compare-sources"})
	if err == nil {
		t.Fatal("Validate accepted a one-work comparison; the shipped declaration must still fire")
	}
	if !strings.Contains(err.Error(), "at least two works") {
		t.Fatalf("the refusal is not the declared message: %v", err)
	}
}

func timelinePlan(periods int) Plan {
	plan := oneWorkPlan("build-a-timeline")
	plan.Concepts = []Concept{
		{ID: "c1", Term: "extraction", Kind: "concept", Sense: "what drains the surplus", Gloss: "drains surplus"},
	}
	for i := range periods {
		plan.Concepts = append(plan.Concepts, Concept{
			ID: fmt.Sprintf("p%d", i+1), Term: fmt.Sprintf("period %d", i+1), Kind: "period",
			Sense: fmt.Sprintf("the %dth formulation", i+1), Gloss: fmt.Sprintf("formulation %d", i+1),
		})
	}
	return plan
}

func TestATimelineNeedsTwoPeriodsBeforeItCanBeEdited(t *testing.T) {
	reqs := map[string]skills.Requirements{
		"build-a-timeline": {
			MinPeriods:    2,
			PeriodMessage: "Build a timeline needs at least two periods to order, or it is a single dated claim",
		},
	}
	_, err := ValidateAgainst(timelinePlan(1), []string{"build-a-timeline"}, reqs)
	if err == nil {
		t.Fatal("a one-period timeline was accepted; there is nothing to order it against")
	}
	if !strings.Contains(err.Error(), "at least two periods") {
		t.Fatalf("the refusal is not the declared message: %v", err)
	}
	if _, err := ValidateAgainst(timelinePlan(2), []string{"build-a-timeline"}, reqs); err != nil {
		t.Fatalf("a two-period timeline was refused: %v", err)
	}
}

func TestATimelineRequirementCountsPeriodsNotIdeas(t *testing.T) {
	reqs := map[string]skills.Requirements{
		"build-a-timeline": {MinPeriods: 2, PeriodMessage: "Build a timeline needs at least two periods to order"},
	}
	plan := timelinePlan(0)
	plan.Concepts = append(plan.Concepts,
		Concept{ID: "k1", Term: "dependence", Kind: "concept", Sense: "the structure left behind", Gloss: "left behind"},
		Concept{ID: "k2", Term: "surplus", Kind: "concept", Sense: "what leaves the colony", Gloss: "what leaves"},
	)
	_, err := ValidateAgainst(plan, []string{"build-a-timeline"}, reqs)
	if err == nil {
		t.Fatal("two ideas satisfied a period requirement; ideas are not periods")
	}
}
