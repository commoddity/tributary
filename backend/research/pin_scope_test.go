package research

import (
	"context"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
)

func TestAPinnedLineStillCarriesTheJobsKindsAndNewsFilter(t *testing.T) {
	recorder := &pinRecorder{fakeRetriever: &fakeRetriever{}}
	plan := samplePlan()
	plan.SubQuestions = plan.SubQuestions[:1]
	plan.SubQuestions[0].PinnedIDs = []int64{781}
	job := store.ResearchJob{ID: uuidMust(t), Owner: "owner", Question: "q", State: string(Harvesting),
		Scope: store.JobScope{IncludeJournalism: false, Kinds: []string{"book"}}}
	deps := HarvestDeps{
		Retriever: recorder, Model: &scriptModel{texts: []string{`[]`, `[]`}},
		Loader: prompts.Loader{}, Store: newEvidenceMem(),
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	}
	if _, err := Harvest(context.Background(), job, plan, deps); err != nil {
		t.Fatalf("harvest: %v", err)
	}
	confined := 0
	for _, req := range recorder.requests {
		if len(req.DocumentIDs) == 0 {
			continue
		}
		confined++
		if !req.ExcludeNews {
			t.Fatal("a pinned search widened the news filter")
		}
		if len(req.Kinds) != 1 || req.Kinds[0] != "book" {
			t.Fatalf("a pinned search carried kinds %v, want [book]", req.Kinds)
		}
	}
	if confined == 0 {
		t.Fatal("no search was confined to the pin, so the scope was not checked")
	}
}
