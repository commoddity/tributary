package research

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
)

type expandRetriever struct {
	fakeRetriever
	units map[int64]string
	err   error
}

func (r *expandRetriever) Search(ctx context.Context, req search.SearchRequest) (search.SearchResponse, error) {
	return r.fakeRetriever.Search(ctx, req)
}

func (r *expandRetriever) Expand(_ context.Context, chunkID int64) (reading.Unit, error) {
	if r.err != nil {
		return reading.Unit{}, r.err
	}
	if text, ok := r.units[chunkID]; ok {
		return reading.Unit{ChunkID: chunkID, Text: text}, nil
	}
	return reading.Unit{}, errors.New("not used")
}

func TestHarvestExpandsTheParentSection(t *testing.T) {
	const chunkText = "The river rises in spring."
	const parentOnly = "A parent-only sentence says the flood follows the thaw."
	retriever := &expandRetriever{
		fakeRetriever: fakeRetriever{hits: []search.Hit{
			{ChunkIDs: []int64{7}, DocumentID: 1, Title: "River Notes", Passage: chunkText},
		}},
		units: map[int64]string{7: chunkText + " " + parentOnly},
	}
	model := &scriptModel{texts: []string{
		`[7]`,
		`[{"chunk_id":7,"quote":"the flood follows the thaw","note":"it is in the parent section"}]`,
	}, keepAllPrompts: true}
	mem := newEvidenceMem()
	result, err := Harvest(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q"}, samplePlan(), HarvestDeps{
		Retriever: retriever, Model: model, Loader: prompts.Loader{}, Store: mem,
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	})
	if err != nil {
		t.Fatalf("Harvest: %v", err)
	}
	if result.Evidence != 1 {
		t.Fatalf("evidence = %d, want the parent-only quote kept", result.Evidence)
	}
	if !promptContains(model.allPrompts, parentOnly) {
		t.Fatalf("the read prompt never showed the parent sentence:\n%s", strings.Join(model.allPrompts, "\n---\n"))
	}
}

func TestHarvestFallsBackToChunkWhenExpandFails(t *testing.T) {
	const chunkText = "The river rises in spring."
	retriever := &expandRetriever{
		fakeRetriever: fakeRetriever{hits: []search.Hit{
			{ChunkIDs: []int64{7}, DocumentID: 1, Title: "River Notes", Passage: chunkText},
		}},
		err: errors.New("expand unavailable"),
	}
	model := &scriptModel{texts: []string{
		`[7]`,
		`[{"chunk_id":7,"quote":"rises in spring","note":"seasonal"}]`,
	}, keepAllPrompts: true}
	mem := newEvidenceMem()
	result, err := Harvest(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q"}, samplePlan(), HarvestDeps{
		Retriever: retriever, Model: model, Loader: prompts.Loader{}, Store: mem,
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	})
	if err != nil {
		t.Fatalf("Harvest: %v", err)
	}
	if result.Evidence != 1 {
		t.Fatalf("evidence = %d, want the chunk quote kept after fallback", result.Evidence)
	}
	if !promptContains(model.allPrompts, chunkText) {
		t.Fatal("the read prompt dropped the chunk text when Expand failed")
	}
}

func TestHarvestRecordsExpandedCharsInTrace(t *testing.T) {
	const chunkText = "The river rises in spring."
	const parentOnly = "A parent-only sentence says the flood follows the thaw."
	retriever := &expandRetriever{
		fakeRetriever: fakeRetriever{hits: []search.Hit{
			{ChunkIDs: []int64{7}, DocumentID: 1, Title: "River Notes", Passage: chunkText},
		}},
		units: map[int64]string{7: chunkText + " " + parentOnly},
	}
	model := &scriptModel{texts: []string{
		`[7]`,
		`[{"chunk_id":7,"quote":"rises in spring","note":"seasonal"}]`,
	}}
	sink, trace := newTraceSink()
	_, err := Harvest(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q"}, oneQuestionPlan(), HarvestDeps{
		Retriever: retriever, Model: model, Loader: prompts.Loader{}, Store: newEvidenceMem(),
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1}, Trace: trace,
	})
	if err != nil {
		t.Fatalf("Harvest: %v", err)
	}
	rec, ok := sink.first("read")
	if !ok {
		t.Fatalf("no read trace recorded: %v", sink.kinds())
	}
	payload := tracePayloadOf(t, rec)
	got, ok := payload["expanded_chars"].(float64)
	if !ok || int(got) != len(chunkText)+1+len(parentOnly) {
		t.Fatalf("expanded_chars = %v, want %d", payload["expanded_chars"], len(chunkText)+1+len(parentOnly))
	}
	if tokens, ok := payload["expanded_tokens"].(float64); !ok || tokens <= 0 {
		t.Fatalf("expanded_tokens = %v, want a positive count", payload["expanded_tokens"])
	}
}

func promptContains(prompts []string, want string) bool {
	for _, p := range prompts {
		if strings.Contains(p, want) {
			return true
		}
	}
	return false
}
