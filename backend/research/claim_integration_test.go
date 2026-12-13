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
	if _, err := st.UpdateResearchPlan(ctx, job.ID, 1, raw, ""); err != store.ErrWrongState {
		t.Fatalf("edit after approve = %v, want ErrWrongState", err)
	}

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
		Harvest: HarvestDeps{
			Retriever: &fakeRetriever{}, Model: &scriptModel{repeat: "[]"},
			Store: mem, Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
		},
	}
	svc.Steps()
	job, err := svc.Engine.Create(ctx, owner, "q", "literature-review", nil)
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
	model.keepAllPrompts = true
	_, err = Harvest(context.Background(), store.ResearchJob{ID: uuid4(t), Question: "q"}, proofPlan(), HarvestDeps{
		Retriever: &fakeRetriever{hits: []search.Hit{{ChunkIDs: []int64{7}, Passage: "The river rises in spring.", Title: "River Notes"}}},
		Model:     model, Loader: prompts.Loader{}, Store: newEvidenceMem(),
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
		Method: func(string) skills.Sections {
			return skills.Sections{Harvest: method.Body, Glossary: method.Glossary}
		},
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
