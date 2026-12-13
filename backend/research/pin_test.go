package research

import (
	"strings"
	"testing"
)

func pinnedPlan() Plan {
	plan := samplePlan()
	plan.Concepts = []Concept{
		{ID: "c1", Term: "value", Kind: "concept", Sense: "mature", Gloss: "what labour creates"},
		{ID: "w1", Term: "A Study of Uneven Growth", Kind: "work"},
	}
	plan.Relations = nil
	plan.SubQuestions[0].PinnedWorks = []string{"A Study of Uneven Growth"}
	return plan
}

func TestAPinOnAWorkThePlanNamesIsAccepted(t *testing.T) {
	if err := Validate(pinnedPlan(), []string{"literature-review"}); err != nil {
		t.Fatalf("a pin on a named work was refused: %v", err)
	}
}

func TestAPinOnAWorkThePlanDoesNotNameIsRefused(t *testing.T) {
	plan := pinnedPlan()
	plan.SubQuestions[0].PinnedWorks = []string{"A Book Nobody Named"}
	err := Validate(plan, []string{"literature-review"})
	if err == nil {
		t.Fatal("a pin on an unnamed work was accepted")
	}
	if !strings.Contains(err.Error(), "A Book Nobody Named") {
		t.Fatalf("the refusal does not name the work: %v", err)
	}
}

func TestAPinDoesNotAffectASiblingLine(t *testing.T) {
	plan := pinnedPlan()
	if len(plan.SubQuestions[1].PinnedWorks) != 0 {
		t.Fatal("the fixture pinned a sibling")
	}
	if err := Validate(plan, []string{"literature-review"}); err != nil {
		t.Fatalf("pin: %v", err)
	}
}
