package research

import (
	"context"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/skills"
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

func TestAnUnchangedLineKeepsItsStoredRationale(t *testing.T) {
	stored, incoming := editFixture()
	incoming.SubQuestions[0].Rationale = ""

	got, err := applyEdits(context.Background(), &scriptModel{}, prompts.Loader{}, stored, incoming)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if got.SubQuestions[0].Rationale != stored.SubQuestions[0].Rationale {
		t.Fatalf("rationale = %q, want the stored one", got.SubQuestions[0].Rationale)
	}
}

func TestAnAddedLineHasQueriesGeneratedAndIsKeptInOrder(t *testing.T) {
	stored, incoming := editFixture()
	incoming.SubQuestions = append(incoming.SubQuestions,
		SubQuestion{ID: "sq_reader_1", Text: "What did the later reading add?"})
	model := &scriptModel{texts: []string{`{"queries":["later reading"],"rationale":"Locates the later reading."}`}}

	got, err := applyEdits(context.Background(), model, prompts.Loader{}, stored, incoming)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if model.calls != 1 {
		t.Fatalf("model calls = %d, want one for the one added line", model.calls)
	}
	last := got.SubQuestions[len(got.SubQuestions)-1]
	if last.ID != "sq_reader_1" {
		t.Fatalf("the added line moved: got %q", last.ID)
	}
	if len(last.Queries) != 1 || last.Queries[0] != "later reading" {
		t.Fatalf("added line queries = %v", last.Queries)
	}
	if last.Rationale != "Locates the later reading." {
		t.Fatalf("added line rationale = %q", last.Rationale)
	}
	if _, err := ValidateAgainst(got, []string{"literature-review"}, skills.ShippedRequirements()); err != nil {
		t.Fatalf("the plan with an added line was refused: %v", err)
	}
}

func TestAnAddedLineWithNoRationaleGetsOneDerivedFromItsText(t *testing.T) {
	stored, incoming := editFixture()
	incoming.SubQuestions = append(incoming.SubQuestions,
		SubQuestion{ID: "sq_reader_1", Text: "What did the later reading add?"})
	model := &scriptModel{texts: []string{`{"queries":["later reading"]}`}}

	got, err := applyEdits(context.Background(), model, prompts.Loader{}, stored, incoming)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	last := got.SubQuestions[len(got.SubQuestions)-1]
	if !strings.Contains(last.Rationale, "What did the later reading add?") {
		t.Fatalf("derived rationale = %q, want the line itself", last.Rationale)
	}
	if _, err := ValidateAgainst(got, []string{"literature-review"}, skills.ShippedRequirements()); err != nil {
		t.Fatalf("a plan with a derived rationale was refused: %v", err)
	}
}

func TestARemovedLineIsAbsentFromWhatIsStored(t *testing.T) {
	stored, incoming := editFixture()
	incoming.SubQuestions = incoming.SubQuestions[:2]
	model := &scriptModel{}

	got, err := applyEdits(context.Background(), model, prompts.Loader{}, stored, incoming)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if model.calls != 0 {
		t.Fatalf("a removal made %d model calls, want none", model.calls)
	}
	if len(got.SubQuestions) != 2 {
		t.Fatalf("lines = %d, want the two that remain", len(got.SubQuestions))
	}
	plan, err := ValidateAgainst(got, []string{"literature-review"}, skills.ShippedRequirements())
	if err != nil {
		t.Fatalf("the plan with a removed line was refused: %v", err)
	}
	for _, sub := range plan.SubQuestions {
		if sub.ID == "q3" {
			t.Fatal("a removed line was stored")
		}
	}
}

func TestALineNeedingQueriesIsRefusedWithNoModel(t *testing.T) {
	stored, incoming := editFixture()
	incoming.SubQuestions[0].Text = "A rewritten line"
	if _, err := applyEdits(context.Background(), nil, prompts.Loader{}, stored, incoming); err == nil {
		t.Fatal("a rewrite that needed queries was accepted with no model, so it would store none")
	}
}

func TestAnAddedLineIsRefusedWithNoModel(t *testing.T) {
	stored, incoming := editFixture()
	incoming.SubQuestions = append(incoming.SubQuestions,
		SubQuestion{ID: "sq_reader_1", Text: "A line the reader added"})
	if _, err := applyEdits(context.Background(), nil, prompts.Loader{}, stored, incoming); err == nil {
		t.Fatal("an added line was accepted with no model, so it would store no query")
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

func TestMoreLinesThanTheCapIsRefusedNamingTheCap(t *testing.T) {
	stored, incoming := editFixture()
	incoming.SubQuestions = nil
	model := &scriptModel{repeat: `{"queries":["a"],"rationale":"b"}`}
	for i := 0; i <= maxRegeneratedLines; i++ {
		incoming.SubQuestions = append(incoming.SubQuestions,
			SubQuestion{ID: "sq_reader_" + string(rune('a'+i)), Text: "A fresh line"})
	}

	_, err := applyEdits(context.Background(), model, prompts.Loader{}, stored, incoming)
	if err == nil {
		t.Fatal("more lines than the cap were accepted")
	}
	if !strings.Contains(err.Error(), "20") {
		t.Fatalf("the refusal does not name the cap: %v", err)
	}
	if model.calls != 0 {
		t.Fatalf("the model was called %d times before the cap refused", model.calls)
	}
}

func TestAddedLinesGetUniqueIDs(t *testing.T) {
	stored, incoming := editFixture()
	incoming.SubQuestions = append(incoming.SubQuestions,
		SubQuestion{ID: "sq_reader_1", Text: "One the reader added"},
		SubQuestion{ID: "sq_reader_2", Text: "Another the reader added"})
	model := &scriptModel{repeat: `{"queries":["a"],"rationale":"b"}`}

	got, err := applyEdits(context.Background(), model, prompts.Loader{}, stored, incoming)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	seen := map[string]bool{}
	for _, sub := range got.SubQuestions {
		if seen[sub.ID] {
			t.Fatalf("duplicate id %q", sub.ID)
		}
		seen[sub.ID] = true
	}
	if _, err := ValidateAgainst(got, []string{"literature-review"}, skills.ShippedRequirements()); err != nil {
		t.Fatalf("a plan with two added lines was refused: %v", err)
	}
}
