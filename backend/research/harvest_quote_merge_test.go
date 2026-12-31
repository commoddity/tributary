package research

import (
	"context"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

func TestHarvestKeepsEveryDistinctQuoteFromOneChunk(t *testing.T) {
	passage := "The river rises in spring. A later sentence records that the river falls in autumn."
	retriever := &fakeRetriever{hits: []search.Hit{
		{ChunkIDs: []int64{7}, DocumentID: 1, Title: "River Notes", Kind: "article", SourceName: "Example Gazette", Passage: passage},
	}}
	fake := &scriptModel{texts: []string{
		`[7]`,
		`[{"chunk_id":7,"quote":"The river rises in spring.","note":"the spring claim"}]`,
		`[7]`,
		`[{"chunk_id":7,"quote":"the river falls in autumn.","note":"the autumn claim"}]`,
	}}
	mem := newEvidenceMem()
	sub := SubQuestion{
		ID: "q1", Text: "How does the river change?",
		Queries:   []string{"river spring", "river autumn"},
		Rationale: "Finds both seasonal claims in one passage.",
	}
	kept, _, err := harvestOne(context.Background(),
		store.ResearchJob{ID: uuidMust(t), Question: "q"}, samplePlan(), sub,
		"", nil, HarvestDeps{
			Retriever: retriever, Model: fake, Loader: prompts.Loader{}, Store: mem,
		}, HarvestConfig{MaxToolCalls: 2, Concurrency: 1})
	if err != nil {
		t.Fatal(err)
	}
	if kept < 1 {
		t.Fatalf("kept %d, want the chunk kept", kept)
	}
	if len(mem.saved) != 1 {
		t.Fatalf("saved %d evidence rows, want one merged row", len(mem.saved))
	}
	got := mem.saved[0].Quote
	if !strings.Contains(got, "rises in spring") || !strings.Contains(got, "falls in autumn") {
		t.Fatalf("stored quote = %q, want both harvest spans kept", got)
	}
}

func TestALaterNarrowerQuoteDoesNotEraseAnEarlierSpan(t *testing.T) {
	passage := "The river rises in spring. A later sentence records that the river falls in autumn."
	mem := newEvidenceMem()
	deps := HarvestDeps{Loader: prompts.Loader{}, Store: mem}
	job := store.ResearchJob{ID: uuidMust(t), Question: "q"}
	sub := SubQuestion{ID: "sq1", Text: "what happened"}
	hit := search.Hit{ChunkIDs: []int64{7}, DocumentID: 1, Title: "River Notes", Passage: passage}

	if _, _, _, err := readAndStore(context.Background(), withRead(deps, `[{"chunk_id":7,"quote":"The river rises in spring. A later sentence records that the river falls in autumn.","note":"both seasons"}]`),
		"base", job, sub, "literature-review", nil, []search.Hit{hit}, 1); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := readAndStore(context.Background(), withRead(deps, `[{"chunk_id":7,"quote":"The river rises in spring.","note":"spring only"}]`),
		"base", job, sub, "literature-review", nil, []search.Hit{hit}, 2); err != nil {
		t.Fatal(err)
	}
	if len(mem.saved) != 1 {
		t.Fatalf("saved %d rows, want one", len(mem.saved))
	}
	got := mem.saved[0].Quote
	if !strings.Contains(got, "falls in autumn") {
		t.Fatalf("stored quote = %q, want the earlier wider span kept", got)
	}
}

func withRead(d HarvestDeps, answer string) HarvestDeps {
	d.Model = &scriptModel{repeat: answer}
	return d
}
