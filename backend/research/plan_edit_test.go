package research

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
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
		Model:       &scriptModel{repeat: `{"relations":[]}`},
		Loader:      prompts.Loader{},
		Store:       checkpoint,
		Methods:     &cat,
		MethodNames: []string{"compare-sources", "build-a-timeline", "literature-review"},
	}, job.ID
}

func TestAPlanEditIsStored(t *testing.T) {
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
	if calls := svc.Model.(*scriptModel).calls; calls != 0 {
		t.Fatalf("the model was called %d times for an edit that breaks a cap", calls)
	}
}

func TestAnEditWithAnUnknownPredicateDropsTheArrowAndStoresTheRest(t *testing.T) {
	checkpoint := &recordingCheckpoint{}
	svc, jobID := editService(t, twoPeriodPlan(), checkpoint)

	incoming := twoPeriodPlan()
	incoming.Relations = []Relation{
		{From: "p1", To: "p2", Relation: "causes", Why: "Extraction causes the later formulation."},
	}

	if _, err := svc.UpdatePlan(context.Background(), "owner", jobID, 1, incoming); err != nil {
		t.Fatalf("update: %v", err)
	}
	var written Plan
	if err := json.Unmarshal(checkpoint.written, &written); err != nil {
		t.Fatalf("the stored plan is not json: %v", err)
	}
	if len(written.Relations) != 0 {
		t.Fatalf("relations = %+v, want the invalid arrow dropped", written.Relations)
	}
}

func twoPeriodPlan() Plan {
	plan := samplePlan()
	plan.Method = "build-a-timeline"
	plan.Concepts = []Concept{
		{ID: "p1", Term: "period one", Kind: "period", Sense: "the first formulation", Gloss: "first"},
		{ID: "p2", Term: "period two", Kind: "period", Sense: "the second formulation", Gloss: "second"},
	}
	plan.Relations = nil
	return plan
}

func planService(answers ...string) *Service {
	cat, err := skills.Load(nil)
	if err != nil {
		panic(err)
	}
	return &Service{
		Model:       &scriptModel{texts: answers},
		Loader:      prompts.Loader{},
		Methods:     &cat,
		MethodNames: []string{"compare-sources", "build-a-timeline", "literature-review"},
	}
}

func editServiceWithModel(t *testing.T, stored Plan, checkpoint *recordingCheckpoint, m *scriptModel) (*Service, uuid.UUID) {
	t.Helper()
	svc, jobID := editService(t, stored, checkpoint)
	svc.Model = m
	return svc, jobID
}

func TestAPlanEditThatRedefinesAnIdeaAsksForNewArrows(t *testing.T) {
	checkpoint := &recordingCheckpoint{}
	m := &scriptModel{texts: []string{relationAnswer(t,
		Relation{From: "p1", To: "p2", Relation: "presupposes", Why: "The second period reads the first back."},
	)}}
	svc, jobID := editServiceWithModel(t, twoPeriodPlan(), checkpoint, m)

	incoming := twoPeriodPlan()
	incoming.Concepts[0].Sense = "the first formulation, as the reader now reads it"
	if _, err := svc.UpdatePlan(context.Background(), "owner", jobID, 1, incoming); err != nil {
		t.Fatalf("update: %v", err)
	}
	if m.calls == 0 {
		t.Fatal("an idea edit was stored without asking the model for new arrows")
	}
	var written Plan
	if err := json.Unmarshal(checkpoint.written, &written); err != nil {
		t.Fatal(err)
	}
	if len(written.Relations) != 1 || written.Relations[0].Relation != "presupposes" {
		t.Fatalf("relations = %+v, want the redrafted arrow", written.Relations)
	}
}

func TestAPlanEditIsRefusedWhenTheArrowsCannotBeRedrawn(t *testing.T) {
	checkpoint := &recordingCheckpoint{}
	stored := twoPeriodPlan()
	stored.Relations = []Relation{
		{From: "p1", To: "p2", Relation: "determines", Why: "The first period sets the second."},
	}
	svc, jobID := editServiceWithModel(t, stored, checkpoint, &scriptModel{})

	incoming := twoPeriodPlan()
	incoming.Relations = stored.Relations
	incoming.Concepts[0].Sense = "the first formulation, as the reader now reads it"
	_, err := svc.UpdatePlan(context.Background(), "owner", jobID, 1, incoming)
	if !errors.Is(err, ErrRelationsUnderived) {
		t.Fatalf("err = %v, want ErrRelationsUnderived: an edit whose arrows cannot be redrawn is refused", err)
	}
	if checkpoint.written != nil {
		t.Fatalf("a refused edit wrote %s", checkpoint.written)
	}
}

func TestAConceptTheReaderIntroducedIsMarkedAsTheirs(t *testing.T) {
	stored := twoPeriodPlan()
	incoming := twoPeriodPlan()
	incoming.Concepts = append(incoming.Concepts, Concept{
		ID: "c9", Term: "surplus", Kind: "concept",
		Sense: "what leaves the colony", Gloss: "what leaves",
	})

	out := markReaderAdditionsFromStored(stored, incoming)
	byID := map[string]Concept{}
	for _, concept := range out.Concepts {
		byID[concept.ID] = concept
	}
	if !byID["c9"].AddedByReader {
		t.Fatalf("a concept the reader introduced is not marked as theirs: %+v", out.Concepts)
	}
	if byID["p1"].AddedByReader {
		t.Fatal("a concept the planner drafted was marked as the reader's")
	}
}

func TestAConceptTheClientCallsItsOwnIsNotTrustedBecauseTheFlagScopesASearch(t *testing.T) {
	stored := twoPeriodPlan()
	incoming := twoPeriodPlan()
	incoming.Concepts[0].AddedByReader = true

	out := markReaderAdditionsFromStored(stored, incoming)
	if out.Concepts[0].AddedByReader {
		t.Fatal("the client's own flag was believed over the stored plan")
	}
}

func TestAPlanEditThatAddsAQuestionStoresItWithItsNewQueries(t *testing.T) {
	checkpoint := &recordingCheckpoint{}
	m := &scriptModel{texts: []string{`{"queries":["later reading"],"rationale":"Locates the later reading."}`}}
	stored := samplePlan()
	svc, jobID := editServiceWithModel(t, stored, checkpoint, m)

	incoming := samplePlan()
	incoming.SubQuestions = append(incoming.SubQuestions,
		SubQuestion{ID: "sq_reader_1", Text: "What did the later reading add?"})

	if _, err := svc.UpdatePlan(context.Background(), "owner", jobID, 1, incoming); err != nil {
		t.Fatalf("update: %v", err)
	}
	var written Plan
	if err := json.Unmarshal(checkpoint.written, &written); err != nil {
		t.Fatal(err)
	}
	last := written.SubQuestions[len(written.SubQuestions)-1]
	if last.ID != "sq_reader_1" {
		t.Fatalf("the added question was not stored in order: %+v", written.SubQuestions)
	}
	if len(last.Queries) != 1 || last.Queries[0] != "later reading" {
		t.Fatalf("the added question's queries = %v, want the generated set", last.Queries)
	}
	if last.Rationale == "" {
		t.Fatal("the added question was stored with no rationale, which the validator refuses")
	}
	if m.calls != 1 {
		t.Fatalf("model calls = %d, want one for the queries and none for the arrows", m.calls)
	}
	if !slices.Equal(written.Relations, stored.Relations) {
		t.Fatalf("relations = %+v, want the stored arrows untouched by a question edit", written.Relations)
	}
}

func TestAPlanEditThatRemovesAQuestionStoresTheRest(t *testing.T) {
	checkpoint := &recordingCheckpoint{}
	svc, jobID := editService(t, twoPeriodPlan(), checkpoint)

	incoming := twoPeriodPlan()
	incoming.SubQuestions = incoming.SubQuestions[:2]

	if _, err := svc.UpdatePlan(context.Background(), "owner", jobID, 1, incoming); err != nil {
		t.Fatalf("update: %v", err)
	}
	var written Plan
	if err := json.Unmarshal(checkpoint.written, &written); err != nil {
		t.Fatal(err)
	}
	if len(written.SubQuestions) != 2 {
		t.Fatalf("stored %d questions, want the two that remain", len(written.SubQuestions))
	}
	ids := []string{written.SubQuestions[0].ID, written.SubQuestions[1].ID}
	if !slices.Equal(ids, []string{"q1", "q2"}) {
		t.Fatalf("stored ids = %v", ids)
	}
}

func TestReorderingRelationsIsCarriedThrough(t *testing.T) {
	stored := twoPeriodPlan()
	stored.Relations = []Relation{
		{From: "p1", To: "p2", Relation: "determines", Why: "The first period sets the second."},
		{From: "p2", To: "p1", Relation: "presupposes", Why: "The second period reads the first back."},
	}
	incoming := twoPeriodPlan()
	incoming.Relations = []Relation{stored.Relations[1], stored.Relations[0]}

	out := markReaderAdditionsFromStored(stored, incoming)
	if len(out.Relations) != 2 || out.Relations[0].Relation != "presupposes" {
		t.Fatalf("the reader's relation order was lost: %+v", out.Relations)
	}
}

func TestAConceptTheReaderIntroducedSurvivesValidation(t *testing.T) {
	stored := twoPeriodPlan()
	incoming := twoPeriodPlan()
	incoming.Concepts = append(incoming.Concepts, Concept{
		ID: "w9", Term: "A Work The Reader Added", Kind: "work",
		Sense: "a work the reader added to this plan.",
	})

	plan, err := ValidateAgainst(markReaderAdditionsFromStored(stored, incoming),
		[]string{"build-a-timeline"}, skills.ShippedRequirements())
	if err != nil {
		t.Fatalf("a marked plan was refused: %v", err)
	}
	kept := false
	for _, concept := range plan.Concepts {
		if concept.ID == "w9" && concept.AddedByReader {
			kept = true
		}
	}
	if !kept {
		t.Fatalf("the reader's flag did not survive validation: %+v", plan.Concepts)
	}
}
