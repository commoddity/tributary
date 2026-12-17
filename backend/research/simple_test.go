package research

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
)

type simpleRetriever struct {
	hits  []search.Hit
	calls int
	last  search.SearchRequest
}

func (c *simpleRetriever) Search(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
	c.calls++
	c.last = req
	return search.SearchResponse{Hits: c.hits}, nil
}

func (c *simpleRetriever) Fetch(context.Context, search.FetchRequest) (search.FetchResult, error) {
	return search.FetchResult{}, nil
}

func (c *simpleRetriever) Expand(context.Context, int64) (reading.Unit, error) {
	return reading.Unit{}, nil
}

func (c *simpleRetriever) ExpandWhole(context.Context, int64) (reading.Unit, int, error) {
	return reading.Unit{}, 0, nil
}

func (c *simpleRetriever) ListFacets(context.Context) (search.Facets, error) {
	return search.Facets{}, nil
}

func simpleService(t *testing.T, mdl model.Model, ret search.Retriever, reports ReportStore) (*Service, *memStore, *fakeTurns) {
	t.Helper()
	mem := newMem()
	turns := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{
		Engine:        engine(mem, nil),
		Model:         mdl,
		Loader:        prompts.Loader{},
		MethodNames:   []string{simpleRetrievalMethod},
		Conversations: turns,
		Harvest:       HarvestDeps{Retriever: ret, Model: mdl, Store: newEvidenceMem()},
		Writer:        WriteDeps{Model: mdl, Loader: prompts.Loader{}, Store: reports},
	}
	svc.Steps()
	return svc, mem, turns
}

func simpleHit(id int64, kind, title string) search.Hit {
	return search.Hit{
		ChunkIDs: []int64{id}, DocumentID: id, Kind: contract.Kind(kind),
		Title: title, SourceName: "Sample", Passage: "A passage about " + title + ".",
		DeepLink:    fmt.Sprintf("/read/%d?chunk=%d", id, id),
		SourceLink:  "https://example.com/" + fmt.Sprintf("%d", id),
		SectionPath: []string{"One"},
	}
}

type simpleModel struct {
	judge   string
	write   string
	calls   int
	prompts []string
}

func (m *simpleModel) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	m.calls++
	prompt := ""
	if len(req.Messages) > 0 {
		prompt = req.Messages[0].Content
	}
	m.prompts = append(m.prompts, prompt)
	text := m.write
	if req.Role == model.RoleUtility {
		text = m.judge
	}
	return model.GenerateResponse{Text: text, Provider: "fake", Model: "fake"}, nil
}

func (m *simpleModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

func TestSimpleRetrievalJudgeAndWrite(t *testing.T) {
	ret := &simpleRetriever{hits: []search.Hit{
		simpleHit(11, "book", "River Book"),
		simpleHit(22, "article", "River Article"),
	}}
	mdl := &simpleModel{
		judge: `{"keep":[{"chunk_id":11,"why":"answers"},{"chunk_id":22,"why":"answers"}]}`,
		write: `{"intro":"These works answer it [11].","works":[` +
			`{"chunk_id":11,"text":"The book explains the river [11]."},` +
			`{"chunk_id":22,"text":"The article argues why it matters [22]."}]}`,
	}
	reports := &reportMem{}
	svc, _, turns := simpleService(t, mdl, ret, reports)
	view, err := svc.Start(context.Background(), "owner", nil, false, "What explains the river?", simpleRetrievalMethod)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if view.State != string(Done) {
		t.Fatalf("state = %s, want done", view.State)
	}
	if reports.saved != 1 {
		t.Fatalf("reports saved = %d, want 1", reports.saved)
	}
	rep := reports.last
	if !strings.Contains(rep.Summary, "[1]") {
		t.Fatalf("summary = %q, want a footnote", rep.Summary)
	}
	if len(rep.Sections) != 2 || len(rep.Sources) != 2 {
		t.Fatalf("sections=%d sources=%d, want 2 and 2", len(rep.Sections), len(rep.Sources))
	}
	if rep.Sections[0].Title != "River Book" || rep.Sections[1].Title != "River Article" {
		t.Fatalf("section titles = %q, %q", rep.Sections[0].Title, rep.Sections[1].Title)
	}
	for _, section := range rep.Sections {
		if section.Kind != "work" {
			t.Fatalf("section kind = %q, want work", section.Kind)
		}
		if len(section.Blocks) != 1 || len(section.Blocks[0].Footnotes) != 1 {
			t.Fatalf("section blocks = %+v", section.Blocks)
		}
	}
	if len(turns.turns) != 1 || turns.turns[0].Kind != store.MessageKindResearchReport {
		t.Fatalf("turns = %+v, want one research_report", turns.turns)
	}
	if len(turns.turns[0].Citations) != 2 {
		t.Fatalf("citations = %d, want 2", len(turns.turns[0].Citations))
	}
}

func TestSimpleRetrievalDropsRejectedWork(t *testing.T) {
	ret := &simpleRetriever{hits: []search.Hit{
		simpleHit(11, "book", "River Book"),
		simpleHit(22, "article", "Off Topic Article"),
	}}
	mdl := &simpleModel{
		judge: `{"keep":[{"chunk_id":11,"why":"answers"}]}`,
		write: `{"intro":"The book answers [11].","works":[` +
			`{"chunk_id":11,"text":"The book explains the river [11]."},` +
			`{"chunk_id":22,"text":"The article should never render [22]."}]}`,
	}
	reports := &reportMem{}
	svc, _, turns := simpleService(t, mdl, ret, reports)
	if _, err := svc.Start(context.Background(), "owner", nil, false, "What explains the river?", simpleRetrievalMethod); err != nil {
		t.Fatal(err)
	}
	if len(reports.last.Sections) != 1 || reports.last.Sections[0].Title != "River Book" {
		t.Fatalf("sections = %+v", reports.last.Sections)
	}
	if len(reports.last.Sources) != 1 || reports.last.Sources[0].ChunkID != 11 {
		t.Fatalf("sources = %+v", reports.last.Sources)
	}
	for _, turn := range turns.turns {
		if strings.Contains(turn.Content, "Off Topic Article") {
			t.Fatalf("rejected work rendered: %s", turn.Content)
		}
	}
}

func TestSimpleRetrievalEmptyJudge(t *testing.T) {
	ret := &simpleRetriever{hits: []search.Hit{
		simpleHit(11, "book", "River Book"),
	}}
	mdl := &simpleModel{judge: `{"keep":[]}`, write: `{"intro":"invented [11]","works":[{"chunk_id":11,"text":"invented [11]"}]}`}
	reports := &reportMem{}
	svc, _, _ := simpleService(t, mdl, ret, reports)
	view, err := svc.Start(context.Background(), "owner", nil, false, "What explains the river?", simpleRetrievalMethod)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if view.State != string(Done) {
		t.Fatalf("state = %s, want done", view.State)
	}
	if reports.last.Summary != simpleNotCovered {
		t.Fatalf("summary = %q, want %q", reports.last.Summary, simpleNotCovered)
	}
	if len(reports.last.Sections) != 0 || len(reports.last.Sources) != 0 {
		t.Fatalf("sections=%d sources=%d, want 0 and 0", len(reports.last.Sections), len(reports.last.Sources))
	}
	if mdl.calls != 1 {
		t.Fatalf("model calls = %d, want only the judge call (1)", mdl.calls)
	}
}

func TestSimpleRetrievalCapsPerKind(t *testing.T) {
	var hits []search.Hit
	var keep []map[string]any
	for i := int64(1); i <= 7; i++ {
		hits = append(hits, simpleHit(i*10, "article", "Article "+string(rune('A'+i))))
		keep = append(keep, map[string]any{"chunk_id": i * 10, "why": "ok"})
	}
	for i := int64(1); i <= 6; i++ {
		hits = append(hits, simpleHit(100+i*10, "book", "Book "+string(rune('A'+i))))
		keep = append(keep, map[string]any{"chunk_id": 100 + i*10, "why": "ok"})
	}
	keepRaw, _ := json.Marshal(map[string]any{"keep": keep})
	works := make([]map[string]any, 0, len(keep))
	for _, k := range keep {
		id := k["chunk_id"].(int64)
		works = append(works, map[string]any{"chunk_id": id, "text": "Explains it [" + strings.TrimSpace(fmt.Sprint(id)) + "]."})
	}
	writeRaw, _ := json.Marshal(map[string]any{"intro": "Intro [10].", "works": works})
	ret := &simpleRetriever{hits: hits}
	mdl := &simpleModel{judge: string(keepRaw), write: string(writeRaw)}
	reports := &reportMem{}
	svc, _, _ := simpleService(t, mdl, ret, reports)
	if _, err := svc.Start(context.Background(), "owner", nil, false, "What explains the river?", simpleRetrievalMethod); err != nil {
		t.Fatal(err)
	}
	articles, books := 0, 0
	for _, section := range reports.last.Sections {
		switch section.Title[:5] {
		case "Artic":
			articles++
		case "Book ":
			books++
		}
	}
	if articles != 5 || books != 5 {
		t.Fatalf("articles=%d books=%d, want 5 and 5", articles, books)
	}
}

func TestSimpleRetrievalDropsUnverifiedMarkers(t *testing.T) {
	ret := &simpleRetriever{hits: []search.Hit{
		simpleHit(11, "book", "River Book"),
		simpleHit(22, "article", "River Article"),
	}}
	mdl := &simpleModel{
		judge: `{"keep":[{"chunk_id":11,"why":"ok"},{"chunk_id":22,"why":"ok"}]}`,
		write: `{"intro":"Intro [999].","works":[` +
			`{"chunk_id":11,"text":"Valid claim [11] with an invented marker [999]."},` +
			`{"chunk_id":22,"text":"No valid citation here [999]."}]}`,
	}
	reports := &reportMem{}
	svc, _, _ := simpleService(t, mdl, ret, reports)
	if _, err := svc.Start(context.Background(), "owner", nil, false, "What explains the river?", simpleRetrievalMethod); err != nil {
		t.Fatal(err)
	}
	if len(reports.last.Sections) != 1 || reports.last.Sections[0].Title != "River Book" {
		t.Fatalf("sections = %+v, want only the cited work", reports.last.Sections)
	}
	text := reports.last.Sections[0].Blocks[0].Text
	if strings.Contains(text, "[999]") {
		t.Fatalf("unknown marker remained: %q", text)
	}
	if !strings.Contains(text, "[1]") {
		t.Fatalf("verified marker missing: %q", text)
	}
	if strings.Contains(reports.last.Summary, "[999]") {
		t.Fatalf("unknown summary marker remained: %q", reports.last.Summary)
	}
}

func TestSimpleRetrievalScopeReachesSearch(t *testing.T) {
	ret := &simpleRetriever{hits: []search.Hit{
		simpleHit(11, "book", "River Book"),
	}}
	after := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	mdl := &simpleModel{
		judge: `{"keep":[{"chunk_id":11,"why":"ok"}]}`,
		write: `{"intro":"Intro [11].","works":[{"chunk_id":11,"text":"Claim [11]."}]}`,
	}
	reports := &reportMem{}
	svc, _, _ := simpleService(t, mdl, ret, reports)
	mem := svc.Engine.Backend.(*memStore)
	_ = mem
	scope := store.JobScope{
		Kinds: []string{"book", "podcast"}, IncludeJournalism: false,
		NewsMode: store.NewsExclude, PublishedAfter: &after,
	}
	if _, err := svc.StartScoped(context.Background(), "owner", nil, false, "What explains the river?", simpleRetrievalMethod, nil, false, scope); err != nil {
		t.Fatal(err)
	}
	req := ret.last
	if len(req.Kinds) != 1 || req.Kinds[0] != "book" {
		t.Fatalf("kinds = %v, want only book", req.Kinds)
	}
	if !req.ExcludeNews {
		t.Fatalf("ExcludeNews = false, want true")
	}
	if req.PublishedAfter == nil || !req.PublishedAfter.Equal(after) {
		t.Fatalf("PublishedAfter = %v, want %v", req.PublishedAfter, after)
	}
}

func TestSimpleRetrievalDoesNotRunForOtherMathods(t *testing.T) {
	raw, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	ret := &simpleRetriever{hits: []search.Hit{
		simpleHit(11, "book", "River Book"),
	}}
	mdl := &scriptModel{texts: []string{string(raw)}}
	mem := newMem()
	turns := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{
		Engine:        engine(mem, nil),
		Model:         mdl,
		Loader:        prompts.Loader{},
		MethodNames:   []string{"literature-review", simpleRetrievalMethod},
		Harvest:       HarvestDeps{Retriever: ret, Model: mdl, Store: newEvidenceMem()},
		Writer:        WriteDeps{Model: mdl, Loader: prompts.Loader{}},
		Conversations: turns,
	}
	view, err := svc.Start(context.Background(), "owner", nil, false, "How did the term change?", "literature-review")
	if err != nil {
		t.Fatal(err)
	}
	if view.State != string(AwaitingReview) {
		t.Fatalf("state = %s, want awaiting_review", view.State)
	}
	if mdl.calls != 1 {
		t.Fatalf("planner called %d times, want only the plan call", mdl.calls)
	}
	if len(turns.turns) != 1 || turns.turns[0].Kind != store.MessageKindResearchPlan {
		t.Fatalf("turns = %+v, want a plan turn and no report", turns.turns)
	}
}
