package research

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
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
		plan.Relations = append(plan.Relations, Relation{From: "c1", To: "c2", Relation: "presupposes", Why: "The same claim again."})
	}
	if err := Validate(plan, methods); err == nil {
		t.Fatal("a seven-relation plan was accepted")
	}
	if err := Validate(samplePlan(), methods); err != nil {
		t.Fatalf("a two-concept plan was rejected: %v", err)
	}
}

func TestPlanAcceptsUpToThirtyTwoSources(t *testing.T) {
	methods := []string{"literature-review"}
	sources := func(n int) Plan {
		plan := samplePlan()
		for i := range n {
			plan.Concepts = append(plan.Concepts, Concept{
				ID: "w" + string(rune('a'+i%26)) + string(rune('a'+i/26)), Term: "work " + string(rune('a'+i%26)) + string(rune('a'+i/26)),
				Kind: "work", Sense: "a source",
			})
		}
		return plan
	}
	if err := Validate(sources(13), methods); err != nil {
		t.Fatalf("a thirteen-source plan was refused: %v", err)
	}
	if err := Validate(sources(maxSources), methods); err != nil {
		t.Fatalf("a %d-source plan was refused: %v", maxSources, err)
	}
	if err := Validate(sources(maxSources+1), methods); err == nil {
		t.Fatalf("a %d-source plan was accepted", maxSources+1)
	}
}

func TestParsePlanAcceptsAFencedAnswer(t *testing.T) {
	raw, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	methods := []string{"literature-review", "compare-sources", "build-a-timeline"}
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
	badRel.Relations = []Relation{{From: "c1", To: "c2", Relation: "is-related-to", Why: "Some claim."}}
	if err := Validate(badRel, methods); err != nil {
		t.Fatalf("an invalid arrow failed the whole plan: %v", err)
	}
	got, err := Normalize(badRel, methods)
	if err != nil {
		t.Fatalf("an invalid arrow failed the whole plan: %v", err)
	}
	if len(got.Relations) != 0 {
		t.Fatalf("relations = %+v, want an unknown predicate dropped", got.Relations)
	}
	emptyRel := ok
	emptyRel.Relations = []Relation{{From: "c1", To: "c2", Relation: "", Why: "Some claim."}}
	if got, err := Normalize(emptyRel, methods); err != nil {
		t.Fatalf("an empty predicate failed the whole plan: %v", err)
	} else if len(got.Relations) != 0 {
		t.Fatalf("relations = %+v, want an empty predicate dropped", got.Relations)
	}
	split := ok
	split.Concepts = append(split.Concepts, Concept{ID: "c3", Term: "value", Sense: "early", Gloss: "an earlier sense"})
	if err := Validate(split, methods); err != nil {
		t.Fatalf("split sense rejected: %v", err)
	}
	dup := split
	dup.Concepts = append(dup.Concepts, Concept{ID: "c4", Term: "value", Sense: "early", Gloss: "the same"})
	if err := Validate(dup, methods); err == nil {
		t.Fatal("duplicate sense was accepted")
	}
}

// TestValidateDerivesTheDiagramLabel guards the label the diagram draws: a reader edits
// an idea's meaning once, and the node text follows from it rather than being a second
// field to keep in step.
func TestValidateDerivesTheDiagramLabel(t *testing.T) {
	methods := []string{"literature-review"}
	plan := samplePlan()
	plan.Concepts[0].Gloss = ""
	plan.Concepts[0].Sense = "what extraction leaves behind"
	got, err := Normalize(plan, methods)
	if err != nil {
		t.Fatalf("an idea with a meaning but no label was refused: %v", err)
	}
	if got.Concepts[0].Gloss != "what extraction leaves behind" {
		t.Fatalf("gloss = %q, want the idea's meaning", got.Concepts[0].Gloss)
	}
	sources := samplePlan()
	sources.Concepts = []Concept{{ID: "c1", Term: "How Europe Underdeveloped Africa", Kind: "work"}}
	sources.Relations = nil
	if err := Validate(sources, methods); err != nil {
		t.Fatalf("a work with no gloss was rejected: %v", err)
	}
}

// TestValidateRequiresARelationExplanation guards the part of a relation a
// reader can disagree with. The predicate alone names the kind of link, not the
// claim.
func TestValidateRequiresARelationExplanation(t *testing.T) {
	methods := []string{"literature-review"}
	plan := samplePlan()
	plan.Relations[0].Relation = "is-related-to"
	got, err := Normalize(plan, methods)
	if err != nil {
		t.Fatalf("an invalid arrow failed the whole plan: %v", err)
	}
	if len(got.Relations) != 0 {
		t.Fatalf("relations = %+v, want an unknown predicate dropped", got.Relations)
	}
	unknown := samplePlan()
	unknown.Relations[0].Relation = ""
	if got, err := Normalize(unknown, methods); err != nil {
		t.Fatalf("an empty predicate failed the whole plan: %v", err)
	} else if len(got.Relations) != 0 {
		t.Fatalf("relations = %+v, want an empty predicate dropped", got.Relations)
	}
	plan = samplePlan()
	plan.Relations[0].Why = ""
	if err := Validate(plan, methods); err == nil {
		t.Fatal("a relation with no explanation was accepted")
	}
}

// TestAGlossIsClippedNotRejected keeps a cosmetic fault from costing a retry. The
// field's whole purpose is to fit a small box, so an over-long one is trimmed
// rather than failing a plan that is otherwise sound.
func TestAGlossIsClippedNotRejected(t *testing.T) {
	methods := []string{"literature-review"}
	plan := samplePlan()
	plan.Concepts[0].Gloss = "a gloss that runs on well past the six words a diagram node can show without clipping"
	if err := Validate(plan, methods); err != nil {
		t.Fatalf("a long gloss was rejected: %v", err)
	}
	if got := utf8.RuneCountInString(plan.Concepts[0].Gloss); got > maxGlossRunes {
		t.Fatalf("gloss is %d runes, want at most %d", got, maxGlossRunes)
	}
}

func TestAddingASourceIsReportedAndAllowed(t *testing.T) {
	before := samplePlan()
	after := samplePlan()
	after.Concepts = append(after.Concepts,
		Concept{ID: "w1", Term: "Collected Essays", Kind: "work", Sense: "a collection the reader named"})

	note := describePlanChange(before, after, "Add Collected Essays to the sources", false)
	if strings.Contains(note, "did not change") {
		t.Fatalf("a source change reported as no change: %q", note)
	}
	if !strings.Contains(note, "added 1 source") {
		t.Fatalf("the note does not say what changed: %q", note)
	}
	if !strings.Contains(note, "Collected Essays") {
		t.Fatalf("the note dropped the request: %q", note)
	}
}

// TestAnEditThatChangesNothingSaysSo keeps the honest case honest: when nothing
// moved, including the sources, the note should say the plan did not change.
func TestAnEditThatChangesNothingSaysSo(t *testing.T) {
	note := describePlanChange(samplePlan(), samplePlan(), "make it better", false)
	if !strings.Contains(note, "did not change the plan") {
		t.Fatalf("note = %q", note)
	}
}

// TestAFullIdeaListStillAcceptsASource is the second half of that bug.
func TestAFullIdeaListStillAcceptsASource(t *testing.T) {
	methods := []string{"literature-review"}
	plan := samplePlan()
	plan.Concepts = nil
	for i := range maxConcepts {
		plan.Concepts = append(plan.Concepts, Concept{
			ID: "i" + string(rune('a'+i)), Term: "idea" + string(rune('a'+i)),
			Kind: "concept", Sense: "a sense", Gloss: "a gloss",
		})
	}
	plan.Relations = nil
	plan.Concepts = append(plan.Concepts,
		Concept{ID: "w1", Term: "Collected Essays", Kind: "work", Sense: "a collection"})
	if err := Validate(plan, methods); err != nil {
		t.Fatalf("a full idea list refused a source: %v", err)
	}
	plan.Concepts = append(plan.Concepts,
		Concept{ID: "i9", Term: "one too many", Kind: "concept", Sense: "s", Gloss: "g"})
	if err := Validate(plan, methods); err == nil {
		t.Fatal("a ninth idea was accepted")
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
			{ID: "c1", Term: "value", Kind: "concept", Sense: "mature", Gloss: "what labour creates"},
			{ID: "c2", Term: "labour", Kind: "concept", Gloss: "the source of value"},
		},
		Relations: []Relation{{From: "c1", To: "c2", Relation: "presupposes", Why: "Value only exists as the product of labour, so the second is prior."}},
	}
}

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

func TestAConceptWithNoTermIsDroppedNotFatal(t *testing.T) {
	methods := []string{"literature-review"}
	plan := samplePlan()
	plan.Concepts = append(plan.Concepts, Concept{ID: "c9", Term: "   "})
	if err := Validate(plan, methods); err != nil {
		t.Fatalf("a blank concept failed the whole plan: %v", err)
	}
}

func TestARelationToAMissingConceptIsDropped(t *testing.T) {
	methods := []string{"literature-review"}
	plan := samplePlan()
	plan.Concepts = append(plan.Concepts, Concept{ID: "c9"})
	plan.Relations = append(plan.Relations, Relation{From: "c1", To: "c9", Relation: "presupposes"})
	plan.Relations = append(plan.Relations, Relation{From: "c1", To: "does-not-exist", Relation: "presupposes"})
	if err := Validate(plan, methods); err != nil {
		t.Fatalf("a dangling relation failed the whole plan: %v", err)
	}
}

// TestARelationStillNeedsAKnownPredicate guards the part that must stay strict:
// the closed vocabulary is the whole point of the relation list, so an
// unrecognised word is dropped rather than stored.
func TestARelationStillNeedsAKnownPredicate(t *testing.T) {
	methods := []string{"literature-review"}
	plan := samplePlan()
	plan.Relations = []Relation{{From: "c1", To: "c2", Relation: "is-related-to"}}
	got, err := Normalize(plan, methods)
	if err != nil {
		t.Fatalf("an unknown predicate failed the whole plan: %v", err)
	}
	if len(got.Relations) != 0 {
		t.Fatalf("relations = %+v, want the unknown predicate dropped", got.Relations)
	}
}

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

func TestConceptRoundTripKeepsEveryField(t *testing.T) {
	want := Concept{
		ID: "c1", Term: "Collected Essays", Kind: "work",
		Gloss: "essays", Period: "1970s", Sense: "a collection",
		AddedByReader: true,
	}
	raw, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got Concept
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("round trip lost a field:\n got %+v\nwant %+v", got, want)
	}
}
