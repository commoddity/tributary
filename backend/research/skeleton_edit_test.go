package research

import (
	"testing"

	"github.com/commoddity/tributary/backend/skills"
)

func TestAConceptTheReaderIntroducedIsMarkedAsTheirs(t *testing.T) {
	stored := twoPeriodPlan()
	incoming := twoPeriodPlan()
	incoming.Concepts = append(incoming.Concepts, Concept{
		ID: "c9", Term: "surplus", Kind: "concept",
		Sense: "what leaves the colony", Gloss: "what leaves",
	})

	out := markReaderAdditionsFromStored(stored, incoming)
	byID := map[string]Concept{}
	for _, concept := range out.Concepts {
		byID[concept.ID] = concept
	}
	if !byID["c9"].AddedByReader {
		t.Fatalf("a concept the reader introduced is not marked as theirs: %+v", out.Concepts)
	}
	if byID["p1"].AddedByReader {
		t.Fatal("a concept the planner drafted was marked as the reader's")
	}
}

func TestAConceptTheClientCallsItsOwnIsNotTrustedBecauseTheFlagScopesASearch(t *testing.T) {
	stored := twoPeriodPlan()
	incoming := twoPeriodPlan()
	incoming.Concepts[0].AddedByReader = true

	out := markReaderAdditionsFromStored(stored, incoming)
	if out.Concepts[0].AddedByReader {
		t.Fatal("the client's own flag was believed over the stored plan")
	}
}

func TestReorderingRelationsIsCarriedThrough(t *testing.T) {
	stored := twoPeriodPlan()
	stored.Relations = []Relation{
		{From: "p1", To: "p2", Relation: "determines", Why: "The first period sets the second."},
		{From: "p2", To: "p1", Relation: "presupposes", Why: "The second period reads the first back."},
	}
	incoming := twoPeriodPlan()
	incoming.Relations = []Relation{stored.Relations[1], stored.Relations[0]}

	out := markReaderAdditionsFromStored(stored, incoming)
	if len(out.Relations) != 2 || out.Relations[0].Relation != "presupposes" {
		t.Fatalf("the reader's relation order was lost: %+v", out.Relations)
	}
}

func TestAConceptTheReaderIntroducedSurvivesValidation(t *testing.T) {
	stored := twoPeriodPlan()
	incoming := twoPeriodPlan()
	incoming.Concepts = append(incoming.Concepts, Concept{
		ID: "w9", Term: "A Work The Reader Added", Kind: "work",
		Sense: "a work the reader added to this plan.",
	})

	plan, err := ValidateAgainst(markReaderAdditionsFromStored(stored, incoming),
		[]string{"build-a-timeline"}, skills.ShippedRequirements())
	if err != nil {
		t.Fatalf("a marked plan was refused: %v", err)
	}
	kept := false
	for _, concept := range plan.Concepts {
		if concept.ID == "w9" && concept.AddedByReader {
			kept = true
		}
	}
	if !kept {
		t.Fatalf("the reader's flag did not survive validation: %+v", plan.Concepts)
	}
}
