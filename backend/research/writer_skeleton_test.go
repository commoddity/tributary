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

func TestTheWriterIsSentThePlansConceptsAndArrows(t *testing.T) {
	prompt := writerPromptFor(t, samplePlan(), `{"summary":"","sections":[],"open_questions":[]}`)

	if !strings.Contains(prompt, "value") || !strings.Contains(prompt, "mature") {
		t.Fatalf("the writer was not sent the plan's concepts:\n%s", prompt)
	}
	if !strings.Contains(prompt, "presupposes") {
		t.Fatalf("the writer was not sent the plan's relations:\n%s", prompt)
	}
}
