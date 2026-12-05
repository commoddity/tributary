package research

import (
	"encoding/json"
	"testing"
)

func TestPlanCapsKeepTheCheckpointReadable(t *testing.T) {
	methods := []string{"literature-review"}
	plan := samplePlan()
	for i := range 7 {
		plan.Concepts = append(plan.Concepts, Concept{ID: "extra" + string(rune('a'+i)), Term: "term" + string(rune('a'+i)), Kind: "concept"})
	}
	if len(plan.Concepts) != 9 {
		t.Fatalf("fixture has %d concepts", len(plan.Concepts))
	}
	if err := Validate(plan, methods); err == nil {
		t.Fatal("a nine-concept plan was accepted")
	}
	plan = samplePlan()
	for range 6 {
		plan.Relations = append(plan.Relations, Relation{From: "c1", To: "c2", Relation: "presupposes"})
	}
	if err := Validate(plan, methods); err == nil {
		t.Fatal("a seven-relation plan was accepted")
	}
	if err := Validate(samplePlan(), methods); err != nil {
		t.Fatalf("a two-concept plan was rejected: %v", err)
	}
}

func TestParsePlanAcceptsAFencedAnswer(t *testing.T) {
	raw, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	methods := []string{"literature-review", "compare-sources", "build-a-timeline"}
	// A real provider answers with a fence or a lead-in sentence; requiring a
	// bare object rejected every plan while scripted tests passed.
	for _, text := range []string{
		"```json\n" + string(raw) + "\n```",
		"Here is the plan:\n\n" + string(raw),
		string(raw),
	} {
		if _, err := ParsePlan(text, methods); err != nil {
			t.Fatalf("ParsePlan rejected %q: %v", text[:20], err)
		}
	}
	if _, err := ParsePlan("no object here", methods); err == nil {
		t.Fatal("a response with no object was accepted")
	}
}

func TestValidatePlan(t *testing.T) {
	methods := []string{"literature-review", "compare-sources", "build-a-timeline"}
	ok := samplePlan()
	if err := Validate(ok, methods); err != nil {
		t.Fatal(err)
	}
	two := ok
	two.SubQuestions = ok.SubQuestions[:2]
	if err := Validate(two, methods); err == nil {
		t.Fatal("two sub-questions were accepted")
	}
	eight := ok
	for i := range 5 {
		eight.SubQuestions = append(eight.SubQuestions, SubQuestion{ID: "x" + string(rune('a'+i)), Text: "More.", Queries: []string{"q"}})
	}
	if err := Validate(eight, methods); err == nil {
		t.Fatal("eight sub-questions were accepted")
	}
	unknown := ok
	unknown.Method = "missing"
	if err := Validate(unknown, methods); err == nil {
		t.Fatal("unknown method was accepted")
	}
	badRel := ok
	badRel.Relations = []Relation{{From: "c1", To: "c2", Relation: "is-related-to"}}
	if err := Validate(badRel, methods); err == nil {
		t.Fatal("free-text relation was accepted")
	}
	split := ok
	split.Concepts = append(split.Concepts, Concept{ID: "c3", Term: "value", Sense: "early"})
	if err := Validate(split, methods); err != nil {
		t.Fatalf("split sense rejected: %v", err)
	}
	dup := split
	dup.Concepts = append(dup.Concepts, Concept{ID: "c4", Term: "value", Sense: "early"})
	if err := Validate(dup, methods); err == nil {
		t.Fatal("duplicate sense was accepted")
	}
}

func samplePlan() Plan {
	return Plan{
		Version: "v1",
		Method:  "literature-review",
		SubQuestions: []SubQuestion{
			{ID: "q1", Text: "How is the term introduced?", Queries: []string{"term introduction"}},
			{ID: "q2", Text: "What later formulation revises it?", Queries: []string{"later formulation"}},
			{ID: "q3", Text: "Where do the two disagree?", Queries: []string{"disagreement"}},
		},
		Concepts: []Concept{
			{ID: "c1", Term: "value", Kind: "concept", Sense: "mature"},
			{ID: "c2", Term: "labour", Kind: "concept"},
		},
		Relations: []Relation{{From: "c1", To: "c2", Relation: "presupposes"}},
	}
}
