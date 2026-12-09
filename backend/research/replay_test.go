package research

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

// discardStore serves stored evidence and drops what the writer saves.
//
// A replay must not overwrite the report it is reproducing: the original is the baseline the
// replay is compared against, and a run that quietly replaced it would destroy the comparison
// it exists to make.
type discardStore struct {
	rows  []store.EvidenceRow
	saved int
}

func (d *discardStore) EvidenceRows(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	return d.rows, nil
}

func (d *discardStore) SaveReport(context.Context, uuid.UUID, int, report.Report, string, string) error {
	d.saved++
	return nil
}

func (d *discardStore) LatestReport(context.Context, uuid.UUID) (report.Report, error) {
	return report.Report{}, errors.New("discardStore keeps no reports")
}

// TestReplay_writesFromStoredEvidence checks a replay reproduces the write step from the plan
// and evidence a finished job already holds, with no search and no harvest.
//
// This is the only way to separate the two sources of drift. A normal run re-derives the plan
// and re-retrieves, so a changed score cannot say which stage moved. Freezing both leaves one
// variable: the writer.
func TestReplay_writesFromStoredEvidence(t *testing.T) {
	rows := []store.EvidenceRow{{
		ChunkID: 11, Title: "A Work", SourceName: "A Source", Kind: "book",
		Authors: []string{"An Author"}, SectionPath: []string{"Chapter 2"},
		Quote: "It named a relation.",
	}}
	mem := &discardStore{rows: rows}
	m := &requestModel{text: `{"summary":"It narrowed [11].","sections":[{"sub_question_id":"q1",` +
		`"title":"Early","paragraphs":["A relation [11]."],"evidence":[[11]]}],"synthesis":null,` +
		`"contradictions":[],"open_questions":[]}`}

	rep, err := Replay(context.Background(), ReplayInput{
		Job:  store.ResearchJob{ID: uuidMust(t), Question: "q", Method: "literature-review"},
		Plan: samplePlan(),
		Deps: WriteDeps{Model: m, Loader: prompts.Loader{}, Store: mem},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Sections) != 1 || len(rep.Sources) != 1 {
		t.Fatalf("replay produced %d sections, %d sources", len(rep.Sections), len(rep.Sources))
	}
	if mem.saved != 0 {
		t.Fatalf("the replay overwrote the stored report %d time(s)", mem.saved)
	}
}

// TestReplay_refusesAJobWithNoEvidence stops a replay of an empty job reporting a zero score as
// a finding. No evidence means the harvest produced nothing, which is a different question from
// whether the writer is stable.
func TestReplay_refusesAJobWithNoEvidence(t *testing.T) {
	if _, err := Replay(context.Background(), ReplayInput{
		Job:  store.ResearchJob{ID: uuidMust(t), Question: "q", Method: "literature-review"},
		Plan: samplePlan(),
		Deps: WriteDeps{Model: &requestModel{}, Loader: prompts.Loader{}, Store: &discardStore{}},
	}); err == nil {
		t.Fatal("a job with no evidence was replayed")
	}
}

// TestReplay_isDeterministicGivenTheSameModel is the property the harness exists to establish:
// with plan, evidence and sampling frozen, two replays are identical. If this cannot hold with a
// scripted model, a difference between real replays cannot be attributed to the writer.
func TestReplay_isDeterministicGivenTheSameModel(t *testing.T) {
	draft := `{"summary":"It narrowed [11].","sections":[{"sub_question_id":"q1","title":"Early",` +
		`"paragraphs":["A relation [11]."],"evidence":[[11]]}],"synthesis":null,` +
		`"contradictions":[],"open_questions":[]}`
	in := func() ReplayInput {
		return ReplayInput{
			Job:  store.ResearchJob{ID: uuidMust(t), Question: "q", Method: "literature-review"},
			Plan: samplePlan(),
			Deps: WriteDeps{
				Model:  &requestModel{text: draft},
				Loader: prompts.Loader{},
				Store: &discardStore{rows: []store.EvidenceRow{{
					ChunkID: 11, Title: "A Work", SourceName: "A Source", Quote: "It named a relation.",
				}}},
			},
		}
	}
	a, err := Replay(context.Background(), in())
	if err != nil {
		t.Fatal(err)
	}
	b, err := Replay(context.Background(), in())
	if err != nil {
		t.Fatal(err)
	}
	if a.Markdown() != b.Markdown() {
		t.Fatalf("two replays of identical input differ:\n%s\n---\n%s", a.Markdown(), b.Markdown())
	}
}

// unused keeps the model import meaningful if the scripted model is swapped for a fake.
var _ model.Model = (*requestModel)(nil)
