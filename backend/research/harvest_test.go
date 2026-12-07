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
		{ChunkIDs: []int64{7}, DocumentID: 1, Title: "River Notes", Kind: "article", SourceName: "Example Gazette", PublishedAt: time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC), Passage: "The river rises in spring and falls in autumn."},
		{ChunkIDs: []int64{8}, DocumentID: 2, Title: "Other", Kind: "article", SourceName: "Example Gazette", Passage: "Unrelated."},
	}}
	// Stage one picks the two ids; stage two answers with a valid quote, an id
	// the search did not return, and a paraphrase that is not in the text.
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
	// One sub-question keeps evidence; the rest answer [] and record it.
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
	mem.finished = []string{"q1", "q2"}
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
	// Three sub-questions, each cut at two searches.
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
	saved    []store.Evidence
	finished []string
	dropped  int
}

func newEvidenceMem() *evidenceMem { return &evidenceMem{} }

func (m *evidenceMem) SaveEvidence(_ context.Context, _ uuid.UUID, e store.Evidence) error {
	m.saved = append(m.saved, e)
	return nil
}
func (m *evidenceMem) FinishHarvest(_ context.Context, _ uuid.UUID, sub string, _, dropped int) error {
	m.finished = append(m.finished, sub)
	m.dropped += dropped
	return nil
}
func (m *evidenceMem) FinishedHarvests(context.Context, uuid.UUID) ([]string, error) {
	return m.finished, nil
}
func (m *evidenceMem) CountEvidence(context.Context, uuid.UUID) (int, error) {
	return len(m.saved), nil
}
func (m *evidenceMem) ListEvidence(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	return nil, nil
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
	// The planner's own query is searched first: it is the one the model wrote
	// deliberately.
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
	// Never empty, even for a question made only of stop words.
	if strings.TrimSpace(keywords("what is it")) == "" {
		t.Fatal("keywords returned empty")
	}
}
