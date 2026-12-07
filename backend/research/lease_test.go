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
)

// TestLeaseIsRenewedWhileAStepRuns is the regression for a harvest that looped
// forever: its search took longer than the lease, so the job was reclaimed and
// restarted before it could store anything.
func TestLeaseIsRenewedWhileAStepRuns(t *testing.T) {
	mem := newMem()
	started := make(chan struct{})
	eng := &Engine{
		Backend: mem, BudgetUSD: 1, Lease: 30 * time.Millisecond,
	}
	eng.Steps = map[State]Step{
		Planning: func(ctx context.Context, _ store.ResearchJob) (StepResult, error) {
			close(started)
			// Run well past the lease.
			time.Sleep(120 * time.Millisecond)
			return StepResult{Next: AwaitingReview}, nil
		},
	}
	job := mustCreate(t, eng, "q")
	done := make(chan error, 1)
	go func() {
		_, err := eng.RunJob(context.Background(), "w", job.ID)
		done <- err
	}()
	<-started
	if err := <-done; err != nil {
		t.Fatalf("step failed: %v", err)
	}
	if mem.renewals() == 0 {
		t.Fatal("the lease was never renewed during a step that outlived it")
	}
	mustState(t, mem, job.ID, AwaitingReview)
}

// TestLostLeaseStopsTheStep proves a cancelled job is not written to by the
// worker that was still running it.
func TestLostLeaseStopsTheStep(t *testing.T) {
	mem := newMem()
	running := make(chan struct{})
	eng := &Engine{Backend: mem, BudgetUSD: 1, Lease: 30 * time.Millisecond}
	eng.Steps = map[State]Step{
		Planning: func(ctx context.Context, job store.ResearchJob) (StepResult, error) {
			close(running)
			// Someone else cancels the job while this step is in flight.
			_ = mem.Cancel(ctx, job.ID, "person")
			<-ctx.Done()
			return StepResult{}, ctx.Err()
		},
	}
	job := mustCreate(t, eng, "q")
	done := make(chan error, 1)
	go func() {
		_, err := eng.RunJob(context.Background(), "w", job.ID)
		done <- err
	}()
	<-running
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("a step whose lease was lost reported success")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the step kept running after its lease was lost")
	}
	mustState(t, mem, job.ID, Cancelled)
}

func TestRevisePlanKeepsTheVersionAndAppliesTheChange(t *testing.T) {
	current := samplePlan()
	revised := samplePlan()
	revised.Method = "compare-sources"
	revised.SubQuestions = revised.SubQuestions[:2]
	revised.SubQuestions = append(revised.SubQuestions,
		SubQuestion{ID: "q4", Text: "What did the 1970s debt crisis change?", Queries: []string{"debt crisis"}, Rationale: "Adds the break the reader asked about."})
	fake := &scriptModel{repeat: mustJSON(t, revised)}
	out, err := RevisePlan(context.Background(), fake, prompts.Loader{}, current, "add a question about the debt crisis", []string{"literature-review", "compare-sources"})
	if err != nil {
		t.Fatal(err)
	}
	if out.Version != current.Version {
		t.Fatalf("version changed to %q", out.Version)
	}
	if !strings.Contains(fake.last, "debt crisis") {
		t.Fatal("the instruction did not reach the prompt")
	}
	if len(out.SubQuestions) != 3 {
		t.Fatalf("sub-questions = %d", len(out.SubQuestions))
	}
}

func TestDescribePlanChangeNamesWhatMoved(t *testing.T) {
	before := samplePlan()
	after := samplePlan()
	after.SubQuestions = []SubQuestion{
		{ID: "q1", Text: "How is the term introduced?", Queries: []string{"term introduction"}},
		{ID: "q2", Text: "What later formulation revises it?", Queries: []string{"later formulation"}},
		{ID: "q9", Text: "What did the debt crisis change?", Queries: []string{"debt crisis"}},
	}
	note := describePlanChange(before, after, "replace the disagreement question", false)
	if !strings.Contains(note, "replaced 1 question") {
		t.Fatalf("note = %q", note)
	}
	if !strings.Contains(note, "replace the disagreement question") {
		t.Fatalf("the reader's words are missing: %q", note)
	}
}

// TestEditPlanSwitchesTheMethodWithoutAskingTheModel is the trap the old
// "Change something" button fell into: an edit that reported success and left
// the page unchanged.
//
// A chosen method is a fact, not a suggestion, so the switch is applied by the
// server rather than described to the model.
func TestEditPlanSwitchesTheMethodWithoutAskingTheModel(t *testing.T) {
	repo := newPlanRepo(t, samplePlan())
	// The model ignores the method it was told, which is exactly what a
	// natural-language instruction produced.
	stale := samplePlan()
	stale.Method = "literature-review"
	svc := repo.service(&scriptModel{repeat: mustJSON(t, stale)})
	view, change, err := svc.EditPlan(context.Background(), "owner", repo.jobID, "", "compare-sources")
	if err != nil {
		t.Fatal(err)
	}
	if view.Method != "compare-sources" {
		t.Fatalf("method = %q, want the one the reader chose", view.Method)
	}
	var stored Plan
	if err := json.Unmarshal(view.Plan, &stored); err != nil {
		t.Fatal(err)
	}
	if stored.Method != "compare-sources" {
		t.Fatalf("stored plan method = %q", stored.Method)
	}
	if !strings.Contains(change, "compare-sources") {
		t.Fatalf("the change note does not say what happened: %q", change)
	}
}

// TestAMethodSwitchWritesTheJobColumn is the reported bug: the picker snapped
// back to the old method after a successful edit.
//
// The plan JSON said `build-a-timeline` while `research_jobs.method` still said
// `literature-review`, and the API reports the column. A switch therefore
// looked like it did nothing — the response carried the old method, and so did
// the next reload.
func TestAMethodSwitchWritesTheJobColumn(t *testing.T) {
	repo := newPlanRepo(t, samplePlan())
	svc := repo.service(&scriptModel{repeat: mustJSON(t, samplePlan())})
	if _, _, err := svc.EditPlan(context.Background(), "owner", repo.jobID, "", "compare-sources"); err != nil {
		t.Fatal(err)
	}
	job, err := repo.Get(context.Background(), repo.jobID)
	if err != nil {
		t.Fatal(err)
	}
	if job.Method != "compare-sources" {
		t.Fatalf("job method column = %q, want compare-sources", job.Method)
	}
}

// TestAMethodSwitchRewritesTheQuestionsInsteadOfRedrafting keeps the switch to
// one model call. A full re-draft was measured at 45 seconds and one failed
// outright with a plan that did not validate, which surfaced as a 500.
func TestAMethodSwitchRewritesTheQuestionsInsteadOfRedrafting(t *testing.T) {
	repo := newPlanRepo(t, samplePlan())
	m := &scriptModel{repeat: mustJSON(t, samplePlan())}
	svc := repo.service(m)
	if _, _, err := svc.EditPlan(context.Background(), "owner", repo.jobID, "", "compare-sources"); err != nil {
		t.Fatal(err)
	}
	// The revise prompt is what ran, so the instruction names the method and the
	// plan's concepts are offered for reuse rather than rebuilt from the question.
	if !strings.Contains(m.last, "compare-sources") {
		t.Fatalf("the method did not reach the model: %q", m.last)
	}
	if !strings.Contains(m.last, "Current plan") {
		t.Fatalf("the switch re-drafted from scratch instead of revising: %q", m.last)
	}
}

// TestEditPlanRejectsAnUnknownMethod keeps a hand-crafted request from storing a
// plan the planner itself would have been refused.
func TestEditPlanRejectsAnUnknownMethod(t *testing.T) {
	repo := newPlanRepo(t, samplePlan())
	svc := repo.service(&scriptModel{repeat: mustJSON(t, samplePlan())})
	if _, _, err := svc.EditPlan(context.Background(), "owner", repo.jobID, "", "astrology"); err == nil {
		t.Fatal("an unknown method was accepted")
	}
}

// planRepo is the in-memory job store, holding one plan awaiting review, plus the
// checkpoint write the service needs. It exists because the service reads the
// job, rewrites the plan and reads it back, and memStore has no plan column.
type planRepo struct {
	*memStore
	jobID uuid.UUID
	plan  Plan
}

func newPlanRepo(t *testing.T, plan Plan) *planRepo {
	t.Helper()
	mem := newMem()
	job := mustCreate(t, engine(mem, nil), "How did the term change?")
	raw, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	mem.jobs[job.ID].State = string(AwaitingReview)
	mem.jobs[job.ID].Plan = raw
	mem.jobs[job.ID].Method = plan.Method
	return &planRepo{memStore: mem, jobID: job.ID, plan: plan}
}

// jobRevision reads the current revision the way the service does, so a test
// starts from the number a reader would have been given.
func jobRevision(t *testing.T, r *planRepo) int {
	t.Helper()
	job, err := r.Get(context.Background(), r.jobID)
	if err != nil {
		t.Fatal(err)
	}
	return job.PlanRevision
}

func (r *planRepo) service(m *scriptModel) *Service {
	svc := &Service{
		Engine:      engine(r.memStore, nil),
		Model:       m,
		Loader:      prompts.Loader{},
		MethodNames: []string{"literature-review", "compare-sources"},
	}
	svc.Store = r
	return svc
}

func (r *planRepo) ListResearchJobs(context.Context, string, int) ([]store.ResearchSummary, error) {
	return nil, nil
}

func (r *planRepo) UpdateResearchPlan(
	_ context.Context, id uuid.UUID, expectedRevision int, plan []byte, method string,
) (store.ResearchJob, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	job, ok := r.jobs[id]
	if !ok {
		return store.ResearchJob{}, store.ErrResearchJobNotFound
	}
	if job.State != "awaiting_review" {
		return store.ResearchJob{}, store.ErrWrongState
	}
	if job.PlanRevision != expectedRevision {
		return store.ResearchJob{}, store.ErrStalePlan
	}
	job.Plan = plan
	job.PlanRevision++
	if method != "" {
		job.Method = method
	}
	return *job, nil
}

// TestAStaleRevisionCannotOverwriteANewerPlan is the guard working, which it was
// not before.
//
// The old check compared `plan->>'version'`, the plan *prompt's* metadata string.
// RevisePlan preserves it, so every editor of a job held the same value and the
// last write won — two readers editing the same checkpoint silently clobbered
// each other, and the SQL comment claiming otherwise was wrong.
func TestAStaleRevisionCannotOverwriteANewerPlan(t *testing.T) {
	repo := newPlanRepo(t, samplePlan())
	svc := repo.service(&scriptModel{repeat: mustJSON(t, samplePlan())})

	first := jobRevision(t, repo)
	// The first editor succeeds and moves the revision on.
	if _, err := svc.UpdatePlan(context.Background(), "owner", repo.jobID, first, samplePlan()); err != nil {
		t.Fatalf("first edit: %v", err)
	}
	if got := jobRevision(t, repo); got != first+1 {
		t.Fatalf("revision = %d, want %d", got, first+1)
	}
	// The second editor still holds the old number, and must be refused.
	if _, err := svc.UpdatePlan(context.Background(), "owner", repo.jobID, first, samplePlan()); !errors.Is(err, store.ErrStalePlan) {
		t.Fatalf("stale edit = %v, want ErrStalePlan", err)
	}
}
