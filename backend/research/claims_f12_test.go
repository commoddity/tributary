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

type recordingReports struct {
	saved []report.Report
}

func (r *recordingReports) EvidenceRows(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	return []store.EvidenceRow{
		{ChunkID: 11, DocumentID: 1, Title: "A Study of Uneven Growth", SourceName: "Example Press", Quote: "It happened."},
	}, nil
}

func (r *recordingReports) SaveReport(_ context.Context, _ uuid.UUID, _ int, rep report.Report, _, _ string) error {
	r.saved = append(r.saved, rep)
	return nil
}

func (r *recordingReports) LatestReport(context.Context, uuid.UUID) (report.Report, error) {
	return report.Report{}, nil
}

func TestTheWriterIsNotSentThePlansWorksAsArgument(t *testing.T) {
	withWork := samplePlan()
	withWork.Concepts = append(withWork.Concepts, Concept{
		ID: "w1", Term: "A Study of Uneven Growth", Kind: "work",
	})
	block := skeletonBlock(withWork)
	if strings.Contains(block, "A Study of Uneven Growth") {
		t.Fatalf("a work reached the argument block, where it reads as something to argue about:\n%s", block)
	}
}
func TestARejectedShapeIsNotStored(t *testing.T) {
	wrong := `{"summary":"They differ [11].","sections":[
		{"sub_question_id":"q1","title":"What one says","paragraphs":["It argues this [11]."],"evidence":[[11]]}
	],"open_questions":[]}`
	model := &scriptModel{texts: []string{wrong, wrong}}
	model.repeat = wrong
	reports := &recordingReports{}
	job := store.ResearchJob{
		ID: uuid.New(), Owner: "owner", Question: "How do they compare?",
		Method: "compare-sources", State: string(Writing),
	}
	deps := WriteDeps{Model: model, Loader: prompts.Loader{}, Store: reports}
	if _, err := Write(context.Background(), job, comparisonPlan(), 1, deps); !errors.Is(err, ErrWrongShape) {
		t.Fatalf("err = %v, want ErrWrongShape", err)
	}
	if len(reports.saved) != 0 {
		t.Fatalf("a wrongly shaped report reached the store: %+v", reports.saved)
	}
}

func TestCoverageCountsATermInsideALongerWordBecauseAMissedGapIsWorseThanAWastedRound(t *testing.T) {
	rep := reportWithProse("Labouring and valueless things appear here.")
	if gaps := skeletonGaps(samplePlan(), rep); len(gaps) != 0 {
		t.Fatalf("a term inside a longer word was not counted: %+v", gaps)
	}
}
