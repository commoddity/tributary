package research

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

func antiTerrorParent() *Continuation {
	return &Continuation{
		Question: "What happened to civil liberties in countries that adopted anti-terror laws originally written for a different conflict?",
		Summary:  "Transplanted counter-terror powers criminalised protest, journalism and association across Britain, Canada and India.",
		Works:    []string{"UN demands answers from UK on terror law abuse", "The War on Terror Turned Inward"},
	}
}

func sanctionsPlan() Plan {
	return Plan{
		Version: "v1",
		Method:  "literature-review",
		SubQuestions: []SubQuestion{
			{ID: "sq1", Text: "What evidence do the sources give that economic sanctions are justified by security necessity?", Queries: []string{"sanctions security necessity evidence", "economic sanctions justification"}, Rationale: "r"},
			{ID: "sq2", Text: "How do export controls on dual-use technology relate to stated security claims?", Queries: []string{"export controls dual-use security"}, Rationale: "r"},
			{ID: "sq3", Text: "What independent assessments exist of investment screening decisions?", Queries: []string{"investment screening review"}, Rationale: "r"},
		},
		Concepts: []Concept{
			{ID: "c1", Term: "economic sanctions", Kind: "concept", Gloss: "coercive pressure", Sense: "measures to force a change of policy"},
			{ID: "c2", Term: "export controls", Kind: "concept", Gloss: "technology denial", Sense: "restrictions on dual-use goods"},
		},
	}
}

func counterTerrorPlan() Plan {
	return Plan{
		Version: "v1",
		Method:  "literature-review",
		SubQuestions: []SubQuestion{
			{ID: "sq1", Text: "What independent evidence refutes official security-necessity claims for counter-terror restrictions on journalists and activists?", Queries: []string{"counter-terror powers journalists independent evidence", "UN rapporteur terror law misuse"}, Rationale: "r"},
			{ID: "sq2", Text: "Which courts and watchdogs tested the security justification for anti-terror detention and found it wanting?", Queries: []string{"terror legislation watchdog detention criticism"}, Rationale: "r"},
		},
		Concepts: []Concept{
			{ID: "c1", Term: "counter-terror powers", Kind: "concept", Gloss: "imported security law", Sense: "statutory powers justified by security necessity"},
			{ID: "c2", Term: "security necessity", Kind: "concept", Gloss: "the official claim", Sense: "the claim that a restriction is necessary"},
		},
	}
}

func TestAPlanAboutAnotherFieldIsNotAFollowUp(t *testing.T) {
	if keepsParentSubject(sanctionsPlan(), antiTerrorParent()) {
		t.Fatalf("a sanctions plan passed as a follow-up of an anti-terror report; shared %v", sharedQuestionWords(sanctionsPlan(), antiTerrorParent()))
	}
}

func TestAPlanThatStaysOnSubjectIsAFollowUp(t *testing.T) {
	if !keepsParentSubject(counterTerrorPlan(), antiTerrorParent()) {
		t.Fatalf("a counter-terror plan was refused; shared %v", sharedQuestionWords(counterTerrorPlan(), antiTerrorParent()))
	}
}

func TestAFirstQuestionIsNeverOffTopic(t *testing.T) {
	if !keepsParentSubject(sanctionsPlan(), nil) {
		t.Fatal("a first question was judged against a parent it does not have")
	}
	if err := parentSubjectDrift(sanctionsPlan(), nil); err != nil {
		t.Fatalf("a first question was refused: %v", err)
	}
}

func TestTheSummaryDoesNotCarryTheSubject(t *testing.T) {
	parent := &Continuation{
		Question: "What happened to civil liberties in countries that adopted anti-terror laws for another conflict?",
		Summary:  "Security necessity claims, evidence and restrictions on liberties across countries with anti-terror laws.",
	}
	drifted := Plan{Version: "v1", SubQuestions: []SubQuestion{{
		ID: "sq1", Text: "What evidence supports security necessity for restrictions on countries?", Queries: []string{"security necessity evidence restrictions"},
	}}}
	if keepsParentSubject(drifted, parent) {
		t.Fatalf("the summary carried the subject: %v", sharedQuestionWords(drifted, parent))
	}
}

func TestAGenericSharedWordIsNotASubject(t *testing.T) {
	parent := &Continuation{Question: "How did anti-terror detention change in the countries that adopted it?"}
	one := Plan{Version: "v1", SubQuestions: []SubQuestion{{
		ID: "sq1", Text: "Which countries export grain?", Queries: []string{"grain export countries"},
	}}}
	if keepsParentSubject(one, parent) {
		t.Fatalf("one generic shared word passed: %v", sharedQuestionWords(one, parent))
	}
}

func TestDraftPlanRetriesADriftedFollowUpOnceThenRefuses(t *testing.T) {
	drifted, err := json.Marshal(sanctionsPlan())
	if err != nil {
		t.Fatal(err)
	}
	fake := &scriptModel{texts: []string{string(drifted), string(drifted)}}
	_, err = DraftPlan(context.Background(), fake, prompts.Loader{}, search.Facets{},
		"Please address these open questions: - What independent evidence supports or refutes official security-necessity claims for each restriction?",
		"literature-review", []string{"literature-review"}, nil, antiTerrorParent())
	if !errors.Is(err, ErrPlanOffTopic) {
		t.Fatalf("err = %v, want ErrPlanOffTopic", err)
	}
	if fake.calls != 2 {
		t.Fatalf("calls = %d, want the original and one redraw", fake.calls)
	}
}

func TestDraftPlanAcceptsTheRedrawnPlan(t *testing.T) {
	drifted, err := json.Marshal(sanctionsPlan())
	if err != nil {
		t.Fatal(err)
	}
	fixed, err := json.Marshal(counterTerrorPlan())
	if err != nil {
		t.Fatal(err)
	}
	fake := &scriptModel{texts: []string{string(drifted), string(fixed)}}
	plan, err := DraftPlan(context.Background(), fake, prompts.Loader{}, search.Facets{},
		"Please address these open questions: - What independent evidence supports or refutes official security-necessity claims for each restriction?",
		"literature-review", []string{"literature-review"}, nil, antiTerrorParent())
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.SubQuestions) != 2 || plan.SubQuestions[0].ID != "sq1" {
		t.Fatalf("plan = %+v, want the redrawn one", plan)
	}
	if fake.calls != 2 {
		t.Fatalf("calls = %d, want 2", fake.calls)
	}
}

func TestTheRedrawInstructionNamesTheParentSubject(t *testing.T) {
	drift := parentSubjectDrift(sanctionsPlan(), antiTerrorParent())
	if drift == nil {
		t.Fatal("the drifted plan produced no instruction")
	}
	message := drift.Error()
	if !strings.Contains(message, "anti-terror laws") {
		t.Fatalf("the instruction did not name the parent's subject: %s", message)
	}
	if !strings.Contains(message, "keep every sub-question") {
		t.Fatalf("the instruction did not say what to do: %s", message)
	}
}
