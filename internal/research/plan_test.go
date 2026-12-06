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
	badRel.Relations = []Relation{{From: "c1", To: "c2", Relation: "is-related-to", Why: "Some claim."}}
	if err := Validate(badRel, methods); err == nil {
		t.Fatal("free-text relation was accepted")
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

// TestValidateRequiresAGloss guards the diagram's own text.
//
// The gloss exists so the drawing does not restate the bullet above it: the sense
// is a full clause written for a reader deciding whether the plan is pointed
// right, and at 150px that wrapped to five lines and was clipped. A plan without
// one renders as a box showing only a term, which is the bullet again.
func TestValidateRequiresAGloss(t *testing.T) {
	methods := []string{"literature-review"}
	plan := samplePlan()
	plan.Concepts[0].Gloss = ""
	if err := Validate(plan, methods); err == nil {
		t.Fatal("an idea with no gloss was accepted")
	}
	// A work or an actor is not drawn, so it needs no gloss.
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

// TestAddingASourceIsReportedAndAllowed is the bug a reader hit: they asked for
// a work to be added to the sources, and the note said "I did not change the
// questions" — true of the questions, false of the plan, and it read as a
// refusal.
//
// Two things had to be wrong for that. The note only counted sub-questions, and
// a plan already holding its full complement of concepts had no room for the
// source, so the model made the smallest change it could: none.
func TestAddingASourceIsReportedAndAllowed(t *testing.T) {
	before := samplePlan()
	after := samplePlan()
	after.Concepts = append(after.Concepts,
		Concept{ID: "w1", Term: "Decolonial Marxism", Kind: "work", Sense: "a collection the reader named"})

	note := describePlanChange(before, after, "Add Decolonial Marxism to the sources", false)
	if strings.Contains(note, "did not change") {
		t.Fatalf("a source change reported as no change: %q", note)
	}
	if !strings.Contains(note, "added 1 source") {
		t.Fatalf("the note does not say what changed: %q", note)
	}
	// The reader's own words are still there, so they can see what was understood.
	if !strings.Contains(note, "Decolonial Marxism") {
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
//
// Ideas and sources shared one cap, so a plan with eight concepts had no room
// for the work the reader asked to add. They are counted separately now, because
// adding the book a question is about does not make the argument more
// complicated.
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
		Concept{ID: "w1", Term: "Decolonial Marxism", Kind: "work", Sense: "a collection"})
	if err := Validate(plan, methods); err != nil {
		t.Fatalf("a full idea list refused a source: %v", err)
	}
	// The idea cap still holds on its own.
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

// TestConceptRoundTripKeepsEveryField guards the custom unmarshaller against the
// failure it has had four times: a field on the struct that the hand-written alias
// does not read.
//
// Three of those were naming drift (a provider writing `name` for `term`), which
// the alias set now covers. The fourth was plain omission — `added_by_reader`
// existed on the struct and not in the alias, so a plan the client wrote with the
// flag set decoded without it and every work looked planner-chosen. A round trip
// catches both kinds at once, which per-field assertions did not.
func TestConceptRoundTripKeepsEveryField(t *testing.T) {
	want := Concept{
		ID: "c1", Term: "Decolonial Marxism", Kind: "work",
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
