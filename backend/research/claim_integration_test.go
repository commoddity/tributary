//go:build integration

package research

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/skills"
)

// TestUpdatePlanStaleVersion is the SQL guard behind the checkpoint: a caller
// that read one version cannot overwrite a plan written since.
func TestUpdatePlanStaleVersion(t *testing.T) {
	ctx := t.Context()
	st := openResearchDB(t)
	widenLimits(t, st)

	owner := "research-stale-" + time.Now().Format(time.RFC3339Nano)
	t.Cleanup(func() { discardResearchOwner(context.Background(), st, owner) })

	job, err := st.CreateResearchJob(ctx, owner, "q", "literature-review", uuid.Nil, nil, 0.1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	first := proofPlan()
	first.Version = "v1"
	raw, err := marshalPlan(first)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetPlanForTest(ctx, job.ID, raw); err != nil {
		t.Fatal(err)
	}
	if err := st.ApproveResearchJob(ctx, job.ID, owner); err != nil {
		t.Fatal(err)
	}
	// Approving moved it past awaiting_review, so an edit is the wrong state.
	if _, err := st.UpdateResearchPlan(ctx, job.ID, 1, raw, ""); err != store.ErrWrongState {
		t.Fatalf("edit after approve = %v, want ErrWrongState", err)
	}

	// Back in awaiting_review, an old version is stale and a matching one wins.
	second, err := st.CreateResearchJob(ctx, owner+"-b", "q", "literature-review", uuid.Nil, nil, 0.1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { discardResearchOwner(context.Background(), st, owner+"-b") })
	if err := st.SetPlanForTest(ctx, second.ID, raw); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := st.ClaimResearchJobByID(ctx, second.ID, "seed", 30*time.Second); err != nil || !ok {
		t.Fatalf("seed claim ok=%v err=%v", ok, err)
	}
	if err := st.FinishResearchJob(ctx, "seed", second.ID, string(Planning), store.ResearchFinish{
		Next: string(AwaitingReview), Actor: "seed",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.UpdateResearchPlan(ctx, second.ID, 99, raw, ""); err != store.ErrStalePlan {
		t.Fatalf("stale edit = %v, want ErrStalePlan", err)
	}
	if _, err := st.UpdateResearchPlan(ctx, second.ID, 1, raw, "compare-sources"); err != nil {
		t.Fatalf("matching edit: %v", err)
	}
	// The method column moved with the plan. The API reports this column, so a
	// plan switched to a different method that left it alone made the picker
	// snap back: the edit succeeded and the page showed the old method.
	revised, err := st.GetResearchJob(ctx, second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if revised.Method != "compare-sources" {
		t.Fatalf("job method = %q, want compare-sources", revised.Method)
	}
}

// TestHarvestWithoutEvidenceFails proves a job that kept nothing ends failed
// with a reason, rather than writing a report from an empty set.
func TestHarvestWithoutEvidenceFails(t *testing.T) {
	ctx := t.Context()
	st := openResearchDB(t)
	widenLimits(t, st)

	cat, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	owner := "research-empty-" + time.Now().Format(time.RFC3339Nano)
	t.Cleanup(func() { discardResearchOwner(context.Background(), st, owner) })

	mem := newEvidenceMem()
	svc := &Service{
		Engine: &Engine{
			Backend: StoreBackend{Store: st}, BudgetUSD: 1, Lease: 30 * time.Second,
		},
		Loader: prompts.Loader{}, Methods: &cat, MethodNames: []string{"literature-review"},
		// A retriever with no hits and a model that keeps nothing.
		Harvest: HarvestDeps{
			Retriever: &fakeRetriever{}, Model: &scriptModel{repeat: "[]"},
			Store: mem, Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
		},
	}
	svc.Steps()
	job, err := svc.Engine.Create(ctx, owner, "q", "literature-review")
	if err != nil {
		t.Fatal(err)
	}
	plan := proofPlan()
	raw, err := marshalPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetPlanForTest(ctx, job.ID, raw); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := st.ClaimResearchJobByID(ctx, job.ID, "seed", 30*time.Second); err != nil || !ok {
		t.Fatalf("seed claim ok=%v err=%v", ok, err)
	}
	if err := st.FinishResearchJob(ctx, "seed", job.ID, string(Planning), store.ResearchFinish{
		Next: string(AwaitingReview), Actor: "seed",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.ApproveResearchJob(ctx, job.ID, owner); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Engine.RunJob(ctx, "proof", job.ID); err != nil {
		t.Fatalf("harvest step: %v", err)
	}
	got, err := st.GetResearchJob(ctx, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != string(Failed) || got.Error != "no_evidence" {
		t.Fatalf("state %s error %q, want failed with no_evidence", got.State, got.Error)
	}
}

// TestMethodReachesHarvestPrompt proves the method body and glossary reach the
// sub-agent, so a passage is read in its declared sense.
func TestMethodReachesHarvestPrompt(t *testing.T) {
	cat, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	method, err := cat.Get("literature-review")
	if err != nil {
		t.Fatal(err)
	}
	model := &scriptModel{repeat: "[]"}
	// The retriever returns one hit, so the harvest runs both stages. The prompt
	// record keeps every prompt the model saw, because the method must reach
	// stage two: that is the turn where the passage is actually read.
	model.keepAllPrompts = true
	_, err = Harvest(context.Background(), store.ResearchJob{ID: uuid4(t), Question: "q"}, proofPlan(), HarvestDeps{
		Retriever: &fakeRetriever{hits: []search.Hit{{ChunkIDs: []int64{7}, Passage: "The river rises in spring.", Title: "River Notes"}}},
		Model:     model, Loader: prompts.Loader{}, Store: newEvidenceMem(),
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
		Method: func(string) (string, map[string]string) { return method.Body, method.Glossary },
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(model.allPrompts) < 2 {
		t.Fatalf("only %d model calls, want a shortlist and a read", len(model.allPrompts))
	}
	for i, prompt := range model.allPrompts {
		if !containsText(prompt, method.Body) {
			t.Fatalf("call %d is missing the method body", i+1)
		}
		if !containsText(prompt, "source") {
			t.Fatalf("call %d is missing the glossary", i+1)
		}
	}
}

var _ = search.Facets{}

// discardResearchOwner removes a test's jobs and, just as importantly, the usage
// reservations they created.
//
// A reservation is released when a job settles, so a test that deletes the job
// row directly leaves its reservation behind forever. The reservation is counted
// against the monthly cap for as long as it exists, so a few integration runs
// filled a $20 cap with subjects nobody had spent anything against, and every
// later run that widened the cap then failed with "limit reached: cap" in a test
// that had nothing to do with usage. Deleting both is what makes a test run
// idempotent.
func discardResearchOwner(ctx context.Context, st *store.Store, owner string) {
	_, _ = st.ExecForTest(ctx, "DELETE FROM usage_reservations WHERE subject = $1", owner)
	_, _ = st.ExecForTest(ctx, "DELETE FROM usage_events WHERE subject = $1", owner)
	_, _ = st.ExecForTest(ctx, "DELETE FROM research_jobs WHERE owner_subject = $1", owner)
}

func marshalPlan(plan Plan) ([]byte, error) { return json.Marshal(plan) }

func containsText(haystack, needle string) bool {
	return needle != "" && len(haystack) >= len(needle) && strings.Contains(haystack, needle)
}

func uuid4(t *testing.T) uuid.UUID {
	t.Helper()
	return uuid.MustParse("55555555-5555-5555-5555-555555555555")
}

// TestAReaderAddedWorkSurvivesTheStore is the round trip the checkpoint depends
// on: the client marks a work `added_by_reader`, the plan is written, and reading
// it back still says so.
//
// It failed twice for different reasons. The hand-written Concept unmarshaller did
// not list the field, so the server dropped it on decode — the flag never reached
// the database. And the API container serving the browser was older than the field,
// so even a correct plan came back without it. This test pins the first; the second
// is a rebuild, which is why a stored plan written before the field existed cannot
// be repaired by inference: a work's origin is a fact about how it got there, and
// guessing it would be worse than the label being wrong.
func TestAReaderAddedWorkSurvivesTheStore(t *testing.T) {
	ctx := t.Context()
	st := openResearchDB(t)
	widenLimits(t, st)

	owner := "plan-origin-" + time.Now().Format(time.RFC3339Nano)
	t.Cleanup(func() { discardResearchOwner(context.Background(), st, owner) })

	job, err := st.CreateResearchJob(ctx, owner, "q", "literature-review", uuid.Nil, nil, 0.1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	added := proofPlan()
	added.Concepts = []Concept{
		{ID: "c1", Term: "How Europe Underdeveloped Africa", Kind: "work", Gloss: "the book", Sense: "the object of study"},
		{ID: "c2", Term: "Collected Essays", Kind: "work", Gloss: "essays", Sense: "a work the reader added", AddedByReader: true},
	}
	raw, err := marshalPlan(added)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetPlanForTest(ctx, job.ID, raw); err != nil {
		t.Fatal(err)
	}

	// Read it back through the same decode the service uses.
	stored, err := st.GetResearchJob(ctx, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	var plan Plan
	if err := json.Unmarshal(stored.Plan, &plan); err != nil {
		t.Fatal(err)
	}
	if len(plan.Concepts) != 2 {
		t.Fatalf("concepts = %+v", plan.Concepts)
	}
	if plan.Concepts[0].AddedByReader {
		t.Fatalf("a planner-chosen work is marked reader-added: %+v", plan.Concepts[0])
	}
	if !plan.Concepts[1].AddedByReader {
		t.Fatalf("a reader-added work lost its origin on the round trip: %+v", plan.Concepts[1])
	}
}
