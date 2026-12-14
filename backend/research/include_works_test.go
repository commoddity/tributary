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
	"github.com/commoddity/tributary/backend/skills"
)

type perDocumentRetriever struct {
	requests []search.SearchRequest
	corpus   []search.Hit
}

func (r *perDocumentRetriever) Search(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
	r.requests = append(r.requests, req)
	hits := make([]search.Hit, 0, len(req.DocumentIDs))
	for _, id := range req.DocumentIDs {
		label := strconv.FormatInt(id, 10)
		hits = append(hits, search.Hit{
			ChunkIDs: []int64{id * 10}, DocumentID: id, Title: "Work " + label,
			Passage: "A passage from work " + label + " that speaks to the line of inquiry.",
		})
	}
	if len(req.DocumentIDs) == 0 {
		hits = append(hits, r.corpus...)
	}
	return search.SearchResponse{Hits: hits}, nil
}

func (r *perDocumentRetriever) Fetch(context.Context, search.FetchRequest) (search.FetchResult, error) {
	return search.FetchResult{}, nil
}

func (r *perDocumentRetriever) Expand(context.Context, int64) (reading.Unit, error) {
	return reading.Unit{}, nil
}

func (r *perDocumentRetriever) ExpandWhole(context.Context, int64) (reading.Unit, int, error) {
	return reading.Unit{}, 0, nil
}

func (r *perDocumentRetriever) ListFacets(context.Context) (search.Facets, error) {
	return search.Facets{}, nil
}

func (r *perDocumentRetriever) searchedIDs() [][]int64 {
	out := make([][]int64, 0, len(r.requests))
	for _, req := range r.requests {
		out = append(out, req.DocumentIDs)
	}
	return out
}

func includeWorksPlan(concepts ...Concept) Plan {
	plan := samplePlan()
	plan.SubQuestions = plan.SubQuestions[:1]
	plan.Concepts = concepts
	plan.Relations = nil
	return plan
}

func harvestWithWorks(t *testing.T, retriever search.Retriever, model *scriptModel, plan Plan, extra []int64, scope *SubQuestionScope) {
	t.Helper()
	deps := HarvestDeps{
		Retriever: retriever, Model: model, Loader: prompts.Loader{}, Store: newEvidenceMem(),
		Scope: scope, ExtraWorks: extra,
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	}
	job := store.ResearchJob{ID: uuid.MustParse("44444444-4444-4444-4444-444444444444"), Question: "q"}
	if _, err := Harvest(context.Background(), job, plan, deps); err != nil {
		t.Fatalf("harvest: %v", err)
	}
}

func TestIncludeModeSearchesTheCorpusAndEverySelectedWork(t *testing.T) {
	retriever := &perDocumentRetriever{}
	plan := includeWorksPlan(
		Concept{ID: "c1", Term: "finance capital", Kind: "concept", Gloss: "the idea", Sense: "its role"},
		Concept{ID: "w1", Term: "A Pinned Work", Kind: "work", AddedByReader: true},
	)
	result := search.Retriever(retriever)
	harvestWithWorks(t, result, &scriptModel{repeat: `[]`}, plan, []int64{4536, 3796}, nil)

	ids := retriever.searchedIDs()
	if len(ids) != 3 {
		t.Fatalf("searches = %v, want one corpus search and one per selected work", ids)
	}
	confined := map[int64]bool{}
	corpus, perDocument := 0, 0
	for _, got := range ids {
		switch len(got) {
		case 0:
			corpus++
		case 1:
			perDocument++
			confined[got[0]] = true
		default:
			t.Fatalf("a search carried ids %v, want the corpus or one work", got)
		}
	}
	if corpus == 0 {
		t.Fatal("Include mode did not search the corpus")
	}
	if perDocument != 2 || !confined[4536] || !confined[3796] {
		t.Fatalf("selected works searched = %v, want 4536 and 3796 each on its own", confined)
	}
}

func TestIncludeModeSearchesAPinThePlannerEchoed(t *testing.T) {
	retriever := &perDocumentRetriever{}
	plan := mergeFocusWorks(samplePlan(), []string{"The Dictatorship of Capital"})
	if !plan.Concepts[len(plan.Concepts)-1].AddedByReader {
		t.Fatalf("the pinned work lost its origin: %+v", plan.Concepts)
	}
	plan.SubQuestions = plan.SubQuestions[:1]
	harvestWithWorks(t, retriever, &scriptModel{repeat: `[]`}, plan, []int64{1798}, nil)

	searched := false
	for _, ids := range retriever.searchedIDs() {
		if len(ids) == 1 && ids[0] == 1798 {
			searched = true
		}
	}
	if !searched {
		t.Fatalf("searches = %v, want the echoed pin searched beside the corpus", retriever.searchedIDs())
	}
}

func TestFocusOnlyNeverSearchesTheCorpusUnderAFilter(t *testing.T) {
	retriever := &perDocumentRetriever{}
	plan := includeWorksPlan(
		Concept{ID: "c1", Term: "finance capital", Kind: "concept", Gloss: "the idea", Sense: "its role"},
		Concept{ID: "w1", Term: "A Pinned Work", Kind: "work", AddedByReader: true},
	)
	harvestWithWorks(t, retriever, &scriptModel{repeat: `[]`}, plan, nil,
		&SubQuestionScope{Titles: []string{"A Pinned Work"}, DocumentIDs: []int64{901}, OnlyNamedWorks: true})

	for _, ids := range retriever.searchedIDs() {
		if len(ids) == 0 {
			t.Fatal("a FocusOnly harvest searched the whole corpus")
		}
	}
}

func TestAPlanWithNoSelectedWorksSearchesOnlyTheCorpus(t *testing.T) {
	retriever := &perDocumentRetriever{}
	plan := includeWorksPlan(
		Concept{ID: "c1", Term: "finance capital", Kind: "concept", Gloss: "the idea", Sense: "its role"},
		Concept{ID: "w1", Term: "A Study of Uneven Growth", Kind: "work"},
		Concept{ID: "w2", Term: "Economic Development", Kind: "work"},
	)
	harvestWithWorks(t, retriever, &scriptModel{repeat: `[]`}, plan, nil, nil)

	for _, ids := range retriever.searchedIDs() {
		if len(ids) != 0 {
			t.Fatalf("a search was filtered to %v with no reader-selected works", ids)
		}
	}
}

func TestAnIncludedWorkMayBeDropped(t *testing.T) {
	retriever := &perDocumentRetriever{}
	model := &scriptModel{texts: []string{`[]`, `[]`, `[]`}, keepAllPrompts: true}
	plan := includeWorksPlan(
		Concept{ID: "c1", Term: "finance capital", Kind: "concept", Gloss: "the idea", Sense: "its role"},
		Concept{ID: "w1", Term: "A Selected Work", Kind: "work", AddedByReader: true},
	)
	mem := newEvidenceMem()
	deps := HarvestDeps{
		Retriever: retriever, Model: model, Loader: prompts.Loader{}, Store: mem,
		ExtraWorks: []int64{4536}, Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	}
	job := store.ResearchJob{ID: uuid.MustParse("44444444-4444-4444-4444-444444444444"), Question: "q"}
	if _, err := Harvest(context.Background(), job, plan, deps); err != nil {
		t.Fatalf("harvest: %v", err)
	}
	if len(mem.saved) != 0 {
		t.Fatalf("saved %d evidence rows for a shortlist that answered []", len(mem.saved))
	}
	for _, prompt := range model.allPrompts {
		if strings.Contains(prompt, "These results are confined to the work") {
			t.Fatal("an Include-mode shortlist was told the results were confined")
		}
	}
}

func TestASelectedWorksPassageReachesTheShortlist(t *testing.T) {
	corpus := make([]search.Hit, 0, shortlistBudget/shortlistClip+4)
	for i := 1; i <= shortlistBudget/shortlistClip+4; i++ {
		passage := strings.Repeat("a corpus passage that fills its share of the window ", 30)
		corpus = append(corpus, search.Hit{
			ChunkIDs: []int64{int64(i)}, DocumentID: int64(i), Title: "A Corpus Work", Passage: passage,
		})
	}
	retriever := &perDocumentRetriever{corpus: corpus}
	model := &scriptModel{repeat: `[]`, keepAllPrompts: true}
	plan := includeWorksPlan(
		Concept{ID: "c1", Term: "finance capital", Kind: "concept", Gloss: "the idea", Sense: "its role"},
		Concept{ID: "w1", Term: "A Selected Work", Kind: "work", AddedByReader: true},
	)
	result := search.Retriever(retriever)
	harvestWithWorks(t, result, model, plan, []int64{4536}, nil)

	shown := false
	for _, prompt := range model.allPrompts {
		if strings.Contains(prompt, "Stage 1 of 2") && strings.Contains(prompt, "chunk 45360") {
			shown = true
		}
	}
	if !shown {
		t.Fatal("the selected work's passage was searched and then cut from the shortlist window")
	}
}

func TestRoundRobinTakesOnePassageFromEveryWorkFirst(t *testing.T) {
	long := []search.Hit{{ChunkIDs: []int64{1}}, {ChunkIDs: []int64{2}}, {ChunkIDs: []int64{3}}}
	short := []search.Hit{{ChunkIDs: []int64{4}}}
	got := roundRobin([][]search.Hit{long, short})
	want := []int64{1, 4, 2, 3}
	if len(got) != len(want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
	for i, id := range want {
		if got[i].ChunkIDs[0] != id {
			t.Fatalf("order = %v, want %v", got, want)
		}
	}
}

func TestCompareSourcesConfinesItsOwnWorksWithoutASwitch(t *testing.T) {
	catalog, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	svc := &Service{
		Methods:     &catalog,
		MethodNames: []string{"compare-sources", "literature-review"},
		Harvest:     HarvestDeps{Store: titledStore{&fakeTitles{known: map[string]int64{"A Held Book": 42, "A Second Book": 99}}}},
	}
	resolver := &fakeTitles{known: map[string]int64{"A Held Book": 42, "A Second Book": 99}}
	plan := Plan{Method: "compare-sources", Concepts: []Concept{
		{ID: "w1", Term: "A Held Book", Kind: "work"},
		{ID: "w2", Term: "A Second Book", Kind: "work", AddedByReader: true},
	}}
	scope := svc.resolveScope(context.Background(), resolver, plan)
	if scope == nil || len(scope.DocumentIDs) != 2 || !scope.OnlyNamedWorks {
		t.Fatalf("compare-sources scope = %+v, want both works and nothing else", scope)
	}
	if got := svc.extraWorks(context.Background(), plan); got != nil {
		t.Fatalf("compare-sources searched %v beside a shelf that already holds them", got)
	}
	plan.Method = "literature-review"
	if scope := svc.resolveScope(context.Background(), resolver, plan); scope != nil {
		t.Fatalf("a survey was confined to %v", scope.DocumentIDs)
	}
	if got := svc.extraWorks(context.Background(), plan); len(got) != 1 || got[0] != 99 {
		t.Fatalf("a survey searched %v beside the corpus, want the one added work", got)
	}
}
