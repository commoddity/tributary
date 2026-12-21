package research

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

func comparisonPlan() Plan {
	plan := samplePlan()
	plan.Method = "compare-sources"
	plan.Concepts = []Concept{
		{ID: "c1", Term: "extraction", Kind: "concept", Sense: "what drains the surplus", Gloss: "drains surplus"},
		{ID: "w1", Term: "A Study of Uneven Growth", Kind: "work"},
		{ID: "w2", Term: "Economic Development", Kind: "work"},
	}
	plan.Relations = nil
	return plan
}

func shapeService(answers ...string) *Service {
	svc := planService(answers...)
	svc.Writer = WriteDeps{Model: svc.Model, Loader: prompts.Loader{}}
	return svc
}

func runWrite(t *testing.T, svc *Service, plan Plan) (report.Report, error) {
	t.Helper()
	job := store.ResearchJob{
		ID: uuid.New(), Owner: "owner", Question: "How do they compare?",
		Method: plan.Method, State: string(Writing),
	}
	deps := WriteDeps{Model: svc.Model, Loader: prompts.Loader{}, Store: discardingReports{}}
	return Write(context.Background(), job, plan, 1, deps)
}

func sectionIDs(rep report.Report) []string {
	out := make([]string, 0, len(rep.Sections))
	for _, section := range rep.Sections {
		out = append(out, section.ID)
	}
	return out
}

func TestAComparisonReportedPerWorkKeepsItsWorks(t *testing.T) {
	answer := `{"summary":"They differ [11].","sections":[
		{"work":"A Study of Uneven Growth","title":"One side","paragraphs":["It argues this [11]."],"evidence":[[11]]},
		{"work":"Economic Development","title":"The other side","paragraphs":["It argues that [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	rep, err := runWrite(t, shapeService(answer), comparisonPlan())
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	ids := sectionIDs(rep)
	if len(ids) != 2 || ids[0] != "A Study of Uneven Growth" || ids[1] != "Economic Development" {
		t.Fatalf("sections are not per work: %+v", ids)
	}
}

func TestAComparisonReportedPerSubQuestionIsRepairedOnceThenRejected(t *testing.T) {
	wrong := `{"summary":"They differ [11].","sections":[
		{"sub_question_id":"q1","title":"What one says","paragraphs":["It argues this [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	svc := shapeService(wrong, wrong)
	svc.Model.(*scriptModel).repeat = wrong

	if _, err := runWrite(t, svc, comparisonPlan()); !errors.Is(err, ErrWrongShape) {
		t.Fatalf("err = %v, want ErrWrongShape", err)
	}
	if calls := svc.Model.(*scriptModel).calls; calls != 2 {
		t.Fatalf("the writer was called %d times, want one draft and one repair", calls)
	}
}

func TestAComparisonRepairedOnTheSecondTryIsStored(t *testing.T) {
	wrong := `{"summary":"They differ [11].","sections":[
		{"sub_question_id":"q1","title":"What one says","paragraphs":["It argues this [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	right := `{"summary":"They differ [11].","sections":[
		{"work":"A Study of Uneven Growth","title":"One side","paragraphs":["It argues this [11]."],"evidence":[[11]]},
		{"work":"Economic Development","title":"The other side","paragraphs":["It argues that [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	rep, err := runWrite(t, shapeService(wrong, right), comparisonPlan())
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	if len(rep.Sections) != 2 {
		t.Fatalf("the repaired draft was not the one stored: %+v", sectionIDs(rep))
	}
}

func TestAPerWorkSectionWithNoEvidenceIsDroppedNotPrintedEmpty(t *testing.T) {
	answer := `{"summary":"They differ [11].","sections":[
		{"work":"A Study of Uneven Growth","title":"One side","paragraphs":["It argues this [11]."],"evidence":[[11]]},
		{"work":"Economic Development","title":"The other side","paragraphs":["Nothing here [999]."],"evidence":[[999]]}
	],"open_questions":[]}`
	rep, err := runWrite(t, shapeService(answer), comparisonPlan())
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	ids := sectionIDs(rep)
	if len(ids) != 1 || ids[0] != "A Study of Uneven Growth" {
		t.Fatalf("an unsourced work kept its section: %+v", ids)
	}
}

func TestAnActorConceptIsNotAComparisonWork(t *testing.T) {
	plan := comparisonPlan()
	plan.Concepts = []Concept{
		{ID: "w1", Term: "A Study of Uneven Growth", Kind: "work"},
		{ID: "w2", Term: "Economic Development", Kind: "work"},
		{ID: "a1", Term: "A. Writer", Kind: "actor"},
	}
	if got := compareWorks(plan); len(got) != 2 {
		t.Fatalf("compareWorks = %v, want only the two works", got)
	}
	for _, name := range compareWorks(plan) {
		if name == "A. Writer" {
			t.Fatalf("an actor concept was demanded as a comparison section: %v", compareWorks(plan))
		}
	}
}

func TestAComparisonScopeNamesOnlyItsWorks(t *testing.T) {
	plan := comparisonPlan()
	plan.Concepts = []Concept{
		{ID: "w1", Term: "A Study of Uneven Growth", Kind: "work"},
		{ID: "w2", Term: "Economic Development", Kind: "work"},
		{ID: "a1", Term: "A. Writer", Kind: "actor"},
	}
	scope := scopeOf(store.ResearchJob{Method: methodCompareSources}, plan)
	if scope == nil || len(scope.Works) != 2 {
		t.Fatalf("scope.Works = %v, want only the two works", scope)
	}
	for _, name := range scope.Works {
		if name == "A. Writer" {
			t.Fatalf("an actor concept was listed as a compared work: %v", scope.Works)
		}
	}
}

func TestAnActorAloneDoesNotMakeAWorkUnread(t *testing.T) {
	plan := comparisonPlan()
	plan.Concepts = []Concept{
		{ID: "w1", Term: "A Study of Uneven Growth", Kind: "work"},
		{ID: "w2", Term: "Economic Development", Kind: "work"},
		{ID: "a1", Term: "A. Writer", Kind: "actor"},
	}
	rows := []store.EvidenceRow{
		{DocumentID: 1, Title: "A Study of Uneven Growth"},
		{DocumentID: 2, Title: "Economic Development"},
	}
	skip, names := unreadByTitle(plan, rows)
	if len(skip) != 0 || len(names) != 0 {
		t.Fatalf("an actor concept was reported as an unread work: skip=%v names=%v", skip, names)
	}
}

func TestAWorkNamedByItsSourceBookCountsAsRead(t *testing.T) {
	plan := comparisonPlan()
	plan.Concepts = []Concept{
		{ID: "w1", Term: "A Study of Uneven Growth", Kind: "work"},
		{ID: "w2", Term: "The Selected Works of Example", Kind: "work"},
	}
	rows := []store.EvidenceRow{
		{DocumentID: 1, Title: "A Study of Uneven Growth", SourceName: "Press"},
		{DocumentID: 2, Title: "A Chapter Title", SourceName: "The Selected Works of Example"},
	}
	skip, names := unreadByTitle(plan, rows)
	if len(skip) != 0 || len(names) != 0 {
		t.Fatalf("a work whose source book is in evidence was called unread: skip=%v names=%v", skip, names)
	}
}
