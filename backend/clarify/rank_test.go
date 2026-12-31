package clarify

import (
	"context"
	"testing"

	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/search"
)

func cubaSources() ([]report.Source, map[int64]string) {
	sentences := map[int64]string{
		1: "The wheat harvest was reorganised each spring.",
		2: "A tariff schedule was revised for the season.",
		3: "Sugar production in Cuban agriculture rose through the decade.",
		4: "Cuban agriculture depended on a single export crop.",
		5: "A census recorded the province's population.",
		6: "Cuban agriculture was reorganised by a land reform.",
		7: "A rail network linked the interior to the port.",
		8: "Cuban agriculture reached a new high in the same years.",
	}
	texts := make(map[int64]string, len(sentences))
	sources := make([]report.Source, 0, len(sentences))
	for id := int64(1); id <= 8; id++ {
		texts[id] = sentences[id] + " " + bodyOfWords(900)
		sources = append(sources, report.Source{ChunkID: id, DocumentID: 3, Title: "A Work"})
	}
	return sources, texts
}

func rankedEngine(t *testing.T, texts map[int64]string, budget reading.Budget) *Engine {
	t.Helper()
	fake := &search.FakeRetriever{
		SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{}}, nil
		},
	}
	eng := NewEngine(fake, nil, nil, 12)
	eng.Budget = budget
	eng.ForceUnit = SelectionUnitChunk
	eng.ChunkTexts = func(context.Context, []int64) (map[int64]string, error) {
		return texts, nil
	}
	return eng
}

func TestClarifyRanksCitedChunksByQuestionTerms(t *testing.T) {
	sources, texts := cubaSources()
	eng := rankedEngine(t, texts, reading.Budget{Tokens: 6_000})

	got, err := eng.Gather(t.Context(), "what did Cuban agriculture produce", sources, []int64{3})
	if err != nil {
		t.Fatalf("Gather: %v", err)
	}
	want := []int64{3, 4, 6, 8}
	if ids := chunkIDsOf(got.Passages); !sameIDs(ids, want) {
		t.Fatalf("supplied %v, want the four chunks the question names %v", ids, want)
	}
	if got.Selection.Omitted == 0 {
		t.Fatalf("selection = %+v, want the chunks over the budget counted as omitted", got.Selection)
	}
}

func TestClarifyFallsBackToCitationOrderOnAVagueQuestion(t *testing.T) {
	sources, texts := cubaSources()
	eng := rankedEngine(t, texts, reading.Budget{Tokens: 6_000})

	got, err := eng.Gather(t.Context(), "more detail please", sources, []int64{3})
	if err != nil {
		t.Fatalf("Gather: %v", err)
	}
	want := []int64{1, 2, 3, 4}
	if ids := chunkIDsOf(got.Passages); !sameIDs(ids, want) {
		t.Fatalf("supplied %v, want the first cited chunks in citation order %v", ids, want)
	}
}

func TestRankCitedKeepsCitationOrderOnATie(t *testing.T) {
	cited := []report.Source{{ChunkID: 9, Title: "Second"}, {ChunkID: 4, Title: "First"}}
	texts := map[int64]string{9: "the same words here", 4: "the same words here"}
	got := rankCited("nothing overlaps", cited, texts)
	if ids := []int64{got[0].ChunkID, got[1].ChunkID}; !sameIDs(ids, []int64{9, 4}) {
		t.Fatalf("order = %v, want the citation order untouched", ids)
	}
}

func chunkIDsOf(passages []Passage) []int64 {
	out := make([]int64, 0, len(passages))
	for _, p := range passages {
		out = append(out, p.Unit.ChunkID)
	}
	return out
}

func sameIDs(got, want []int64) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
