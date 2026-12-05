package research

import (
	"encoding/json"
	"fmt"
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
	// The count follows the question's complexity: the planner is told to use as
	// many sub-questions as the question needs, so two is valid and eight is
	// valid. What must not pass is a plan with too few to be research, or a
	// runaway one that would spend a job's budget before retrieving anything.
	one := ok
	one.SubQuestions = ok.SubQuestions[:1]
	if err := Validate(one, methods); err == nil {
		t.Fatal("a one sub-question plan was accepted")
	}
	many := ok
	for i := range 19 {
		many.SubQuestions = append(many.SubQuestions, SubQuestion{
			ID: "x" + string(rune('a'+i)), Text: "More.", Queries: []string{"q"},
			Rationale: "Because it is another line of inquiry.",
		})
	}
	if err := Validate(many, methods); err == nil {
		t.Fatal("a 22 sub-question plan was accepted")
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
			{ID: "q1", Text: "How is the term introduced?", Queries: []string{"term introduction"}, Rationale: "Finds the first use, so a later change can be measured against it."},
			{ID: "q2", Text: "What later formulation revises it?", Queries: []string{"later formulation"}, Rationale: "Locates the revision the question turns on."},
			{ID: "q3", Text: "Where do the two disagree?", Queries: []string{"disagreement"}, Rationale: "Tests whether the two passages argue or merely differ."},
		},
		Concepts: []Concept{
			{ID: "c1", Term: "value", Kind: "concept", Sense: "mature"},
			{ID: "c2", Term: "labour", Kind: "concept"},
		},
		Relations: []Relation{{From: "c1", To: "c2", Relation: "presupposes"}},
	}
}

// TestValidateRequiresARationale guards the only part of a sub-question a
// reader sees. The queries are model instructions and are not rendered, so a
// plan without a rationale leaves the checkpoint as a bare question with no
// reason to research it.
func TestValidateRequiresARationale(t *testing.T) {
	methods := []string{"literature-review"}
	plan := samplePlan()
	plan.SubQuestions[0].Rationale = ""
	if err := Validate(plan, methods); err == nil {
		t.Fatal("a sub-question with no rationale was accepted")
	}
}

// TestParsePlanAcceptsWhyAsARationale covers the provider naming drift that has
// bitten this parser before: the prompt asks for a rationale and a model
// answers with `why`.
func TestParsePlanAcceptsWhyAsARationale(t *testing.T) {
	raw := `{"version":"v1","method":"literature-review","sub_questions":[
		{"id":"q1","question":"One?","search_queries":["a"],"why":"Because it locates the first use."},
		{"id":"q2","question":"Two?","search_queries":["b"],"why":"Because it names the revision."},
		{"id":"q3","question":"Three?","search_queries":["c"],"why":"Because it separates argument from mechanism."}]}`
	plan, err := ParsePlan(raw, []string{"literature-review"})
	if err != nil {
		t.Fatal(err)
	}
	if plan.SubQuestions[0].Rationale != "Because it locates the first use." {
		t.Fatalf("rationale %q", plan.SubQuestions[0].Rationale)
	}
}

// TestAConceptWithNoTermIsDroppedNotFatal is the failure a real plan hit: the
// model emitted an id with an empty term, and the whole plan was rejected —
// costing a full retry to fix one broken entry. A nameless concept is not
// something a reader could check, but it does not poison the rest.
func TestAConceptWithNoTermIsDroppedNotFatal(t *testing.T) {
	methods := []string{"literature-review"}
	plan := samplePlan()
	plan.Concepts = append(plan.Concepts, Concept{ID: "c9", Term: "   "})
	if err := Validate(plan, methods); err != nil {
		t.Fatalf("a blank concept failed the whole plan: %v", err)
	}
}

// TestARelationToAMissingConceptIsDropped is the failure three real plans hit in
// a row: the model invented endpoints (`c3`, `colonial_extraction`,
// `c_colonial_extraction`) that matched no concept id, and the whole plan was
// rejected — a full retry each time to fix one dangling edge.
//
// The relation is dropped because a claim between two things, one of which does
// not exist, cannot be drawn or checked. The plan survives.
func TestARelationToAMissingConceptIsDropped(t *testing.T) {
	methods := []string{"literature-review"}
	plan := samplePlan()
	plan.Concepts = append(plan.Concepts, Concept{ID: "c9"})
	plan.Relations = append(plan.Relations, Relation{From: "c1", To: "c9", Relation: "presupposes"})
	// c9 arrives with no term above, so it is dropped, and the relation with it.
	plan.Relations = append(plan.Relations, Relation{From: "c1", To: "does-not-exist", Relation: "presupposes"})
	if err := Validate(plan, methods); err != nil {
		t.Fatalf("a dangling relation failed the whole plan: %v", err)
	}
}

// TestARelationStillNeedsAKnownPredicate guards the part that must stay strict:
// the closed vocabulary is the whole point of the relation list, so an
// unrecognised word is still a failure.
func TestARelationStillNeedsAKnownPredicate(t *testing.T) {
	methods := []string{"literature-review"}
	plan := samplePlan()
	plan.Relations = []Relation{{From: "c1", To: "c2", Relation: "is-related-to"}}
	if err := Validate(plan, methods); err == nil {
		t.Fatal("an unknown predicate was accepted")
	}
}

// TestEveryConceptWithoutATermFails covers the decoding bug, not a thin plan: a
// real response arrived with eight concepts and every term empty because the
// model wrote a field name the parser did not read. Storing that produced eight
// unlabelled boxes and an empty sources list.
func TestEveryConceptWithoutATermFails(t *testing.T) {
	methods := []string{"literature-review"}
	plan := samplePlan()
	for i := range plan.Concepts {
		plan.Concepts[i].Term = ""
	}
	if err := Validate(plan, methods); err == nil {
		t.Fatal("a plan whose every concept had no term was accepted")
	}
}

// TestConceptAcceptsAPlausibleNameField pins the alias set: three times this
// parser has lost data to a provider naming a field differently.
func TestConceptAcceptsAPlausibleNameField(t *testing.T) {
	for _, field := range []string{"term", "name", "label", "title"} {
		raw := fmt.Sprintf(`{"id":"c1","%s":"underdevelopment","kind":"concept"}`, field)
		var concept Concept
		if err := json.Unmarshal([]byte(raw), &concept); err != nil {
			t.Fatalf("%s: %v", field, err)
		}
		if concept.Term != "underdevelopment" {
			t.Fatalf("%s: term = %q", field, concept.Term)
		}
	}
}
