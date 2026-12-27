package research

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/report"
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

func TestSimpleRetrievalKeepsContradictionsAndOpenQuestions(t *testing.T) {
	ret := &simpleRetriever{hits: []search.Hit{
		simpleHit(11, "book", "River Book"),
		simpleHit(22, "article", "River Article"),
	}}
	mdl := &simpleModel{
		judge: `{"keep":[{"chunk_id":11,"why":"answers"},{"chunk_id":22,"why":"answers"}]}`,
		write: `{"intro":"These works differ [11][22].","works":[` +
			`{"chunk_id":11,"text":"The book explains the river [11]."},` +
			`{"chunk_id":22,"text":"The article argues the opposite [22]."}],` +
			`"contradictions":[{"claim_a":"The river rose.","evidence_a":[11],"claim_b":"The river fell.","evidence_b":[22],"note":"Scale"}],` +
			`"open_questions":["Which gauge settles the dispute?"]}`,
	}
	reports := &reportMem{}
	svc, _, _ := simpleService(t, mdl, ret, reports)
	if _, err := svc.Start(context.Background(), "owner", nil, false, "What explains the river?", simpleRetrievalMethod); err != nil {
		t.Fatal(err)
	}
	rep := reports.last
	if len(rep.Contradictions) != 1 {
		t.Fatalf("contradictions = %+v, want 1", rep.Contradictions)
	}
	if rep.Contradictions[0].ClaimA != "The river rose." || rep.Contradictions[0].ClaimB != "The river fell." {
		t.Fatalf("contradiction = %+v", rep.Contradictions[0])
	}
	if len(rep.OpenQuestions) != 1 || rep.OpenQuestions[0] != "Which gauge settles the dispute?" {
		t.Fatalf("open questions = %+v", rep.OpenQuestions)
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
	if !strings.Contains(reports.last.Summary, "no passage answered the question") {
		t.Fatalf("summary = %q, want the searched-queries wording", reports.last.Summary)
	}
	if !strings.Contains(reports.last.Summary, "What explains the river?") {
		t.Fatalf("summary = %q, want it to name the query it ran", reports.last.Summary)
	}
	if len(reports.last.Sections) != 0 || len(reports.last.Sources) != 0 {
		t.Fatalf("sections=%d sources=%d, want 0 and 0", len(reports.last.Sections), len(reports.last.Sources))
	}
	if mdl.calls < 2 {
		t.Fatalf("model calls = %d, want a rewrite and a judge at least", mdl.calls)
	}
}

func TestSimpleRetrievalRanksByScoreUpToTwenty(t *testing.T) {
	var hits []search.Hit
	keep := make([]map[string]any, 0, 24)
	scores := map[int64]float64{}
	for i := int64(1); i <= 14; i++ {
		id := i * 10
		hits = append(hits, simpleHit(id, "article", "Article "+string(rune('A'+i))))
		scores[id] = float64(i)
		keep = append(keep, map[string]any{"chunk_id": id, "score": scores[id], "why": "ok"})
	}
	for i := int64(1); i <= 10; i++ {
		id := 1000 + i*10
		hits = append(hits, simpleHit(id, "book", "Book "+string(rune('A'+i))))
		scores[id] = float64(100 + i)
		keep = append(keep, map[string]any{"chunk_id": id, "score": scores[id], "why": "ok"})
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
	if len(reports.last.Sections) != simpleMaxResults {
		t.Fatalf("sections = %d, want %d", len(reports.last.Sections), simpleMaxResults)
	}
	for i := 0; i < simpleMaxResults; i++ {
		if i < 10 {
			want := fmt.Sprintf("Book %c", rune('K'-i))
			if reports.last.Sections[i].Title != want {
				t.Fatalf("section %d = %q, want %q (highest score first)", i, reports.last.Sections[i].Title, want)
			}
			continue
		}
		want := fmt.Sprintf("Article %c", rune('O'-(i-10)))
		if reports.last.Sections[i].Title != want {
			t.Fatalf("section %d = %q, want %q (strongest remaining scores)", i, reports.last.Sections[i].Title, want)
		}
	}
}

func TestSimpleRetrievalDoesNotPadToTwenty(t *testing.T) {
	valid := []search.Hit{
		simpleHit(11, "book", "River Book"),
		simpleHit(22, "article", "River Article"),
	}
	keepRaw, _ := json.Marshal(map[string]any{"keep": []map[string]any{
		{"chunk_id": 11, "score": 92, "why": "direct"},
		{"chunk_id": 22, "score": 70, "why": "related"},
	}})
	writeRaw, _ := json.Marshal(map[string]any{
		"intro": "These answer it [11].",
		"works": []map[string]any{
			{"chunk_id": 11, "text": "The book answers directly [11]."},
			{"chunk_id": 22, "text": "The article adds a related point [22]."},
		},
	})
	ret := &simpleRetriever{hits: valid}
	mdl := &simpleModel{judge: string(keepRaw), write: string(writeRaw)}
	reports := &reportMem{}
	svc, _, _ := simpleService(t, mdl, ret, reports)
	if _, err := svc.Start(context.Background(), "owner", nil, false, "What explains the river?", simpleRetrievalMethod); err != nil {
		t.Fatal(err)
	}
	if len(reports.last.Sections) != 2 {
		t.Fatalf("sections = %d, want 2: answered works only, never padded", len(reports.last.Sections))
	}
	if reports.last.Sections[0].Title != "River Book" {
		t.Fatalf("first section = %q, want the higher-scored River Book", reports.last.Sections[0].Title)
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
		t.Fatalf("planner called %d times, want only the plan call when no focus candidates match", mdl.calls)
	}
	if len(turns.turns) != 1 || turns.turns[0].Kind != store.MessageKindResearchPlan {
		t.Fatalf("turns = %+v, want a plan turn and no report", turns.turns)
	}
}

type keyedReportMem struct {
	reportMem
	byJob map[uuid.UUID]report.Report
}

func (m *keyedReportMem) SaveReport(ctx context.Context, jobID uuid.UUID, revision int, rep report.Report, writeVersion, reviewVersion string) error {
	if m.byJob == nil {
		m.byJob = map[uuid.UUID]report.Report{}
	}
	m.byJob[jobID] = rep
	return m.reportMem.SaveReport(ctx, jobID, revision, rep, writeVersion, reviewVersion)
}

func (m *keyedReportMem) LatestReport(ctx context.Context, jobID uuid.UUID) (report.Report, error) {
	if rep, ok := m.byJob[jobID]; ok {
		return rep, nil
	}
	return m.reportMem.LatestReport(ctx, jobID)
}

func TestSimpleRetrievalFollowUpContext(t *testing.T) {
	mem := newMem()
	parent, err := mem.Create(context.Background(), "owner", "What does the river book argue?", simpleRetrievalMethod, uuid.Nil, nil, 1,
		time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	parent.State = string(Done)
	mem.jobs[parent.ID] = &parent

	reports := &keyedReportMem{byJob: map[uuid.UUID]report.Report{
		parent.ID: {
			Question: parent.Question, Summary: "The river book explains the flood.",
			Sections: []report.Section{{ID: "River Book", Title: "River Book", Kind: "work"}},
			Sources:  []report.Source{{ChunkID: 11, DocumentID: 11, Title: "River Book", Kind: "book"}},
		},
	}}
	ret := &simpleRetriever{hits: []search.Hit{simpleHit(11, "book", "River Book")}}
	mdl := &simpleModel{
		judge: `{"keep":[{"chunk_id":11,"why":"ok"}]}`,
		write: `{"intro":"It still explains the river [11].","works":[{"chunk_id":11,"text":"The same book adds detail [11]."}]}`,
	}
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

	view, err := svc.StartFollowUp(context.Background(), "owner", FollowUp{Parent: parent.ID, Question: "What else does it argue?"})
	if err != nil {
		t.Fatalf("follow up: %v", err)
	}
	if view.State != string(Done) {
		t.Fatalf("state = %s, want done", view.State)
	}
	if len(mdl.prompts) < 3 {
		t.Fatalf("model prompts = %d, want a rewrite, a judge and the writer", len(mdl.prompts))
	}
	for i, prompt := range mdl.prompts {
		if !strings.Contains(prompt, parent.Question) {
			t.Fatalf("prompt %d omitted the parent question: %q", i, prompt)
		}
		if strings.Contains(prompt, simpleQueryRewriteMarker) {
			continue
		}
		if !strings.Contains(prompt, "River Book") {
			t.Fatalf("prompt %d omitted the kept work: %q", i, prompt)
		}
		if !strings.Contains(prompt, "The river book explains the flood.") {
			t.Fatalf("prompt %d omitted the parent summary: %q", i, prompt)
		}
	}
	if reports.byJob[view.ID].Continues == nil || reports.byJob[view.ID].Continues.Question != parent.Question {
		t.Fatalf("child report continuation = %+v, want parent question", reports.byJob[view.ID].Continues)
	}
	if len(turns.turns) != 1 {
		t.Fatalf("report turns = %d, want one turn for the follow-up", len(turns.turns))
	}
	if !reflect.DeepEqual(reports.byJob[parent.ID].Summary, "The river book explains the flood.") {
		t.Fatalf("parent summary changed: %q", reports.byJob[parent.ID].Summary)
	}
	if turns.turns[0].Citations[0].N != 1 {
		t.Fatalf("citation number = %d, want 1", turns.turns[0].Citations[0].N)
	}
}

func TestSimpleRetrievalFirstRoundHasNoContinuationBlock(t *testing.T) {
	ret := &simpleRetriever{hits: []search.Hit{simpleHit(11, "book", "River Book")}}
	mdl := &simpleModel{
		judge: `{"keep":[{"chunk_id":11,"why":"ok"}]}`,
		write: `{"intro":"It answers [11].","works":[{"chunk_id":11,"text":"The book answers [11]."}]}`,
	}
	reports := &reportMem{}
	svc, _, _ := simpleService(t, mdl, ret, reports)
	if _, err := svc.Start(context.Background(), "owner", nil, false, "What explains the river?", simpleRetrievalMethod); err != nil {
		t.Fatal(err)
	}
	for i, prompt := range mdl.prompts {
		if strings.Contains(prompt, "This turn continues") {
			t.Fatalf("first-round prompt %d contained a continuation block: %q", i, prompt)
		}
	}
}

type perQueryRetriever struct {
	byQuery map[string][]search.Hit
	queries []string
	reqs    []search.SearchRequest
}

func (c *perQueryRetriever) Search(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
	c.queries = append(c.queries, req.Query)
	c.reqs = append(c.reqs, req)
	return search.SearchResponse{Hits: c.byQuery[req.Query]}, nil
}

func (c *perQueryRetriever) Fetch(context.Context, search.FetchRequest) (search.FetchResult, error) {
	return search.FetchResult{}, nil
}

func (c *perQueryRetriever) Expand(context.Context, int64) (reading.Unit, error) {
	return reading.Unit{}, nil
}

func (c *perQueryRetriever) ExpandWhole(context.Context, int64) (reading.Unit, int, error) {
	return reading.Unit{}, 0, nil
}

func (c *perQueryRetriever) ListFacets(context.Context) (search.Facets, error) {
	return search.Facets{}, nil
}

const rewriteJSON = `{"queries":["framing effects on belief","prior beliefs and wartime cues","experimental evidence on framing"]}`

type rewriteAwareModel struct {
	rewrite string
	judge   func(prompt string) string
	write   string
	prompts []string
}

func (m *rewriteAwareModel) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	prompt := ""
	if len(req.Messages) > 0 {
		prompt = req.Messages[0].Content
	}
	m.prompts = append(m.prompts, prompt)
	text := m.write
	if req.Role == model.RoleUtility {
		if strings.Contains(prompt, simpleQueryRewriteMarker) {
			text = m.rewrite
		} else if m.judge != nil {
			text = m.judge(prompt)
		}
	}
	return model.GenerateResponse{Text: text, Provider: "fake", Model: "fake"}, nil
}

func (m *rewriteAwareModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

func TestSimpleRetrievalNeverSearchesTheStagingBoilerplate(t *testing.T) {
	ret := &perQueryRetriever{byQuery: map[string][]search.Hit{}}
	mdl := &rewriteAwareModel{rewrite: rewriteJSON, judge: func(string) string { return `{"keep":[]}` }, write: `{"intro":"","works":[]}`}
	reports := &reportMem{}
	svc, _, _ := simpleService(t, mdl, ret, reports)

	staged := "Please address these open questions:\n- Does framing shape belief?\n- Did wartime cues dominate?\n"
	if _, err := svc.Start(context.Background(), "owner", nil, false, staged, simpleRetrievalMethod); err != nil {
		t.Fatalf("start: %v", err)
	}
	for _, query := range ret.queries {
		if strings.Contains(strings.ToLower(query), "please address") {
			t.Fatalf("search ran the staging boilerplate: %q", query)
		}
	}
	if len(ret.queries) == 0 {
		t.Fatal("no search ran")
	}
}

func TestSimpleRetrievalRetriesUntilACandidateIsKept(t *testing.T) {
	ret := &perQueryRetriever{byQuery: map[string][]search.Hit{
		"framing effects on belief":        {simpleHit(11, "book", "River Book")},
		"prior beliefs and wartime cues":   {},
		"experimental evidence on framing": {},
	}}
	mdl := &rewriteAwareModel{
		rewrite: rewriteJSON,
		judge: func(prompt string) string {
			if strings.Contains(prompt, "River Book") {
				return `{"keep":[{"chunk_id":11,"score":90,"why":"answers"}]}`
			}
			return `{"keep":[]}`
		},
		write: `{"intro":"It answers [11].","works":[{"chunk_id":11,"text":"It answers [11]."}]}`,
	}
	reports := &reportMem{}
	svc, _, _ := simpleService(t, mdl, ret, reports)
	if _, err := svc.Start(context.Background(), "owner", nil, false, "Does framing shape belief?", simpleRetrievalMethod); err != nil {
		t.Fatalf("start: %v", err)
	}
	if len(reports.last.SearchTrail) != 1 {
		t.Fatalf("trail = %+v, want one search that was kept", reports.last.SearchTrail)
	}
	if reports.last.SearchTrail[0].Kept != 1 {
		t.Fatalf("trail kept = %d, want 1", reports.last.SearchTrail[0].Kept)
	}
	if len(ret.queries) != 1 {
		t.Fatalf("searches = %v, want it to stop after the first kept query", ret.queries)
	}
}

func TestSimpleRetrievalRecordsEveryQueryItRan(t *testing.T) {
	ret := &perQueryRetriever{byQuery: map[string][]search.Hit{
		"framing effects on belief":        {simpleHit(11, "book", "River Book")},
		"prior beliefs and wartime cues":   {simpleHit(22, "article", "Cue Article")},
		"experimental evidence on framing": {},
	}}
	mdl := &rewriteAwareModel{rewrite: rewriteJSON, judge: func(string) string { return `{"keep":[]}` }, write: `{"intro":"","works":[]}`}
	reports := &reportMem{}
	svc, _, _ := simpleService(t, mdl, ret, reports)
	if _, err := svc.Start(context.Background(), "owner", nil, false, "Does framing shape belief?", simpleRetrievalMethod); err != nil {
		t.Fatalf("start: %v", err)
	}
	trail := reports.last.SearchTrail
	if len(trail) != 3 {
		t.Fatalf("trail = %+v, want every query tried", trail)
	}
	if trail[0].Hits != 1 || trail[0].Kept != 0 || trail[0].Source != trailSourceRewrite {
		t.Fatalf("first entry = %+v, want one hit, none kept, from the rewrite", trail[0])
	}
	if trail[2].Source != trailSourceRetry {
		t.Fatalf("third entry source = %q, want %q", trail[2].Source, trailSourceRetry)
	}
}

func TestSimpleRetrievalFollowUpGapKeepsTheParentSubjectInSearch(t *testing.T) {
	mem := newMem()
	parent, err := mem.Create(context.Background(), "owner", "How does flooding reshape river towns?", simpleRetrievalMethod, uuid.Nil, nil, 1,
		time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	parent.State = string(Done)
	mem.jobs[parent.ID] = &parent

	hit := simpleHit(11, "article", "Flood Displacement Article")
	hit.Passage = "Women in river towns lost farm income after the flood."
	ret := &subjectRetriever{need: "river towns", hit: hit}
	mdl := &rewriteAwareModel{
		rewrite: `{"queries":["gendered flood displacement","women after displacement","generational flood impacts"]}`,
		judge: func(prompt string) string {
			if strings.Contains(prompt, "Flood Displacement Article") {
				return `{"keep":[{"chunk_id":11,"score":90,"why":"answers"}]}`
			}
			return `{"keep":[]}`
		},
		write: `{"intro":"Flood displacement hit women in river towns [11].","works":[{"chunk_id":11,"text":"The article reports lost farm income for women in river towns [11]."}]}`,
	}
	reports := &keyedReportMem{byJob: map[uuid.UUID]report.Report{
		parent.ID: {
			Question: parent.Question, Summary: "Flooding pushed river towns off the land.",
			Sections: []report.Section{{ID: "River Book", Title: "River Book", Kind: "work"}},
			Sources:  []report.Source{{ChunkID: 22, DocumentID: 22, Title: "River Book", Kind: "book"}},
		},
	}}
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

	staged := "Please address these open questions:\n- They do not compare gendered effects of flood displacement on river towns."
	view, err := svc.StartFollowUp(context.Background(), "owner", FollowUp{Parent: parent.ID, Question: staged})
	if err != nil {
		t.Fatalf("follow up: %v", err)
	}
	if view.State != string(Done) {
		t.Fatalf("state = %s, want done", view.State)
	}
	if len(ret.queries) == 0 {
		t.Fatal("no search ran")
	}
	for _, query := range ret.queries {
		lower := strings.ToLower(query)
		if strings.Contains(lower, "they do not") || strings.Contains(lower, "please address") {
			t.Fatalf("search ran the gap statement: %q", query)
		}
	}
	keptParent := false
	for _, query := range ret.queries {
		if strings.Contains(strings.ToLower(query), "river towns") {
			keptParent = true
			break
		}
	}
	if !keptParent {
		t.Fatalf("searches = %v, want the parent subject kept", ret.queries)
	}
	rep := reports.byJob[view.ID]
	if len(rep.Sections) == 0 || len(rep.Sources) == 0 {
		t.Fatalf("report sections=%d sources=%d, want a cited answer", len(rep.Sections), len(rep.Sources))
	}
	if strings.Contains(rep.Summary, "no passage answered the question") {
		t.Fatalf("summary = %q, want the kept passage used", rep.Summary)
	}
}

func TestSimpleRetrievalKeptPassagesAreCitedWhenWriterReturnsEmpty(t *testing.T) {
	ret := &simpleRetriever{hits: []search.Hit{simpleHit(11, "book", "River Book")}}
	mdl := &rewriteAwareModel{
		rewrite: rewriteJSON,
		judge:   func(string) string { return `{"keep":[{"chunk_id":11,"score":90,"why":"answers"}]}` },
		write:   `{"intro":"","works":[]}`,
	}
	reports := &reportMem{}
	svc, _, turns := simpleService(t, mdl, ret, reports)
	if _, err := svc.Start(context.Background(), "owner", nil, false, "What explains the river?", simpleRetrievalMethod); err != nil {
		t.Fatal(err)
	}
	if len(reports.last.Sections) == 0 || len(reports.last.Sources) == 0 {
		t.Fatalf("sections=%d sources=%d, want the kept passage cited", len(reports.last.Sections), len(reports.last.Sources))
	}
	if strings.Contains(reports.last.Summary, "no passage answered the question") {
		t.Fatalf("summary = %q, want the kept passage used", reports.last.Summary)
	}
	if len(turns.turns) != 1 || len(turns.turns[0].Citations) == 0 {
		t.Fatalf("citations = %+v, want the kept passage", turns.turns)
	}
}

type subjectRetriever struct {
	need    string
	hit     search.Hit
	queries []string
}

func (c *subjectRetriever) Search(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
	c.queries = append(c.queries, req.Query)
	if strings.Contains(strings.ToLower(req.Query), strings.ToLower(c.need)) {
		return search.SearchResponse{Hits: []search.Hit{c.hit}}, nil
	}
	return search.SearchResponse{}, nil
}

func (c *subjectRetriever) Fetch(context.Context, search.FetchRequest) (search.FetchResult, error) {
	return search.FetchResult{}, nil
}

func (c *subjectRetriever) Expand(context.Context, int64) (reading.Unit, error) {
	return reading.Unit{}, nil
}

func (c *subjectRetriever) ExpandWhole(context.Context, int64) (reading.Unit, int, error) {
	return reading.Unit{}, 0, nil
}

func (c *subjectRetriever) ListFacets(context.Context) (search.Facets, error) {
	return search.Facets{}, nil
}

func TestSimpleRetrievalKeepsTwoPassagesPerWork(t *testing.T) {
	first := simpleHit(11, "book", "River Book")
	second := simpleHit(12, "book", "River Book")
	second.Passage = "A second passage about River Book, on another page."
	second.DocumentID = first.DocumentID
	first.ChunkIDs = []int64{11}
	second.ChunkIDs = []int64{12}
	ret := &perQueryRetriever{byQuery: map[string][]search.Hit{
		"framing effects on belief": {first, second},
	}}
	mdl := &rewriteAwareModel{
		rewrite: `{"queries":["framing effects on belief","prior beliefs and wartime cues"]}`,
		judge:   func(string) string { return `{"keep":[{"chunk_id":11,"score":90},{"chunk_id":12,"score":80}]}` },
		write:   `{"intro":"Two points [11][12].","works":[{"chunk_id":11,"text":"One point [11]."},{"chunk_id":12,"text":"Another point [12]."}]}`,
	}
	reports := &reportMem{}
	svc, _, _ := simpleService(t, mdl, ret, reports)
	if _, err := svc.Start(context.Background(), "owner", nil, false, "Does framing shape belief?", simpleRetrievalMethod); err != nil {
		t.Fatalf("start: %v", err)
	}
	if len(reports.last.Sources) != 2 {
		t.Fatalf("sources = %d, want two passages from one work", len(reports.last.Sources))
	}
}
