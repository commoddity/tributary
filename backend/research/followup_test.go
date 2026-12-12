package research

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

// parentQuestion is the subject every follow-up in these tests continues. It has
// to share words with samplePlan, or the off-topic guard correctly refuses the
// plan and every follow-up test measures the guard instead of its own subject.
const parentQuestion = "How is the term introduced, and what later formulation revises it?"

// finishedParent seeds a completed job for a follow-up to continue.
func finishedParent(t *testing.T, mem *memStore, owner, method string) store.ResearchJob {
	t.Helper()
	job, err := mem.Create(context.Background(), owner, parentQuestion, method, uuid.Nil, nil, 0.25,
		time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	job.State = string(Done)
	mem.jobs[job.ID] = &job
	return job
}

// TestFollowUpSkipsTheCheckpoint is the contract research further needs: a follow-up
// plans and harvests in one request, with no plan turn in the thread, while a plain
// question still stops for review.
func TestFollowUpSkipsTheCheckpoint(t *testing.T) {
	mem := newMem()
	parent := finishedParent(t, mem, "owner", "literature-review")
	plan, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	writer := &fakeTurns{attached: true, conv: uuid.New()}
	svc := &Service{
		Engine:        engine(mem, nil),
		Model:         &scriptModel{repeat: string(plan)},
		MethodNames:   []string{"literature-review"},
		Conversations: writer,
	}
	view, err := svc.StartFollowUp(context.Background(), "owner", FollowUp{Parent: parent.ID, Question: "Widen this"})
	if err != nil {
		t.Fatal(err)
	}
	if view.State == string(AwaitingReview) {
		t.Fatalf("a follow-up stopped at the checkpoint: %s", view.State)
	}
	for _, turn := range writer.turns {
		if turn.Kind == store.MessageKindResearchPlan {
			t.Fatal("a follow-up wrote a plan turn nobody can act on")
		}
	}
	plain, err := svc.Start(context.Background(), "owner", nil, false, "A first question", "literature-review")
	if err != nil {
		t.Fatal(err)
	}
	if plain.State != string(AwaitingReview) {
		t.Fatalf("a first question skipped review: %s", plain.State)
	}
}

// TestFollowUpInheritsTheParentsMethod is the panel's cheapest promise: a
// continuation runs the method the report used unless the reader chose another.
func TestFollowUpInheritsTheParentsMethod(t *testing.T) {
	mem := newMem()
	parent := finishedParent(t, mem, "owner", "compare-sources")
	plan := samplePlan()
	plan.Method = "compare-sources"
	raw, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	svc := &Service{
		Engine:      engine(mem, nil),
		Model:       &scriptModel{texts: []string{string(raw)}},
		MethodNames: []string{"compare-sources", "literature-review"},
	}
	view, err := svc.StartFollowUp(context.Background(), "owner", FollowUp{Parent: parent.ID, Question: "Widen this"})
	if err != nil {
		t.Fatal(err)
	}
	if view.Method != "compare-sources" {
		t.Fatalf("method = %q, want the parent's", view.Method)
	}
	chosen := samplePlan()
	raw, err = json.Marshal(chosen)
	if err != nil {
		t.Fatal(err)
	}
	svc.Model = &scriptModel{texts: []string{string(raw)}}
	view, err = svc.StartFollowUp(context.Background(), "owner", FollowUp{Parent: parent.ID, Question: "Widen this", Method: "literature-review"})
	if err != nil {
		t.Fatal(err)
	}
	if view.Method != "literature-review" {
		t.Fatalf("method = %q, want the reader's choice", view.Method)
	}
}

// TestFollowUpMergesTheFocusWorksTheModelDropped is the guard against a follow-up
// answering a different question than the one the reader aimed: with no checkpoint,
// a work the planner silently omitted would never be noticed.
func TestFollowUpMergesTheFocusWorksTheModelDropped(t *testing.T) {
	mem := newMem()
	parent := finishedParent(t, mem, "owner", "literature-review")
	raw, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	svc := &Service{
		Engine:      engine(mem, nil),
		Model:       &scriptModel{repeat: string(raw)},
		MethodNames: []string{"literature-review"},
	}
	view, err := svc.StartFollowUp(context.Background(), "owner", FollowUp{
		Parent: parent.ID, Question: "Widen this", FocusWorks: []string{"A Work The Reader Pinned"},
	})
	if err != nil {
		t.Fatal(err)
	}
	var plan Plan
	if err := json.Unmarshal(view.Plan, &plan); err != nil {
		t.Fatal(err)
	}
	var found *Concept
	for i := range plan.Concepts {
		if plan.Concepts[i].Term == "A Work The Reader Pinned" {
			found = &plan.Concepts[i]
		}
	}
	if found == nil {
		t.Fatalf("the pinned work was dropped: %+v", plan.Concepts)
	}
	if !found.AddedByReader || found.Kind != "work" {
		t.Fatalf("the merged work = %+v, want a reader-added work", *found)
	}
	if err := Validate(plan, svc.MethodNames); err != nil {
		t.Fatalf("merged plan is invalid: %v", err)
	}
	view, err = svc.StartFollowUp(context.Background(), "owner", FollowUp{
		Parent: parent.ID, Question: "Widen this", FocusWorks: []string{plan.Concepts[0].Term},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(view.Plan, &plan); err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for _, concept := range plan.Concepts {
		seen[concept.Term]++
	}
	if seen[plan.Concepts[0].Term] > 1 {
		t.Fatalf("a title was duplicated: %+v", plan.Concepts)
	}
}

// TestFollowUpPlansFromTheReportItContinues covers the path that went wrong:
// the planner was given the bare question, so "these restrictions" resolved to
// nothing and the plan described a different field.
func TestFollowUpPlansFromTheReportItContinues(t *testing.T) {
	mem := newMem()
	parent := finishedParent(t, mem, "owner", "literature-review")
	raw, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	mdl := &scriptModel{repeat: string(raw), keepAllPrompts: true}
	svc := &Service{
		Engine:      engine(mem, nil),
		Model:       mdl,
		MethodNames: []string{"literature-review"},
	}
	if _, err := svc.StartFollowUp(context.Background(), "owner", FollowUp{
		Parent: parent.ID, Question: "What independent evidence refutes official security-necessity claims for each restriction?",
	}); err != nil {
		t.Fatal(err)
	}
	if len(mdl.allPrompts) == 0 {
		t.Fatal("the planner was never called")
	}
	if !strings.Contains(mdl.allPrompts[0], "This turn continues a finished report") {
		t.Fatalf("the planner did not receive the report it continues:\n%s", mdl.allPrompts[0])
	}
	if !strings.Contains(mdl.allPrompts[0], "later formulation") {
		t.Fatalf("the planner did not receive the parent's question:\n%s", mdl.allPrompts[0])
	}
}

func TestFollowUpRecordsTheWorksItCompares(t *testing.T) {
	mem := newMem()
	parent := finishedParent(t, mem, "owner", "literature-review")
	raw, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	writer := &fakeTurns{attached: true, conv: uuid.New()}
	svc := &Service{
		Engine:        engine(mem, nil),
		Model:         &scriptModel{repeat: string(raw)},
		MethodNames:   []string{"literature-review"},
		Conversations: writer,
	}
	works := []string{"A Cited Book", "A Cited Article"}
	if _, err := svc.StartFollowUp(context.Background(), "owner", FollowUp{
		Parent: parent.ID, Question: "Compare them", FocusWorks: works, FocusOnly: true,
	}); err != nil {
		t.Fatal(err)
	}
	if len(writer.userWorks) != len(works) {
		t.Fatalf("user turn works = %+v, want %+v", writer.userWorks, works)
	}
	for i := range works {
		if writer.userWorks[i] != works[i] {
			t.Fatalf("user turn works = %+v, want %+v", writer.userWorks, works)
		}
	}
}

// TestFollowUpRefusesAnUnfinishedOrForeignParent keeps the continuation honest: only
// a finished report can be continued, and only by its owner.
func TestFollowUpRefusesAnUnfinishedOrForeignParent(t *testing.T) {
	mem := newMem()
	parent := finishedParent(t, mem, "owner", "literature-review")
	svc := &Service{
		Engine:      engine(mem, nil),
		Model:       &scriptModel{texts: []string{"{}"}},
		MethodNames: []string{"literature-review"},
	}
	if _, err := svc.StartFollowUp(context.Background(), "someone-else", FollowUp{Parent: parent.ID, Question: "q"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another owner's parent = %v, want ErrNotFound", err)
	}
	job := mem.jobs[parent.ID]
	job.State = string(Harvesting)
	if _, err := svc.StartFollowUp(context.Background(), "owner", FollowUp{Parent: parent.ID, Question: "q"}); !errors.Is(err, ErrNotFollowable) {
		t.Fatalf("unfinished parent = %v, want ErrNotFollowable", err)
	}
}

// TestStartStoresAFocusWorklessFirstQuestion guards the default: a first question
// carries no focus works, so nothing is merged into its plan.
func TestStartStoresAFocusWorklessFirstQuestion(t *testing.T) {
	mem := newMem()
	raw, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	svc := &Service{
		Engine:      engine(mem, nil),
		Model:       &scriptModel{texts: []string{string(raw)}},
		Loader:      prompts.Loader{},
		MethodNames: []string{"literature-review"},
		Facets:      search.Facets{},
	}
	view, err := svc.Start(context.Background(), "owner", nil, false, "How did the term change?", "")
	if err != nil {
		t.Fatal(err)
	}
	job, err := svc.Engine.Backend.Get(context.Background(), view.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(job.FocusWorks) != 0 {
		t.Fatalf("a first question carried focus works: %v", job.FocusWorks)
	}
}

// TestFollowUpCreatesExactlyOneJob is the regression for an orphan planning row.
func TestFollowUpCreatesExactlyOneJob(t *testing.T) {
	mem := newMem()
	parent := finishedParent(t, mem, "owner", "literature-review")
	raw, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	svc := &Service{
		Engine:      engine(mem, nil),
		Model:       &scriptModel{repeat: string(raw)},
		MethodNames: []string{"literature-review"},
	}
	if _, err := svc.StartFollowUp(context.Background(), "owner", FollowUp{Parent: parent.ID, Question: "Widen this"}); err != nil {
		t.Fatal(err)
	}
	mem.mu.Lock()
	defer mem.mu.Unlock()
	var planning int
	for _, job := range mem.jobs {
		if job.State == string(Planning) {
			planning++
		}
	}
	if planning != 0 {
		t.Fatalf("%d job(s) left in planning; a follow-up must leave none behind", planning)
	}
	if len(mem.jobs) != 2 {
		t.Fatalf("jobs = %d, want the parent and one follow-up", len(mem.jobs))
	}
}
