//go:build integration

package research

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/skills"
)

type liveScopeRecorder struct {
	inner search.Retriever
	mu    sync.Mutex
	reqs  []search.SearchRequest
}

func (r *liveScopeRecorder) Search(ctx context.Context, req search.SearchRequest) (search.SearchResponse, error) {
	r.mu.Lock()
	r.reqs = append(r.reqs, req)
	r.mu.Unlock()
	return r.inner.Search(ctx, req)
}

func (r *liveScopeRecorder) Fetch(ctx context.Context, req search.FetchRequest) (search.FetchResult, error) {
	return r.inner.Fetch(ctx, req)
}

func (r *liveScopeRecorder) Expand(ctx context.Context, id int64) (reading.Unit, error) {
	return r.inner.Expand(ctx, id)
}

func (r *liveScopeRecorder) ExpandWhole(ctx context.Context, id int64) (reading.Unit, int, error) {
	return r.inner.ExpandWhole(ctx, id)
}

func (r *liveScopeRecorder) ListFacets(ctx context.Context) (search.Facets, error) {
	return r.inner.ListFacets(ctx)
}

func (r *liveScopeRecorder) scopes() [][]int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([][]int64, 0, len(r.reqs))
	for _, req := range r.reqs {
		out = append(out, req.DocumentIDs)
	}
	return out
}

func harvestService(st *store.Store, retriever search.Retriever, writer model.Model, cat *skills.Catalog) *Service {
	svc := scopedService(st, retriever, writer, cat)
	svc.Harvest = HarvestDeps{Retriever: retriever, Model: writer, Store: st, Config: DefaultHarvest()}
	return svc
}

func approvedJob(t *testing.T, st *store.Store, owner, question, method string, focusWorks []string, plan Plan) uuid.UUID {
	t.Helper()
	ctx := t.Context()
	t.Cleanup(func() { discardResearchOwner(context.Background(), st, owner) })
	job, err := st.CreateResearchJob(ctx, owner, question, method, uuid.Nil, focusWorks, 1, time.Now())
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	raw, err := marshalPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetPlanForTest(ctx, job.ID, raw); err != nil {
		t.Fatalf("set plan: %v", err)
	}
	if _, ok, err := st.ClaimResearchJobByID(ctx, job.ID, "seed", 30*time.Second); err != nil || !ok {
		t.Fatalf("seed claim ok=%v err=%v", ok, err)
	}
	if err := st.FinishResearchJob(ctx, "seed", job.ID, string(Planning), store.ResearchFinish{
		Next: string(AwaitingReview), Actor: "seed",
	}); err != nil {
		t.Fatalf("leave planning: %v", err)
	}
	if err := st.ApproveResearchJob(ctx, job.ID, owner); err != nil {
		t.Fatalf("approve: %v", err)
	}
	return job.ID
}

func TestASurveyNamingTwoHeldWorksStillSearchesTheLibrary(t *testing.T) {
	ctx := t.Context()
	st := openResearchDB(t)
	widenLimits(t, st)

	provider, inner := seedCorpus(t, st)
	const (
		first  = "Coastal Trade and Uneven Growth"
		second = "Collected Essays on Development"
	)
	seedTitledArticle(t, st, provider, first)
	seedTitledArticle(t, st, provider, second)

	cat, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	recorder := &liveScopeRecorder{inner: inner}
	svc := harvestService(st, recorder, &methodWriter{method: "literature-review"}, &cat)

	plan := planForMethod("literature-review")
	plan.Concepts = append(plan.Concepts,
		Concept{ID: "pw1", Term: first, Kind: "work"},
		Concept{ID: "pw2", Term: second, Kind: "work"},
	)
	id := approvedJob(t, st, "research-planner-pair-"+time.Now().Format("150405.000000000"),
		"How did the coast's trade work?", "literature-review", []string{first, second}, plan)

	stored, err := st.GetResearchJob(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	var written Plan
	if err := json.Unmarshal(stored.Plan, &written); err != nil {
		t.Fatal(err)
	}
	for _, c := range written.Concepts {
		if c.AddedByReader {
			t.Fatalf("%q was written as reader-added, so this test cannot describe a planner's own pair: %+v", c.Term, c)
		}
	}

	driveToDone(t, ctx, svc, st, id)

	scopes := recorder.scopes()
	if len(scopes) == 0 {
		t.Fatal("the harvest made no search at all")
	}
	corpusWide := 0
	for _, ids := range scopes {
		if len(ids) == 0 {
			corpusWide++
		}
	}
	if corpusWide == 0 {
		t.Fatalf("every search was confined (%v); the library was never reached", scopes)
	}
}

func TestAnAddedWorkIsSearchedBesideTheCorpusOnTheRealStore(t *testing.T) {
	ctx := t.Context()
	st := openResearchDB(t)
	widenLimits(t, st)

	provider, inner := seedCorpus(t, st)
	const added = "Collected Essays on Development"
	seedTitledArticle(t, st, provider, added)

	cat, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	recorder := &liveScopeRecorder{inner: inner}
	svc := harvestService(st, recorder, &methodWriter{method: "literature-review"}, &cat)

	plan := planForMethod("literature-review")
	plan.Concepts = append(plan.Concepts, Concept{
		ID: "rw1", Term: added, Kind: "work", AddedByReader: true,
	})
	id := approvedJob(t, st, "research-added-work-"+time.Now().Format("150405.000000000"),
		"How did the coast's trade work?", "literature-review", []string{added}, plan)
	driveToDone(t, ctx, svc, st, id)

	scopes := recorder.scopes()
	corpusWide, oneWork := 0, 0
	for _, ids := range scopes {
		switch len(ids) {
		case 0:
			corpusWide++
		case 1:
			oneWork++
		}
	}
	if corpusWide == 0 {
		t.Fatal("the corpus was never searched; the added work replaced it")
	}
	if oneWork == 0 {
		t.Fatalf("the added work never got its own search (%v)", scopes)
	}
}

func TestCompareSourcesConfinesOnTheRealStore(t *testing.T) {
	ctx := t.Context()
	st := openResearchDB(t)
	widenLimits(t, st)

	provider, inner := seedCorpus(t, st)
	const (
		first  = "Coastal Trade and Uneven Growth"
		second = "Collected Essays on Development"
	)
	seedTitledArticle(t, st, provider, first)
	seedTitledArticle(t, st, provider, second)

	cat, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	recorder := &liveScopeRecorder{inner: inner}
	svc := harvestService(st, recorder, &methodWriter{method: "compare-sources"}, &cat)

	plan := planForMethod("compare-sources")
	plan.Concepts = append(plan.Concepts,
		Concept{ID: "pw1", Term: first, Kind: "work"},
		Concept{ID: "pw2", Term: second, Kind: "work"},
	)
	id := approvedJob(t, st, "research-compare-confine-"+time.Now().Format("150405.000000000"),
		"How do these two differ?", "compare-sources", []string{first, second}, plan)
	driveToDone(t, ctx, svc, st, id)

	scopes := recorder.scopes()
	if len(scopes) == 0 {
		t.Fatal("the comparison made no search")
	}
	for _, ids := range scopes {
		if len(ids) == 0 {
			t.Fatalf("a comparison search left its two works for the whole corpus (%v)", scopes)
		}
	}
}
