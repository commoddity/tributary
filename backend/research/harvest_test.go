package research

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
)

func TestHarvestKeepsOnlyQuotedEvidence(t *testing.T) {
	retriever := &fakeRetriever{hits: []search.Hit{
		{ChunkIDs: []int64{7}, DocumentID: 1, Title: "River Notes", Kind: "article", SourceName: "Example Gazette", PublishedAt: timePtr(time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)), Passage: "The river rises in spring and falls in autumn."},
		{ChunkIDs: []int64{8}, DocumentID: 2, Title: "Other", Kind: "article", SourceName: "Example Gazette", Passage: "Unrelated."},
	}}
	fake := &scriptModel{texts: []string{
		`[7, 8]`,
		`[{"chunk_id":7,"quote":"rises in spring","note":"the seasonal claim"},{"chunk_id":999,"quote":"not real"},{"chunk_id":7,"quote":"a paraphrase that is not there"}]`,
	}}
	mem := newEvidenceMem()
	deps := HarvestDeps{
		Retriever: retriever, Model: fake, Loader: prompts.Loader{}, Store: mem,
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	}
	plan := samplePlan()
	job := store.ResearchJob{ID: uuidMust(t), Question: "q"}
	result, err := Harvest(context.Background(), job, plan, deps)
	if err != nil {
		t.Fatal(err)
	}
	if len(mem.saved) != 1 {
		t.Fatalf("saved %d evidence rows", len(mem.saved))
	}
	if result.Evidence != 1 {
		t.Fatalf("result evidence = %d", result.Evidence)
	}
	if mem.saved[0].ChunkID != 7 || !strings.Contains(mem.saved[0].Quote, "rises") {
		t.Fatalf("saved %+v", mem.saved[0])
	}
	if mem.dropped == 0 {
		t.Fatal("nothing was dropped")
	}
	if len(mem.finished) != 3 {
		t.Fatalf("finished %d sub-questions", len(mem.finished))
	}
	if len(result.Answered) == 0 {
		t.Fatalf("no sub-question recorded as answered: %+v", result)
	}
}

func TestHarvestSkipsFinishedSubQuestions(t *testing.T) {
	retriever := &fakeRetriever{hits: []search.Hit{{ChunkIDs: []int64{7}, Passage: "The river rises."}}}
	mem := newEvidenceMem()
	mem.finished = map[string]string{"q1": "", "q2": ""}
	fake := &scriptModel{texts: []string{"[]", "[]"}}
	_, err := Harvest(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q"}, samplePlan(), HarvestDeps{
		Retriever: retriever, Model: fake, Loader: prompts.Loader{}, Store: mem,
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if retriever.calls != 1 {
		t.Fatalf("searched %d times, want only the unfinished sub-question", retriever.calls)
	}
}

func TestHarvestStopsAtTheToolCallCap(t *testing.T) {
	retriever := &fakeRetriever{hits: []search.Hit{{ChunkIDs: []int64{7}, Passage: "The river rises."}}}
	fake := &scriptModel{repeat: "[]"}
	mem := newEvidenceMem()
	_, err := Harvest(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q"}, samplePlan(), HarvestDeps{
		Retriever: retriever, Model: fake, Loader: prompts.Loader{}, Store: mem,
		Config: HarvestConfig{MaxToolCalls: 2, Concurrency: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if retriever.calls != 6 {
		t.Fatalf("searches %d, want 6", retriever.calls)
	}
}

func TestQuoteInNormalises(t *testing.T) {
	if !quoteIn("the LIV-ing word", "the living word") {
		t.Fatal("hyphen fold failed")
	}
	if quoteIn("   ", "anything") {
		t.Fatal("an empty quote was accepted")
	}
	if quoteIn("absent words", "the river rises") {
		t.Fatal("a paraphrase was accepted")
	}
}

type fakeRetriever struct {
	hits  []search.Hit
	calls int
}

func (f *fakeRetriever) Search(context.Context, search.SearchRequest) (search.SearchResponse, error) {
	f.calls++
	return search.SearchResponse{Hits: f.hits}, nil
}
func (f *fakeRetriever) Fetch(context.Context, search.FetchRequest) (search.FetchResult, error) {
	return search.FetchResult{}, errors.New("not used")
}
func (f *fakeRetriever) Expand(context.Context, int64) (reading.Unit, error) {
	return reading.Unit{}, errors.New("not used")
}
func (f *fakeRetriever) ExpandWhole(context.Context, int64) (reading.Unit, int, error) {
	return reading.Unit{}, 0, errors.New("not used")
}
func (f *fakeRetriever) ListFacets(context.Context) (search.Facets, error) {
	return search.Facets{}, nil
}

type evidenceMem struct {
	saved     []store.Evidence
	finished  map[string]string
	signature map[string]string
	dropped   int
}

func newEvidenceMem() *evidenceMem {
	return &evidenceMem{finished: map[string]string{}, signature: map[string]string{}}
}

func (m *evidenceMem) SaveEvidence(_ context.Context, _ uuid.UUID, e store.Evidence) error {
	for i, row := range m.saved {
		if row.SubQuestion == e.SubQuestion && row.ChunkID == e.ChunkID {
			m.saved[i] = e
			return nil
		}
	}
	m.saved = append(m.saved, e)
	return nil
}
func (m *evidenceMem) FinishHarvest(_ context.Context, _ uuid.UUID, sub, signature string, _, dropped int) error {
	m.finished[sub] = signature
	m.dropped += dropped
	return nil
}
func (m *evidenceMem) FinishedHarvests(context.Context, uuid.UUID) (map[string]string, error) {
	return m.finished, nil
}
func (m *evidenceMem) CountEvidence(context.Context, uuid.UUID) (int, error) {
	return len(m.saved), nil
}
func (m *evidenceMem) ListEvidence(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	out := make([]store.EvidenceRow, len(m.saved))
	for i, e := range m.saved {
		out[i] = store.EvidenceRow(e)
	}
	return out, nil
}

func uuidMust(t *testing.T) uuid.UUID {
	t.Helper()
	id, err := uuid.Parse("44444444-4444-4444-4444-444444444444")
	if err != nil {
		t.Fatal(err)
	}
	return id
}

var _ = model.RoleUtility

// TestQueryForTurnVariesASingleQueryPlan is the waste that made coverage low: a
// plan with one query per sub-question had every turn search that same query, so
// five of six turns re-read one result set and the budget bought nothing.
func TestQueryForTurnVariesASingleQueryPlan(t *testing.T) {
	sub := SubQuestion{
		ID: "q1", Text: "What does Rodney mean by underdevelopment?",
		Queries: []string{"Rodney underdevelopment definition"},
	}
	seen := map[string]bool{}
	for call := range 4 {
		q := queryForTurn(sub, call)
		if strings.TrimSpace(q) == "" {
			t.Fatalf("turn %d produced an empty query", call)
		}
		if seen[q] {
			t.Fatalf("turn %d repeated the query %q", call, q)
		}
		seen[q] = true
	}
	if got := queryForTurn(sub, 0); got != "Rodney underdevelopment definition" {
		t.Fatalf("first turn = %q, want the planner's query", got)
	}
}

// TestQueryForTurnUsesThePlanQueriesWhenPresent keeps the planner in charge when
// it did its job: an explicit second query is better than a derived one.
func TestQueryForTurnUsesThePlanQueriesWhenPresent(t *testing.T) {
	sub := SubQuestion{
		ID: "q1", Text: "How does it argue?",
		Queries: []string{"first query", "second query"},
	}
	if got := queryForTurn(sub, 1); got != "second query" {
		t.Fatalf("second turn = %q", got)
	}
}

// TestKeywordsDropsQuestionScaffolding covers the derived query: a passage says
// "underdevelopment is", not "what does Rodney mean by".
func TestKeywordsDropsQuestionScaffolding(t *testing.T) {
	got := keywords("What does Rodney mean by underdevelopment, and how is it produced?")
	for _, unwanted := range []string{"what", "does", "the", "how"} {
		if strings.Contains(" "+got+" ", " "+unwanted+" ") {
			t.Fatalf("keywords kept %q: %q", unwanted, got)
		}
	}
	if !strings.Contains(got, "underdevelopment") || !strings.Contains(got, "rodney") {
		t.Fatalf("keywords dropped a content word: %q", got)
	}
	if strings.TrimSpace(keywords("what is it")) == "" {
		t.Fatal("keywords returned empty")
	}
}

func timePtr(t time.Time) *time.Time { return &t }

func TestTruncateAtSentenceEndsOnAFullSentence(t *testing.T) {
	body := "One sentence ends here. Another sentence keeps going past the cap and must not be cut."
	got := truncateAtSentence(body, 45)
	if got != "One sentence ends here." {
		t.Fatalf("want the sentence ending before the cap, got %q", got)
	}
}

func TestTruncateAtSentenceHardCapsWhenNoSentenceBoundaryExists(t *testing.T) {
	body := strings.Repeat("word ", 100)
	got := truncateAtSentence(body, 20)
	if len([]rune(got)) != 20 {
		t.Fatalf("want a hard cap of 20 runes, got %d (%q)", len([]rune(got)), got)
	}
}

func TestTruncateAtSentenceLeavesShortTextAlone(t *testing.T) {
	body := "Short enough."
	if got := truncateAtSentence(body, 1200); got != body {
		t.Fatalf("want text unchanged, got %q", got)
	}
}

func TestReadingPassagesSpreadsAcrossWorks(t *testing.T) {
	chosen := []search.Hit{
		{Title: "Work A", Passage: "a1 full text.", ChunkIDs: []int64{1}},
		{Title: "Work A", Passage: "a2 full text.", ChunkIDs: []int64{2}},
		{Title: "Work A", Passage: "a3 full text.", ChunkIDs: []int64{3}},
		{Title: "Work B", Passage: "b1 full text.", ChunkIDs: []int64{4}},
		{Title: "Work C", Passage: "c1 full text.", ChunkIDs: []int64{5}},
	}
	got := readingPassages(chosen, map[int64]string{})
	if len(got) != 3 {
		t.Fatalf("got %d passages, want 3", len(got))
	}
	titles := map[string]bool{}
	for _, entry := range got {
		titles[entry["title"].(string)] = true
	}
	if len(titles) != 3 {
		t.Fatalf("passages across %d works, want 3 distinct works: %+v", len(titles), got)
	}
}

func TestReadingPassagesDedupesSameChunk(t *testing.T) {
	chosen := []search.Hit{
		{Title: "Work A", Passage: "same.", ChunkIDs: []int64{1}},
		{Title: "Work A", Passage: "same.", ChunkIDs: []int64{1}},
		{Title: "Work B", Passage: "other.", ChunkIDs: []int64{2}},
	}
	got := readingPassages(chosen, map[int64]string{})
	if len(got) != 2 {
		t.Fatalf("got %d passages, want 2 distinct chunks", len(got))
	}
}

func TestPassageLedgerNeverRepeatsChunksAcrossBatches(t *testing.T) {
	ledger := newPassageLedger()
	first := ledger.offer([]search.Hit{
		{Title: "Work A", Passage: "a1.", ChunkIDs: []int64{1}},
		{Title: "Work B", Passage: "b1.", ChunkIDs: []int64{2}},
	}, map[int64]string{}, 3)
	if len(first) != 2 {
		t.Fatalf("first offer returned %d passages, want 2", len(first))
	}
	replay := ledger.offer([]search.Hit{
		{Title: "Work A", Passage: "a1.", ChunkIDs: []int64{1}},
		{Title: "Work A", Passage: "a2.", ChunkIDs: []int64{3}},
	}, map[int64]string{}, 3)
	if len(replay) != 1 || replay[0]["chunk_id"] != int64(3) {
		t.Fatalf("replay = %+v, want only chunk 3", replay)
	}
	if chunkID := first[0]["chunk_id"]; chunkID != int64(1) {
		t.Fatalf("preview should carry chunk_id, got %+v", first[0])
	}
}

func TestPassageLedgerEmitsAtMostMaxPerCallAndRemembersTheRest(t *testing.T) {
	ledger := newPassageLedger()
	hits := []search.Hit{
		{Title: "Work A", Passage: "a1.", ChunkIDs: []int64{1}},
		{Title: "Work A", Passage: "a2.", ChunkIDs: []int64{2}},
		{Title: "Work B", Passage: "b1.", ChunkIDs: []int64{3}},
		{Title: "Work C", Passage: "c1.", ChunkIDs: []int64{4}},
	}
	got := ledger.offer(hits, map[int64]string{}, 3)
	if len(got) != 3 {
		t.Fatalf("got %d previews, want 3", len(got))
	}
	next := ledger.next(map[int64]string{}, 3)
	if len(next) != 1 || next[0]["chunk_id"] != int64(2) {
		t.Fatalf("next = %+v, want the trailing chunk 2", next)
	}
	if len(ledger.next(map[int64]string{}, 3)) != 0 {
		t.Fatal("expected no previews once every chunk was emitted")
	}
}

func TestPassageLedgerPrefersFreshHitsOverOlderPendingOnes(t *testing.T) {
	ledger := newPassageLedger()
	ledger.pending = []search.Hit{{Title: "Old", Passage: "old.", ChunkIDs: []int64{1}}}
	got := ledger.offer([]search.Hit{{Title: "Fresh", Passage: "fresh.", ChunkIDs: []int64{2}}}, map[int64]string{}, 1)
	if len(got) != 1 || got[0]["title"] != "Fresh" {
		t.Fatalf("got %+v, want the fresh passage first", got)
	}
	next := ledger.next(map[int64]string{}, 1)
	if len(next) != 1 || next[0]["title"] != "Old" {
		t.Fatalf("next = %+v, want the older pending passage held for later", next)
	}
}
