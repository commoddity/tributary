package research

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

type countingRetriever struct {
	*fakeRetriever
	calls int
}

func (c *countingRetriever) Search(context.Context, search.SearchRequest) (search.SearchResponse, error) {
	c.calls++
	return search.SearchResponse{Hits: []search.Hit{{ChunkIDs: []int64{7}, Passage: "The river rises."}}}, nil
}

func TestASecondReviewPassSearchesItsOwnGaps(t *testing.T) {
	retriever := &countingRetriever{fakeRetriever: &fakeRetriever{}}
	mem := newEvidenceMem()
	deps := HarvestDeps{
		Retriever: retriever, Model: &scriptModel{repeat: `[]`}, Loader: prompts.Loader{}, Store: mem,
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	}
	first := store.ResearchJob{
		ID: uuid.MustParse("44444444-4444-4444-4444-444444444444"), Question: "q", ReviewRounds: 1,
	}
	if _, err := TargetedHarvest(context.Background(), first, samplePlan(), []string{"a gap", "another gap"}, deps); err != nil {
		t.Fatalf("first pass: %v", err)
	}
	afterFirst := retriever.calls
	if afterFirst == 0 {
		t.Fatal("the first review pass searched nothing")
	}

	second := first
	second.ReviewRounds = 2
	result, err := TargetedHarvest(context.Background(), second, samplePlan(), []string{"a later gap", "one more gap"}, deps)
	if err != nil {
		t.Fatalf("second pass: %v", err)
	}
	if retriever.calls == afterFirst {
		t.Fatalf("the second review pass made no search: its gap ids collided with the first pass's (%v)", mem.finished)
	}
	for _, id := range result.Unanswered {
		if !strings.HasPrefix(id, "gap-r2-") {
			t.Fatalf("the second pass reported an id from another pass as unanswered: %q", id)
		}
	}
	if _, ok := mem.finished["gap-r2-1"]; !ok {
		t.Fatalf("finished harvests = %v, want the second pass's own ids", mem.finished)
	}
	if _, ok := mem.finished["gap-r1-1"]; !ok {
		t.Fatalf("finished harvests = %v, want the first pass's ids kept", mem.finished)
	}
}

func TestGapIDsDifferBetweenReviewPasses(t *testing.T) {
	job := store.ResearchJob{ReviewRounds: 1}
	next := job
	next.ReviewRounds = 2
	for i := range 3 {
		if gapIDForReviewPass(job, i) == gapIDForReviewPass(next, i) {
			t.Fatalf("gap %d has one id across review passes: %q", i, gapIDForReviewPass(job, i))
		}
	}
}
