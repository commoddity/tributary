package research

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
)

func relationAnswer(t *testing.T, relations ...Relation) string {
	t.Helper()
	raw, err := json.Marshal(struct {
		Relations []Relation `json:"relations"`
	}{Relations: relations})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestARedescribedIdeaRedraftsTheArrows(t *testing.T) {
	stored := twoPeriodPlan()
	changed := twoPeriodPlan()
	changed.Concepts[0].Sense = "the first formulation, as the reader now reads it"
	if !planChanged(stored, changed) {
		t.Fatal("a redefined idea was not seen as a change")
	}

	m := &scriptModel{texts: []string{relationAnswer(t,
		Relation{From: "p1", To: "p2", Relation: "determines", Why: "The first period sets the second."},
	)}}
	got, err := rederiveRelations(context.Background(), m, prompts.Loader{}, "How did it change?", changed)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Relations) != 1 || got.Relations[0].Relation != "determines" {
		t.Fatalf("relations = %+v, want the redrafted arrow", got.Relations)
	}
	if !m.lastNoThinking || m.lastTemp == nil || *m.lastTemp != 0 {
		t.Fatalf("the relation rewrite must disable thinking at temperature 0: no_thinking=%v temp=%v", m.lastNoThinking, m.lastTemp)
	}
}

func TestNoQuestionEditRedraftsTheArrows(t *testing.T) {
	stored := samplePlan()

	rewritten := samplePlan()
	rewritten.SubQuestions[0].Text = "A rewritten line"
	if planChanged(stored, rewritten) {
		t.Fatal("a question rewrite redrafted the arrows, but the redraft prompt is built from the ideas, " +
			"the question and the method: it never reads a sub-question, so the call could not differ")
	}

	added := samplePlan()
	added.SubQuestions = append(added.SubQuestions, SubQuestion{
		ID: "sq_reader_1", Text: "A line the reader added", Queries: []string{"a"},
		Rationale: "A line the reader added to the plan.",
	})
	if planChanged(stored, added) {
		t.Fatal("an added question redrafted the arrows; a question is not a concept")
	}

	removed := samplePlan()
	removed.SubQuestions = removed.SubQuestions[:2]
	if planChanged(stored, removed) {
		t.Fatal("a removed question redrafted the arrows; a question is not a concept")
	}
}

func TestAddingAWorkLeavesTheArrowsAlone(t *testing.T) {
	stored := samplePlan()
	changed := samplePlan()
	changed.Concepts = append(changed.Concepts, Concept{
		ID: "w9", Term: "A Work The Reader Added", Kind: "work",
		Sense: "a work the reader added to this plan.",
	})
	if planChanged(stored, changed) {
		t.Fatal("adding a focus work redrafted the arrows, but focus works are not ideas in the argument")
	}
}

func TestAnUnchangedPlanRedraftsNothing(t *testing.T) {
	stored := samplePlan()
	if planChanged(stored, samplePlan()) {
		t.Fatal("an unchanged plan was treated as an edit, so a save would cost a model call")
	}
}

func TestAnArrowWithAnUnknownEndpointIsDropped(t *testing.T) {
	plan := twoPeriodPlan()
	m := &scriptModel{texts: []string{relationAnswer(t,
		Relation{From: "p1", To: "gone", Relation: "determines", Why: "A claim about a missing idea."},
		Relation{From: "p1", To: "p2", Relation: "presupposes", Why: "The second reads the first back."},
	)}}
	got, err := rederiveRelations(context.Background(), m, prompts.Loader{}, "q", plan)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Relations) != 1 || got.Relations[0].To != "p2" {
		t.Fatalf("relations = %+v, want only the arrow whose ideas exist", got.Relations)
	}
}

func TestAnArrowOutsideTheSevenPredicatesIsDropped(t *testing.T) {
	plan := twoPeriodPlan()
	m := &scriptModel{texts: []string{relationAnswer(t,
		Relation{From: "p1", To: "p2", Relation: "causes", Why: "A word the enum does not allow."},
	)}}
	got, err := rederiveRelations(context.Background(), m, prompts.Loader{}, "q", plan)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Relations) != 0 {
		t.Fatalf("relations = %+v, want none: the predicate is not in the enum", got.Relations)
	}
}

func TestARedraftThatFailsReturnsTheIdeasAndTheError(t *testing.T) {
	plan := twoPeriodPlan()
	plan.Relations = []Relation{
		{From: "p1", To: "p2", Relation: "determines", Why: "The first period sets the second."},
	}
	got, err := rederiveRelations(context.Background(), &scriptModel{}, prompts.Loader{}, "q", plan)
	if err == nil {
		t.Fatal("an empty model answer was accepted")
	}
	if len(got.Concepts) != len(plan.Concepts) {
		t.Fatalf("the reader's ideas were lost: %+v", got.Concepts)
	}
}

func TestTheRedraftAsksForAShortAnswerToBeAllowed(t *testing.T) {
	plan := twoPeriodPlan()
	m := &scriptModel{texts: []string{`{"relations":[]}`}}
	if _, err := rederiveRelations(context.Background(), m, prompts.Loader{}, "q", plan); err != nil {
		t.Fatal(err)
	}
	if !m.lastAllowShort {
		t.Fatal("the redraft did not allow a short answer, so an empty relation list would be read as a failed provider")
	}
}

func TestOneIdeaAloneMakesNoArrows(t *testing.T) {
	plan := twoPeriodPlan()
	plan.Concepts = plan.Concepts[:1]
	m := &scriptModel{}
	got, err := rederiveRelations(context.Background(), m, prompts.Loader{}, "q", plan)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Relations) != 0 {
		t.Fatalf("relations = %+v, want none: one idea connects to nothing", got.Relations)
	}
	if m.calls != 0 {
		t.Fatalf("the model was called %d times for an argument of one idea", m.calls)
	}
}

var _ model.Model = (*scriptModel)(nil)
