package research

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/skills"
)

type recordingCheckpoint struct {
	written []byte
}

func (r *recordingCheckpoint) ListResearchJobs(context.Context, string, int) ([]store.ResearchSummary, error) {
	return nil, nil
}

func (r *recordingCheckpoint) UpdateResearchPlan(_ context.Context, _ uuid.UUID, _ int, plan []byte, _ string) (store.ResearchJob, error) {
	r.written = plan
	return store.ResearchJob{}, nil
}

func editService(t *testing.T, stored Plan, checkpoint *recordingCheckpoint) (*Service, uuid.UUID) {
	t.Helper()
	mem := newMem()
	job, err := mem.Create(context.Background(), "owner", "How did it change?", "build-a-timeline",
		uuid.Nil, nil, 1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(stored)
	if err != nil {
		t.Fatal(err)
	}
	mem.jobs[job.ID].Plan = raw
	mem.jobs[job.ID].PlanRevision = 1
	cat, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &Service{
		Engine:      engine(mem, nil),
		Loader:      prompts.Loader{},
		Store:       checkpoint,
		Methods:     &cat,
		MethodNames: []string{"compare-sources", "build-a-timeline", "literature-review"},
	}, job.ID
}

func TestASkeletonEditIsStored(t *testing.T) {
	checkpoint := &recordingCheckpoint{}
	svc, jobID := editService(t, twoPeriodPlan(), checkpoint)

	incoming := twoPeriodPlan()
	incoming.Concepts = append(incoming.Concepts, Concept{
		ID: "c9", Term: "surplus", Kind: "concept",
		Sense: "what leaves the colony", Gloss: "what leaves",
	})

	if _, err := svc.UpdatePlan(context.Background(), "owner", jobID, 1, incoming); err != nil {
		t.Fatalf("update: %v", err)
	}
	var written Plan
	if err := json.Unmarshal(checkpoint.written, &written); err != nil {
		t.Fatalf("the stored plan is not json: %v", err)
	}
	found := false
	for _, concept := range written.Concepts {
		if concept.ID == "c9" {
			found = true
			if !concept.AddedByReader {
				t.Fatalf("the stored concept is not marked as the reader's: %+v", concept)
			}
		}
	}
	if !found {
		t.Fatalf("the reader's concept was not stored: %+v", written.Concepts)
	}
}

func TestAnEditThatBreaksACapIsRefusedAndNothingIsWritten(t *testing.T) {
	checkpoint := &recordingCheckpoint{}
	svc, jobID := editService(t, twoPeriodPlan(), checkpoint)

	incoming := twoPeriodPlan()
	for i := range 30 {
		incoming.Concepts = append(incoming.Concepts, Concept{
			ID: "x" + string(rune('a'+i)), Term: "idea " + string(rune('a'+i)), Kind: "concept",
			Sense: "a sense", Gloss: "a gloss",
		})
	}

	_, err := svc.UpdatePlan(context.Background(), "owner", jobID, 1, incoming)
	if !errors.Is(err, ErrPlanInvalid) {
		t.Fatalf("err = %v, want ErrPlanInvalid", err)
	}
	if checkpoint.written != nil {
		t.Fatalf("a refused edit wrote %s", checkpoint.written)
	}
}

func TestAnEditWithAnUnknownPredicateIsRefusedAndNothingIsWritten(t *testing.T) {
	checkpoint := &recordingCheckpoint{}
	svc, jobID := editService(t, twoPeriodPlan(), checkpoint)

	incoming := twoPeriodPlan()
	incoming.Relations = []Relation{
		{From: "p1", To: "p2", Relation: "causes", Why: "Extraction causes the later formulation."},
	}

	_, err := svc.UpdatePlan(context.Background(), "owner", jobID, 1, incoming)
	if !errors.Is(err, ErrPlanInvalid) {
		t.Fatalf("err = %v, want ErrPlanInvalid", err)
	}
	if checkpoint.written != nil {
		t.Fatalf("a refused edit wrote %s", checkpoint.written)
	}
}
