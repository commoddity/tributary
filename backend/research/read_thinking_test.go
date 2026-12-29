package research

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

func TestTheHarvestReadCallDisablesThinking(t *testing.T) {
	retriever := &fakeRetriever{hits: []search.Hit{
		{
			ChunkIDs: []int64{7}, DocumentID: 1, Title: "River Notes", Kind: "article",
			SourceName:  "Example Gazette",
			PublishedAt: timePtr(time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)),
			Passage:     "The river rises in spring and falls in autumn.",
		},
	}}
	fake := &scriptModel{texts: []string{
		`[7]`,
		`[{"chunk_id":7,"quote":"rises in spring","note":"the seasonal claim"}]`,
	}}
	deps := HarvestDeps{
		Retriever: retriever, Model: fake, Loader: prompts.Loader{}, Store: newEvidenceMem(),
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	}
	job := store.ResearchJob{ID: uuid.New(), Question: "when does the river rise"}
	if _, err := Harvest(context.Background(), job, samplePlan(), deps); err != nil {
		t.Fatalf("Harvest: %v", err)
	}
	if fake.thinkingOnCalls != 0 {
		t.Fatalf("%d harvest call(s) left thinking enabled: a provider that thinks spends thousands of reasoning tokens per read and misses the harvest wall time", fake.thinkingOnCalls)
	}
}
