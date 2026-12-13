package research

import (
	"context"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

func TestAGeneratedQueryReachesTheHarvestPrompt(t *testing.T) {
	fake := &scriptModel{repeat: `[]`}
	deps := HarvestDeps{
		Retriever: &fakeRetriever{hits: []search.Hit{{ChunkIDs: []int64{7}, Passage: "The river rises.", Title: "River Notes"}}},
		Model:     fake, Loader: prompts.Loader{}, Store: newEvidenceMem(),
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	}
	plan := samplePlan()
	plan.SubQuestions = plan.SubQuestions[:1]
	plan.SubQuestions[0].Queries = []string{"the regenerated wording"}
	if _, err := Harvest(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q"}, plan, deps); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fake.last, "the regenerated wording") {
		t.Fatalf("the harvest prompt does not carry the plan's query:\n%s", fake.last)
	}
}
