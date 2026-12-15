package research

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
)

type workRetriever struct {
	requests []search.SearchRequest
}

func (r *workRetriever) Search(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
	r.requests = append(r.requests, req)
	hits := make([]search.Hit, 0, len(req.DocumentIDs))
	for _, id := range req.DocumentIDs {
		label := strconv.FormatInt(id, 10)
		hits = append(hits, search.Hit{
			ChunkIDs: []int64{id * 10}, DocumentID: id, Title: "Work " + label,
			Passage: "A passage from work " + label + " stating its position on the shared claim.",
		})
	}
	return search.SearchResponse{Hits: hits}, nil
}

func (r *workRetriever) Fetch(context.Context, search.FetchRequest) (search.FetchResult, error) {
	return search.FetchResult{}, nil
}

func (r *workRetriever) Expand(context.Context, int64) (reading.Unit, error) {
	return reading.Unit{}, nil
}

func (r *workRetriever) ExpandWhole(context.Context, int64) (reading.Unit, int, error) {
	return reading.Unit{}, 0, nil
}

func (r *workRetriever) ListFacets(context.Context) (search.Facets, error) {
	return search.Facets{}, nil
}

func twoWorkComparisonPlan() Plan {
	plan := samplePlan()
	plan.Method = methodCompareSources
	plan.SubQuestions = plan.SubQuestions[:1]
	plan.Concepts = []Concept{
		{ID: "c1", Term: "national identity", Kind: "concept", Gloss: "shared belonging", Sense: "its role"},
		{ID: "w1", Term: "Work 42", Kind: "work"},
		{ID: "w2", Term: "Work 43", Kind: "work"},
	}
	plan.Relations = nil
	return plan
}

func harvestTwoWorks(t *testing.T, retriever search.Retriever, model *scriptModel) {
	t.Helper()
	deps := HarvestDeps{
		Retriever: retriever, Model: model, Loader: prompts.Loader{}, Store: newEvidenceMem(),
		Scope:  &SubQuestionScope{Titles: []string{"Work 42", "Work 43"}, DocumentIDs: []int64{42, 43}, OnlyNamedWorks: true},
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	}
	job := store.ResearchJob{ID: uuid.MustParse("55555555-5555-5555-5555-555555555555"), Question: "How do they compare?"}
	if _, err := Harvest(context.Background(), job, twoWorkComparisonPlan(), deps); err != nil {
		t.Fatalf("harvest: %v", err)
	}
}

func TestAConfinedComparisonSearchesEachWorkOnItsOwn(t *testing.T) {
	retriever := &workRetriever{}
	harvestTwoWorks(t, retriever, &scriptModel{repeat: `[]`})

	if len(retriever.requests) == 0 {
		t.Fatal("the comparison made no search")
	}
	for i, req := range retriever.requests {
		if len(req.DocumentIDs) != 1 {
			t.Fatalf("search %d carried %v, want one work per request", i, req.DocumentIDs)
		}
	}
	seen := map[int64]bool{}
	for _, req := range retriever.requests {
		seen[req.DocumentIDs[0]] = true
	}
	if !seen[42] || !seen[43] {
		t.Fatalf("works searched = %v, want both 42 and 43", seen)
	}
}

func TestASurveyUnderAFilterSearchesOnceAcrossItsWorks(t *testing.T) {
	retriever := &workRetriever{}
	plan := twoWorkComparisonPlan()
	plan.Method = methodLiteratureReview
	deps := HarvestDeps{
		Retriever: retriever, Model: &scriptModel{repeat: `[]`}, Loader: prompts.Loader{}, Store: newEvidenceMem(),
		Scope:  &SubQuestionScope{Titles: []string{"Work 42", "Work 43"}, DocumentIDs: []int64{42, 43}, OnlyNamedWorks: true},
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	}
	job := store.ResearchJob{ID: uuid.MustParse("66666666-6666-6666-6666-666666666666"), Question: "q"}
	if _, err := Harvest(context.Background(), job, plan, deps); err != nil {
		t.Fatalf("harvest: %v", err)
	}
	if len(retriever.requests) == 0 {
		t.Fatal("the survey made no search")
	}
	for i, req := range retriever.requests {
		if len(req.DocumentIDs) != 2 {
			t.Fatalf("search %d carried %v, want both named works in one request", i, req.DocumentIDs)
		}
	}
}

func TestAShortlistThatSkipsAWorkStillReadsOnePassageFromIt(t *testing.T) {
	model := &scriptModel{texts: []string{`[420]`, `[]`}, keepAllPrompts: true}
	harvestTwoWorks(t, &workRetriever{}, model)

	read := ""
	for _, prompt := range model.allPrompts {
		if strings.Contains(prompt, "Stage 2 of 2") {
			read = prompt
			break
		}
	}
	if read == "" {
		t.Fatal("no read stage ran, so the skipped work was never forced in")
	}
	for _, want := range []string{"[chunk 420]", "[chunk 430]"} {
		if !strings.Contains(read, want) {
			t.Fatalf("the read stage omitted %s, so one work was never read:\n%s", want, read)
		}
	}
}

func TestAShortlistThatSkipsAWorkIsToldToCoverEveryWork(t *testing.T) {
	model := &scriptModel{texts: []string{`[420]`, `[]`}, keepAllPrompts: true}
	harvestTwoWorks(t, &workRetriever{}, model)

	shortlist := ""
	for _, prompt := range model.allPrompts {
		if strings.Contains(prompt, "Stage 1 of 2") {
			shortlist = prompt
			break
		}
	}
	if !strings.Contains(shortlist, "choose at least one passage from every work") {
		t.Fatalf("the shortlist was not told to cover every work:\n%s", shortlist)
	}
	for _, want := range []string{"\"Work 42\"", "\"Work 43\""} {
		if !strings.Contains(shortlist, want) {
			t.Fatalf("the shortlist did not name %s:\n%s", want, shortlist)
		}
	}
}

func TestACoveredComparisonKeepsTheModelsChoice(t *testing.T) {
	chosen := []search.Hit{{ChunkIDs: []int64{420}, DocumentID: 42}, {ChunkIDs: []int64{430}, DocumentID: 43}}
	shown := append(chosen, search.Hit{ChunkIDs: []int64{431}, DocumentID: 43})
	got := coverEveryWork(chosen, shown)
	if len(got) != 2 {
		t.Fatalf("coverEveryWork added %d passages to a covered shortlist", len(got)-2)
	}
}

func TestCoverEveryWorkStopsAtTheReadBudget(t *testing.T) {
	chosen := make([]search.Hit, 0, maxReadPerTurn)
	for i := range maxReadPerTurn {
		chosen = append(chosen, search.Hit{ChunkIDs: []int64{int64(i + 1)}, DocumentID: 42})
	}
	shown := append(chosen, search.Hit{ChunkIDs: []int64{99}, DocumentID: 43})
	if got := coverEveryWork(chosen, shown); len(got) != maxReadPerTurn {
		t.Fatalf("coverEveryWork returned %d passages, cap is %d", len(got), maxReadPerTurn)
	}
}
