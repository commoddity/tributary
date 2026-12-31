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

func joinedHit() search.Hit {
	first := "The first chunk opens with a claim about the river."
	second := "The second chunk says the floods began after the harvest failed."
	return search.Hit{
		ChunkIDs: []int64{2671, 2672}, DocumentID: 9, Title: "A Work",
		Passage: first + "\n\n" + second,
	}
}

func constituentTexts() map[int64]string {
	return map[int64]string{
		2671: "The first chunk opens with a claim about the river.",
		2672: "The second chunk says the floods began after the harvest failed.",
	}
}

func readHarvest(t *testing.T, answer string, d HarvestDeps) (int, int) {
	t.Helper()
	d.Model = &scriptModel{repeat: answer}
	job := store.ResearchJob{ID: uuid.MustParse("44444444-4444-4444-4444-444444444444"), Question: "what happened"}
	kept, dropped, _, err := readAndStore(context.Background(), d, "base", job,
		SubQuestion{ID: "sq1", Text: "what happened"}, "literature-review", nil,
		[]search.Hit{joinedHit()}, 1)
	if err != nil {
		t.Fatalf("readAndStore: %v", err)
	}
	return kept, dropped
}

func TestAJoinedHitStoresTheChunkThatHoldsTheQuote(t *testing.T) {
	mem := newEvidenceMem()
	const quote = "the floods began after the harvest failed"
	kept, dropped := readHarvest(t,
		`[{"chunk_id": 2671, "quote": "`+quote+`", "note": "it dates the flood"}]`,
		HarvestDeps{Loader: prompts.Loader{}, Store: mem, ChunkTexts: func(context.Context, []int64) (map[int64]string, error) {
			return constituentTexts(), nil
		}})
	if kept != 1 || dropped != 0 {
		t.Fatalf("kept = %d dropped = %d, want the quote kept", kept, dropped)
	}
	if len(mem.saved) != 1 {
		t.Fatalf("saved %d rows, want one", len(mem.saved))
	}
	row := mem.saved[0]
	if row.ChunkID != 2672 {
		t.Fatalf("stored chunk %d, want 2672 — the constituent that contains the quote", row.ChunkID)
	}
	if !strings.Contains(constituentTexts()[row.ChunkID], quote) {
		t.Fatal("the stored chunk's own text does not contain the stored quote")
	}
}

func TestAQuoteInNoConstituentIsDropped(t *testing.T) {
	mem := newEvidenceMem()
	kept, dropped := readHarvest(t,
		`[{"chunk_id": 2671, "quote": "a sentence in neither chunk at all", "note": "x"}]`,
		HarvestDeps{Loader: prompts.Loader{}, Store: mem, ChunkTexts: func(context.Context, []int64) (map[int64]string, error) {
			return constituentTexts(), nil
		}})
	if kept != 0 || dropped != 1 {
		t.Fatalf("kept = %d dropped = %d, want the quote dropped rather than attributed", kept, dropped)
	}
	if len(mem.saved) != 0 {
		t.Fatalf("saved %+v, want nothing: a quote in no constituent has no chunk", mem.saved)
	}
}

func TestTheReadPromptLabelsEveryConstituentChunk(t *testing.T) {
	hits := []search.Hit{joinedHit()}
	prompt := readPrompt("base", store.ResearchJob{Question: "q"}, SubQuestion{ID: "sq1", Text: "what happened"},
		"literature-review", nil, hits, "", constituentTexts())
	for _, id := range []string{"[chunk 2671]", "[chunk 2672]"} {
		if !strings.Contains(prompt, id) {
			t.Fatalf("the read prompt does not label %s, so a quote from that chunk has no id to cite:\n%s", id, prompt)
		}
	}
	if !strings.Contains(prompt, "the floods began after the harvest failed") {
		t.Fatal("the prompt does not carry the second constituent's text")
	}
}
