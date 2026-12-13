package research

import (
	"context"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/prompts"
)

func editFixture() (Plan, Plan) {
	stored := samplePlan()
	incoming := samplePlan()
	return stored, incoming
}

func TestARewrittenLineGetsFreshQueriesAndItsSiblingsKeepTheirs(t *testing.T) {
	stored, incoming := editFixture()
	incoming.SubQuestions[0].Text = "How was the term first used?"
	incoming.SubQuestions[0].Queries = []string{"a query the client should not control"}
	model := &scriptModel{texts: []string{`{"queries":["first use of the term"],"rationale":"Finds the earliest use."}`}}

	got, err := applyEdits(context.Background(), model, prompts.Loader{}, stored, incoming)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if len(got.SubQuestions[0].Queries) != 1 || got.SubQuestions[0].Queries[0] != "first use of the term" {
		t.Fatalf("rewritten line queries = %v, want the regenerated set", got.SubQuestions[0].Queries)
	}
	if model.calls != 1 {
		t.Fatalf("model calls = %d, want one for the one changed line", model.calls)
	}
	for i := 1; i < len(stored.SubQuestions); i++ {
		if strings.Join(got.SubQuestions[i].Queries, ",") != strings.Join(stored.SubQuestions[i].Queries, ",") {
			t.Fatalf("an untouched sibling changed its queries: %v", got.SubQuestions[i].Queries)
		}
	}
}

func TestAReorderCallsNoModel(t *testing.T) {
	stored, incoming := editFixture()
	incoming.SubQuestions[0], incoming.SubQuestions[1] = incoming.SubQuestions[1], incoming.SubQuestions[0]
	model := &scriptModel{}

	got, err := applyEdits(context.Background(), model, prompts.Loader{}, stored, incoming)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if model.calls != 0 {
		t.Fatalf("a reorder made %d model calls, want none", model.calls)
	}
	if got.SubQuestions[0].ID != "q2" {
		t.Fatalf("order not kept: first is %q", got.SubQuestions[0].ID)
	}
}

func TestAnUnknownLineIdIsRefusedNamingIt(t *testing.T) {
	stored, incoming := editFixture()
	incoming.SubQuestions[0].ID = "made-up"
	_, err := applyEdits(context.Background(), &scriptModel{}, prompts.Loader{}, stored, incoming)
	if err == nil {
		t.Fatal("an unknown sub-question id was accepted")
	}
	if !strings.Contains(err.Error(), "made-up") {
		t.Fatalf("the refusal does not name the id: %v", err)
	}
}

func TestARewriteThatProducesNoQueryIsRefused(t *testing.T) {
	stored, incoming := editFixture()
	incoming.SubQuestions[0].Text = "Something else entirely?"
	model := &scriptModel{texts: []string{`{"queries":[]}`}}
	_, err := applyEdits(context.Background(), model, prompts.Loader{}, stored, incoming)
	if err == nil {
		t.Fatal("a rewrite that produced no query was accepted")
	}
}
