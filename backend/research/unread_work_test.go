package research

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

type oneWorkReports struct {
	documentID int64
	title      string
}

func (o oneWorkReports) EvidenceRows(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	return []store.EvidenceRow{{
		ChunkID: 11, DocumentID: o.documentID, Title: o.title,
		SourceName: "Example Press", Quote: "It happened.",
	}}, nil
}

func (oneWorkReports) SaveReport(context.Context, uuid.UUID, int, report.Report, string, string) error {
	return nil
}

func (oneWorkReports) LatestReport(context.Context, uuid.UUID) (report.Report, error) {
	return report.Report{}, nil
}

func twoWorkScope() *SubQuestionScope {
	return &SubQuestionScope{
		Titles:      []string{"A Study of Uneven Growth", "Economic Development"},
		DocumentIDs: []int64{781, 1438}, OnlyNamedWorks: true,
	}
}

func writeOneWorkOnly(t *testing.T, answer string) (report.Report, error) {
	t.Helper()
	job := store.ResearchJob{
		ID: uuid.New(), Owner: "owner", Question: "How do they compare?",
		Method: methodCompareSources, State: string(Writing),
	}
	deps := WriteDeps{
		Model:  &scriptModel{texts: []string{answer}, repeat: answer},
		Loader: prompts.Loader{},
		Store:  oneWorkReports{documentID: 781, title: "A Study of Uneven Growth"},
		Scope:  twoWorkScope(),
	}
	return Write(context.Background(), job, comparisonPlan(), 1, deps)
}

func TestAWorkNoPassageCameFromIsNamedRatherThanDemanded(t *testing.T) {
	answer := `{"summary":"One side only [11].","sections":[
		{"work":"A Study of Uneven Growth","title":"One side","paragraphs":["It argues this [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	rep, err := writeOneWorkOnly(t, answer)
	if err != nil {
		t.Fatalf("a work the harvest never reached failed the report: %v", err)
	}
	named := strings.Join(rep.Unanswered, "; ")
	if !strings.Contains(named, "Economic Development") {
		t.Fatalf("the report does not name the work it could not read: %v", rep.Unanswered)
	}
	if strings.Contains(named, "A Study of Uneven Growth") {
		t.Fatalf("the report named a work it did read as unread: %v", rep.Unanswered)
	}
	if !strings.Contains(rep.Markdown(), "did not yield a usable passage") {
		t.Fatalf("the unread work never reached the reader:\n%s", rep.Markdown())
	}
}

func TestAWorkWithEvidenceAndNoSectionIsStillRejected(t *testing.T) {
	answer := `{"summary":"One side only [11].","sections":[
		{"sub_question_id":"q1","title":"What one says","paragraphs":["It argues this [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	job := store.ResearchJob{
		ID: uuid.New(), Owner: "owner", Question: "How do they compare?",
		Method: methodCompareSources, State: string(Writing),
	}
	deps := WriteDeps{
		Model:  &scriptModel{texts: []string{answer}, repeat: answer},
		Loader: prompts.Loader{},
		Store:  evidenceFromBoth{},
		Scope:  twoWorkScope(),
	}
	_, err := Write(context.Background(), job, comparisonPlan(), 1, deps)
	if !errors.Is(err, ErrWrongShape) {
		t.Fatalf("err = %v, want ErrWrongShape for a work that was read and never given a section", err)
	}
}

type evidenceFromBoth struct{}

func (evidenceFromBoth) EvidenceRows(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	return []store.EvidenceRow{
		{ChunkID: 11, DocumentID: 781, Title: "A Study of Uneven Growth", SourceName: "Press", Quote: "It happened."},
		{ChunkID: 12, DocumentID: 1438, Title: "Economic Development", SourceName: "Press", Quote: "It happened too."},
	}, nil
}

func (evidenceFromBoth) SaveReport(context.Context, uuid.UUID, int, report.Report, string, string) error {
	return nil
}

func (evidenceFromBoth) LatestReport(context.Context, uuid.UUID) (report.Report, error) {
	return report.Report{}, nil
}

func TestTheWriterIsToldWhichWorkHasNoEvidence(t *testing.T) {
	answer := `{"summary":"One side only [11].","sections":[
		{"work":"A Study of Uneven Growth","title":"One side","paragraphs":["It argues this [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	model := &scriptModel{texts: []string{answer}}
	job := store.ResearchJob{
		ID: uuid.New(), Owner: "owner", Question: "How do they compare?",
		Method: methodCompareSources, State: string(Writing),
	}
	deps := WriteDeps{
		Model: model, Loader: prompts.Loader{},
		Store: oneWorkReports{documentID: 781, title: "A Study of Uneven Growth"},
		Scope: twoWorkScope(),
	}
	if _, err := Write(context.Background(), job, comparisonPlan(), 1, deps); err != nil {
		t.Fatalf("write: %v", err)
	}
	if !strings.Contains(model.last, "Economic Development (the evidence holds no passage from this one") {
		t.Fatalf("the writer was not told which work it has nothing from:\n%s", model.last)
	}
}

func TestAWorkTheScopeCouldNotResolveIsNamedRatherThanDemanded(t *testing.T) {
	plan := comparisonPlan()
	plan.Concepts = append(plan.Concepts, Concept{ID: "w3", Term: "Toward the African Revolution", Kind: "work"})
	answer := `{"summary":"One side only [11].","sections":[
		{"work":"A Study of Uneven Growth","title":"One side","paragraphs":["It argues this [11]."],"evidence":[[11]]},
		{"work":"Economic Development","title":"The other side","paragraphs":["It argues that [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	job := store.ResearchJob{
		ID: uuid.New(), Owner: "owner", Question: "How do they compare?",
		Method: methodCompareSources, State: string(Writing),
	}
	deps := WriteDeps{
		Model:  &scriptModel{texts: []string{answer}, repeat: answer},
		Loader: prompts.Loader{},
		Store:  evidenceFromBoth{},
		Scope: &SubQuestionScope{
			Titles:      []string{"A Study of Uneven Growth", "Economic Development"},
			DocumentIDs: []int64{781, 1438}, OnlyNamedWorks: true,
		},
	}
	rep, err := Write(context.Background(), job, plan, 1, deps)
	if err != nil {
		t.Fatalf("an unresolvable planned work failed the report: %v", err)
	}
	named := strings.Join(rep.Unanswered, "; ")
	if !strings.Contains(named, "Toward the African Revolution") {
		t.Fatalf("the report did not name the work the scope could not resolve: %v", rep.Unanswered)
	}
}
