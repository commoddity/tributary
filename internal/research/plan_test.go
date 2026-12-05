package research

import "testing"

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
