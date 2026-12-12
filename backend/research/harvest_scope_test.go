package research

import (
	"context"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

type scopeRecorder struct {
	*fakeRetriever
	requests []search.SearchRequest
}

func (r *scopeRecorder) Search(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
	r.requests = append(r.requests, req)
	return search.SearchResponse{Hits: []search.Hit{}}, nil
}

func TestHarvestCarriesTheStoredScope(t *testing.T) {
	recorder := &scopeRecorder{fakeRetriever: &fakeRetriever{}}
	after := time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)
	before := time.Date(2020, 12, 31, 0, 0, 0, 0, time.UTC)
	job := store.ResearchJob{
		ID: uuidMust(t), Owner: "owner", Question: "q", State: string(Harvesting),
		Scope: store.JobScope{
			IncludeJournalism: false, Kinds: []string{"book"},
			PublishedAfter: &after, PublishedBefore: &before, RangeStated: true,
		},
	}
	plan := samplePlan()
	plan.SubQuestions = plan.SubQuestions[:2]
	deps := HarvestDeps{
		Retriever: recorder, Model: &scriptModel{texts: []string{`[]`, `[]`, `[]`, `[]`}},
		Loader: prompts.Loader{}, Store: newEvidenceMem(),
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1, WallTime: time.Minute},
	}
	if _, err := Harvest(context.Background(), job, plan, deps); err != nil {
		t.Fatalf("harvest: %v", err)
	}
	if len(recorder.requests) == 0 {
		t.Fatal("the harvest made no search, so the scope could not be checked")
	}
	for i, req := range recorder.requests {
		if !req.ExcludeNews {
			t.Fatalf("search %d did not carry the news filter", i)
		}
		if len(req.Kinds) != 1 || req.Kinds[0] != "book" {
			t.Fatalf("search %d kinds = %v, want [book]", i, req.Kinds)
		}
		if req.PublishedAfter == nil || !req.PublishedAfter.Equal(after) {
			t.Fatalf("search %d after = %v, want %v", i, req.PublishedAfter, after)
		}
		if req.PublishedBefore == nil || !req.PublishedBefore.Equal(before) {
			t.Fatalf("search %d before = %v, want %v", i, req.PublishedBefore, before)
		}
	}
}

func TestHarvestWithoutAScopeSearchesTheWholeLibrary(t *testing.T) {
	recorder := &scopeRecorder{fakeRetriever: &fakeRetriever{}}
	job := store.ResearchJob{
		ID: uuidMust(t), Owner: "owner", Question: "q", State: string(Harvesting),
		Scope: store.DefaultScope(),
	}
	plan := samplePlan()
	plan.SubQuestions = plan.SubQuestions[:1]
	deps := HarvestDeps{
		Retriever: recorder, Model: &scriptModel{texts: []string{`[]`, `[]`}},
		Loader: prompts.Loader{}, Store: newEvidenceMem(),
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1, WallTime: time.Minute},
	}
	if _, err := Harvest(context.Background(), job, plan, deps); err != nil {
		t.Fatalf("harvest: %v", err)
	}
	if len(recorder.requests) == 0 {
		t.Fatal("the harvest made no search")
	}
	for i, req := range recorder.requests {
		if req.ExcludeNews {
			t.Fatalf("search %d excluded news without being asked", i)
		}
		if len(req.Kinds) != 0 {
			t.Fatalf("search %d carried kinds %v, want none", i, req.Kinds)
		}
	}
}
