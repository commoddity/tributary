package research

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

type discardingReports struct{}

func (discardingReports) EvidenceRows(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	return []store.EvidenceRow{
		{ChunkID: 11, DocumentID: 1, Title: "A Study of Uneven Growth", SourceName: "Example Press", Quote: "It happened."},
	}, nil
}

func (discardingReports) SaveReport(context.Context, uuid.UUID, int, report.Report, string, string) error {
	return nil
}

func (discardingReports) LatestReport(context.Context, uuid.UUID) (report.Report, error) {
	return report.Report{}, nil
}

func writerPromptFor(t *testing.T, plan Plan, answer string) string {
	t.Helper()
	model := &scriptModel{texts: []string{answer}}
	job := store.ResearchJob{
		ID: uuid.New(), Owner: "owner", Question: "How did it change?",
		Method: "literature-review", State: string(Writing),
	}
	deps := WriteDeps{Model: model, Loader: prompts.Loader{}, Store: discardingReports{}}
	if _, err := Write(context.Background(), job, plan, 1, deps); err != nil {
		t.Fatalf("write: %v", err)
	}
	return model.last
}

func TestTheWriterIsSentThePlansSkeleton(t *testing.T) {
	prompt := writerPromptFor(t, samplePlan(), `{"summary":"","sections":[],"open_questions":[]}`)

	if !strings.Contains(prompt, "value") || !strings.Contains(prompt, "mature") {
		t.Fatalf("the writer was not sent the plan's concepts:\n%s", prompt)
	}
	if !strings.Contains(prompt, "presupposes") {
		t.Fatalf("the writer was not sent the plan's relations:\n%s", prompt)
	}
}

func TestAComparisonSendsTheWriterTheWorksItMustTitle(t *testing.T) {
	answer := `{"summary":"They differ [11].","sections":[
		{"work":"A Study of Uneven Growth","title":"One side","paragraphs":["It argues this [11]."],"evidence":[[11]]},
		{"work":"Economic Development","title":"The other side","paragraphs":["It argues that [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	prompt := writerPromptFor(t, comparisonPlan(), answer)

	for _, want := range []string{"by work", "`work`", "A Study of Uneven Growth", "Economic Development"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("the comparison prompt omitted %q:\n%s", want, prompt)
		}
	}
	if strings.Contains(prompt, "This timeline organises") {
		t.Fatalf("a comparison was told to title its sections by period:\n%s", prompt)
	}
}

func TestATimelineSendsTheWriterThePeriodsInOrder(t *testing.T) {
	answer := `{"summary":"It changed [11].","sections":[
		{"period":"before independence","title":"Earlier","paragraphs":["It started this way [11]."],"evidence":[[11]]},
		{"period":"after independence","title":"Later","paragraphs":["It settled this way [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	prompt := writerPromptFor(t, timelinePlanWithPeriods("before independence", "after independence"), answer)

	if !strings.Contains(prompt, "This timeline organises its sections by period, in this order") {
		t.Fatalf("the timeline prompt did not name its section key:\n%s", prompt)
	}
	before := strings.Index(prompt, "before independence")
	after := strings.Index(prompt, "after independence")
	if before < 0 || after < 0 || before > after {
		t.Fatalf("the periods were not sent in the plan's order:\n%s", prompt)
	}
}

func TestASurveyIsNotToldToTitleItsSectionsByAWork(t *testing.T) {
	answer := `{"summary":"","sections":[],"open_questions":[]}`
	prompt := writerPromptFor(t, samplePlan(), answer)

	if strings.Contains(prompt, "copied from this list") {
		t.Fatalf("a survey was given a section key it does not use:\n%s", prompt)
	}
}
