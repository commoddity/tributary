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

type replayReports struct{}

func (replayReports) EvidenceRows(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	return []store.EvidenceRow{{
		ChunkID: 11, DocumentID: 781, Title: "A Study of Uneven Growth",
		SourceName: "Press", Quote: "It happened.",
	}}, nil
}

func (replayReports) SaveReport(context.Context, uuid.UUID, int, report.Report, string, string) error {
	return nil
}

func (replayReports) LatestReport(context.Context, uuid.UUID) (report.Report, error) {
	return report.Report{}, nil
}

func TestAReplayWithNoScopeNamesTheWorkItHasNothingFrom(t *testing.T) {
	answer := `{"summary":"One side only [11].","sections":[
		{"work":"A Study of Uneven Growth","title":"One side","paragraphs":["It argues this [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	job := store.ResearchJob{
		ID: uuid.New(), Owner: "owner", Question: "How do they compare?",
		Method: methodCompareSources, State: string(Writing),
	}
	deps := WriteDeps{
		Model:  &scriptModel{texts: []string{answer}, repeat: answer},
		Loader: prompts.Loader{}, Store: replayReports{},
	}
	rep, err := Write(context.Background(), job, comparisonPlan(), 1, deps)
	if err != nil {
		t.Fatalf("a replay with no scope demanded a section it had no evidence for: %v", err)
	}
	named := strings.Join(rep.Unanswered, "; ")
	if !strings.Contains(named, "Economic Development") {
		t.Fatalf("the replay did not name the work it had nothing from: %v", rep.Unanswered)
	}
}

func TestATitleFallbackDoesNotExcuseASectionForAWorkWithEvidence(t *testing.T) {
	skip, names := unreadByTitle(comparisonPlan(), []store.EvidenceRow{
		{DocumentID: 1, Title: "A Study of Uneven Growth"},
		{DocumentID: 2, Title: "Economic Development"},
	})
	if len(skip) != 0 || len(names) != 0 {
		t.Fatalf("both works had evidence and one was still called unread: %v", names)
	}
}
