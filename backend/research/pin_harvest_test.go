package research

import (
	"context"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

type pinRecorder struct {
	*fakeRetriever
	requests []search.SearchRequest
}

func (r *pinRecorder) Search(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
	r.requests = append(r.requests, req)
	return search.SearchResponse{Hits: []search.Hit{}}, nil
}

func TestAPinnedLineSearchesOnlyItsWorksWhileItsSiblingSearchesTheCorpus(t *testing.T) {
	recorder := &pinRecorder{fakeRetriever: &fakeRetriever{}}
	plan := samplePlan()
	plan.SubQuestions = plan.SubQuestions[:2]
	plan.SubQuestions[0].PinnedIDs = []int64{781}
	job := store.ResearchJob{ID: uuidMust(t), Owner: "owner", Question: "q", State: string(Harvesting),
		Scope: store.DefaultScope()}
	deps := HarvestDeps{
		Retriever: recorder, Model: &scriptModel{texts: []string{`[]`, `[]`, `[]`, `[]`}},
		Loader: prompts.Loader{}, Store: newEvidenceMem(),
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	}
	if _, err := Harvest(context.Background(), job, plan, deps); err != nil {
		t.Fatalf("harvest: %v", err)
	}
	pinned, plain := 0, 0
	for _, req := range recorder.requests {
		switch {
		case len(req.DocumentIDs) == 1 && req.DocumentIDs[0] == 781:
			pinned++
		case len(req.DocumentIDs) == 0:
			plain++
		default:
			t.Fatalf("a search carried ids %v, want either the pin or none", req.DocumentIDs)
		}
	}
	if pinned == 0 {
		t.Fatal("the pinned line never searched its work")
	}
	if plain == 0 {
		t.Fatal("the unpinned sibling was confined, so the pin leaked across lines")
	}
}
