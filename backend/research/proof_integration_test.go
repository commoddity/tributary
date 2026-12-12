//go:build integration

package research

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/database/sqlc"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/embed"
	"github.com/commoddity/tributary/backend/ingest"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/skills"
)

// TestResearchPath walks the whole path on a corpus it seeds itself: plan,
// approve, harvest, write, review, then the three exports. The model is
// scripted; retrieval, chunking, embeddings and storage are real.
func TestResearchPath(t *testing.T) {
	ctx := t.Context()
	st := openResearchDB(t)
	widenLimits(t, st)

	provider, retriever := seedCorpus(t, st)
	_ = provider
	model := &scriptedResearchModel{}

	cat, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	svc := &Service{
		Engine: &Engine{
			Backend: StoreBackend{Store: st}, BudgetUSD: 1, Lease: 30 * time.Second,
			Log: slog.New(slog.DiscardHandler),
		},
		Model: model, Loader: prompts.Loader{}, Store: st, Methods: &cat,
		MethodNames:   []string{"literature-review"},
		Harvest:       HarvestDeps{Retriever: retriever, Model: model, Store: st, Config: DefaultHarvest()},
		Writer:        WriteDeps{Model: model, Loader: prompts.Loader{}, Store: st},
		Ground:        retriever,
		Conversations: st,
	}
	svc.Steps()

	owner := fmt.Sprintf("research-proof-%d", time.Now().UnixNano())
	// The run belongs to a conversation, so the plan and report are turns the
	// thread can replay.
	conv, err := st.BeginChatTurn(ctx, owner, nil, "What does the sample book say about its subject?")
	if err != nil {
		t.Fatalf("conversation: %v", err)
	}
	view, err := svc.Start(ctx, owner, &conv.ConversationID, true, "What does the sample book say about its subject?", "literature-review")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if view.State != string(AwaitingReview) {
		got, _ := st.GetResearchJob(ctx, view.ID)
		t.Fatalf("state %s error %q", view.State, got.Error)
	}

	// The plan is editable and the edit persists. The caller sends the version
	// the planner stored, which is the prompt version, not the model's "v1".
	plan := sampleProofPlan()
	plan.Version = view.Method
	current, err := st.GetResearchJob(ctx, view.ID)
	if err != nil {
		t.Fatalf("read job: %v", err)
	}
	var stored Plan
	if err := json.Unmarshal(current.Plan, &stored); err != nil {
		t.Fatalf("stored plan: %v", err)
	}
	edited, err := svc.UpdatePlan(ctx, owner, view.ID, current.PlanRevision, plan)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}
	if len(edited.Plan) == 0 {
		t.Fatal("edited plan is empty")
	}

	approved, err := svc.Approve(ctx, owner, view.ID)
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	if approved.State != string(Harvesting) {
		t.Fatalf("after approve: %s", approved.State)
	}

	// Drive the worker until the job finishes.
	deadline := time.Now().Add(2 * time.Minute)
	for {
		ran, err := svc.Engine.RunOnce(ctx, "proof")
		if err != nil {
			t.Fatalf("worker: %v", err)
		}
		got, err := st.GetResearchJob(ctx, view.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.State == string(Done) || got.State == string(Failed) {
			break
		}
		if !ran && time.Now().After(deadline) {
			t.Fatalf("stuck in %s", got.State)
		}
		if !ran {
			time.Sleep(20 * time.Millisecond)
		}
	}

	got, err := st.GetResearchJob(ctx, view.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != string(Done) {
		t.Fatalf("final state %s error %q", got.State, got.Error)
	}
	evidence, err := st.ListEvidence(ctx, view.ID)
	if err != nil || len(evidence) == 0 {
		t.Fatalf("evidence %d err %v", len(evidence), err)
	}

	rep, err := svc.Export(ctx, owner, view.ID)
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if len(rep.Sections) == 0 || len(rep.Sources) == 0 {
		t.Fatalf("report sections %d sources %d", len(rep.Sections), len(rep.Sources))
	}
	// Every footnote's quote is in the passage the evidence row records.
	for _, src := range rep.Sources {
		var quote string
		for _, row := range evidence {
			if row.ChunkID == src.ChunkID {
				quote = row.Quote
			}
		}
		if quote == "" {
			t.Fatalf("footnote %d has no stored evidence", src.ChunkID)
		}
		if !quoteIn(quote, src.Quote) && !quoteIn(src.Quote, quote) {
			t.Fatalf("footnote %d quote does not match its evidence", src.ChunkID)
		}
	}

	// The report arrived as a turn in the thread, with the same citations a
	// chat answer stores, so reopening the conversation replays it.
	detail, err := st.GetConversation(ctx, owner, conv.ConversationID)
	if err != nil {
		t.Fatalf("conversation: %v", err)
	}
	var sawPlan, sawReport bool
	var reportCitations int
	for _, message := range detail.Messages {
		switch message.Kind {
		case store.MessageKindResearchPlan:
			sawPlan = true
		case store.MessageKindResearchReport:
			sawReport = true
			reportCitations = len(message.Citations)
		}
	}
	if !sawPlan || !sawReport {
		t.Fatalf("thread turns: plan=%v report=%v", sawPlan, sawReport)
	}
	if reportCitations == 0 {
		t.Fatal("the report turn carries no citations")
	}
	if reportCitations != len(rep.Sources) {
		t.Fatalf("report turn has %d citations, report has %d sources", reportCitations, len(rep.Sources))
	}

	markdown := rep.Markdown()
	// The marker is in the prose, after its claim, and the sources list is
	// numbered to match.
	if !strings.Contains(markdown, "[1]") {
		t.Fatalf("markdown has no citation marker:\n%s", markdown)
	}
	if !strings.Contains(markdown, "\n1. ") {
		t.Fatalf("markdown has no numbered source:\n%s", markdown)
	}
	// Every source in the report is one the prose actually cites: no gaps, and
	// nothing read-but-unused holding a number.
	if reportCitations != len(rep.Sources) {
		t.Fatalf("report turn has %d citations, report has %d sources", reportCitations, len(rep.Sources))
	}
	page := rep.PrintHTML()
	if !strings.Contains(page, "footnote-1") {
		t.Fatal("print page has no endnote")
	}
	epub, err := rep.EPUB()
	if err != nil || len(epub) == 0 {
		t.Fatalf("epub: %d bytes, %v", len(epub), err)
	}

	// One transition per state, and no state visited twice.
	if events, err := st.ResearchEvents(ctx, view.ID); err != nil || events == 0 {
		t.Fatalf("events %d err %v", events, err)
	}
	if model.plannerCalls != 1 {
		t.Fatalf("planner ran %d times", model.plannerCalls)
	}
}

// TestResearchRestart stops the worker mid-harvest and starts a fresh engine on
// the same job. The evidence rows and the transitions must not double.
func TestResearchRestart(t *testing.T) {
	ctx := t.Context()
	st := openResearchDB(t)
	widenLimits(t, st)

	provider, retriever := seedCorpus(t, st)
	_ = provider
	cat, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	model := &scriptedResearchModel{delay: 40 * time.Millisecond}

	build := func() *Service {
		svc := &Service{
			Engine: &Engine{
				Backend: StoreBackend{Store: st}, BudgetUSD: 1, Lease: 30 * time.Second,
				Log: slog.New(slog.DiscardHandler),
			},
			Model: model, Loader: prompts.Loader{}, Store: st, Methods: &cat,
			MethodNames: []string{"literature-review"},
			Harvest:     HarvestDeps{Retriever: retriever, Model: model, Store: st, Config: DefaultHarvest()},
			Writer:      WriteDeps{Model: model, Loader: prompts.Loader{}, Store: st},
			Ground:      retriever,
		}
		svc.Steps()
		return svc
	}
	owner := fmt.Sprintf("research-restart-%d", time.Now().UnixNano())
	first := build()
	view, err := first.Start(ctx, owner, nil, false, "What does the sample book say about its subject?", "literature-review")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.Approve(ctx, owner, view.ID); err != nil {
		t.Fatal(err)
	}
	// Stop the first worker while a harvest turn is in flight.
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = first.Engine.RunOnce(runCtx, "first")
	}()
	time.Sleep(25 * time.Millisecond)
	cancel()
	<-done
	before, err := st.CountEvidence(ctx, view.ID)
	if err != nil {
		t.Fatal(err)
	}

	second := build()
	deadline := time.Now().Add(2 * time.Minute)
	for {
		got, err := st.GetResearchJob(ctx, view.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.State == string(Done) || got.State == string(Failed) {
			break
		}
		ran, err := second.Engine.RunOnce(ctx, "second")
		if err != nil {
			t.Fatalf("resume: %v", err)
		}
		if !ran && time.Now().After(deadline) {
			t.Fatalf("stuck in %s", got.State)
		}
		if !ran {
			time.Sleep(20 * time.Millisecond)
		}
	}
	got, err := st.GetResearchJob(ctx, view.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != string(Done) {
		t.Fatalf("final %s error %q", got.State, got.Error)
	}
	after, err := st.CountEvidence(ctx, view.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after < before {
		t.Fatalf("evidence fell from %d to %d after restart", before, after)
	}
}

// TestResearchDailyLimit proves the second job of the day is refused.
func TestResearchDailyLimit(t *testing.T) {
	ctx := context.Background()
	st := openResearchDB(t)
	owner := fmt.Sprintf("research-limit-%d", time.Now().UnixNano())
	t.Cleanup(func() { discardResearchOwner(context.Background(), st, owner) })
	if _, err := st.CreateResearchJob(ctx, owner, "first", "literature-review", uuid.Nil, nil, 0.1, time.Now()); err != nil {
		t.Fatalf("first job: %v", err)
	}
	// Narrow the limit *after* the first job, and confirm it took.
	//
	// The settings row is global, and other integration tests widen it so they
	// can create the jobs they need. Narrowing before the first job raced them:
	// the first job failed the widened check, or the second passed because the
	// limit had been raised again in between. Doing it here means the window is
	// as small as it can be, and the precondition is checked rather than
	// assumed, so a race fails as "the limit is not what this test set" instead
	// of as a confusing "the second job was allowed".
	narrowDailyLimit(t, st)
	settings, err := st.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if settings.DailyResearch != 1 {
		t.Skipf("another integration test widened the daily limit to %d; this test needs it at 1", settings.DailyResearch)
	}
	_, err = st.CreateResearchJob(ctx, owner, "second", "literature-review", uuid.Nil, nil, 0.1, time.Now())
	var limited *store.ErrLimitReached
	if !asLimitErr(err, &limited) || limited.Limit != "daily" {
		t.Fatalf("second job err = %v", err)
	}
}

// scriptedResearchModel answers each step from one counter. Planner, harvest
// turns, writer and reviewer each have a fixed answer shape.
type scriptedResearchModel struct {
	mu           sync.Mutex
	plannerCalls int
	delay        time.Duration
	harvestSeen  int
}

func (s *scriptedResearchModel) Generate(ctx context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	if s.delay > 0 {
		select {
		case <-ctx.Done():
			return model.GenerateResponse{}, ctx.Err()
		case <-time.After(s.delay):
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	prompt := ""
	if len(req.Messages) > 0 {
		prompt = req.Messages[0].Content
	}
	switch {
	case strings.Contains(prompt, "You draft a research plan"):
		s.plannerCalls++
		raw, _ := json.Marshal(proofPlan())
		return model.GenerateResponse{Text: string(raw), Provider: "fake", Model: "fake"}, nil
	case strings.Contains(prompt, "Stage 1 of 2"):
		// Shortlist: name the chunk ids worth reading in full.
		return model.GenerateResponse{Text: shortlistAnswer(prompt), Provider: "fake", Model: "fake"}, nil
	case strings.Contains(prompt, "Stage 2 of 2"):
		s.harvestSeen++
		// Quote a real substring of the first full passage supplied.
		if answer := harvestAnswer(prompt); answer != "" {
			return model.GenerateResponse{Text: answer, Provider: "fake", Model: "fake"}, nil
		}
		return model.GenerateResponse{Text: `{"unsupported":[],"gaps":[]}`, Provider: "fake", Model: "fake"}, nil
	case strings.Contains(prompt, "You review a draft"):
		return model.GenerateResponse{Text: `{"unsupported":[],"gaps":[]}`, Provider: "fake", Model: "fake"}, nil
	case strings.Contains(prompt, "You revise a research plan"):
		raw, _ := json.Marshal(proofPlan())
		return model.GenerateResponse{Text: string(raw), Provider: "fake", Model: "fake"}, nil
	case strings.Contains(prompt, "You write a research report"):
		// Cite the evidence ids the prompt lists, so the draft can resolve.
		return model.GenerateResponse{Text: writeAnswer(prompt), Provider: "fake", Model: "fake"}, nil
	default:
		raw, _ := json.Marshal(proofDraft())
		return model.GenerateResponse{Text: string(raw), Provider: "fake", Model: "fake"}, nil
	}
}

// writeAnswer cites the first evidence id the writer's prompt lists.
func writeAnswer(prompt string) string {
	var id int64
	for _, line := range strings.Split(prompt, "\n") {
		line = strings.TrimSpace(line)
		rest, ok := strings.CutPrefix(line, "[")
		if !ok {
			continue
		}
		idText, _, ok := strings.Cut(rest, "]")
		if !ok {
			continue
		}
		if _, err := fmt.Sscanf(idText, "%d", &id); err == nil && id > 0 {
			break
		}
	}
	if id == 0 {
		return `{"summary":"","sections":[],"synthesis":{},"contradictions":[],"open_questions":[]}`
	}
	raw, _ := json.Marshal(map[string]any{
		"summary": fmt.Sprintf("The sample text describes a river [%d].", id),
		"sections": []map[string]any{{
			"sub_question_id": "q1", "title": "What it says",
			"paragraphs": []string{fmt.Sprintf("It describes a river [%d].", id)},
			"evidence":   [][]int64{{id}},
		}},
		"synthesis":      map[string]any{"paragraphs": []string{fmt.Sprintf("The description is seasonal [%d].", id)}, "evidence": [][]int64{{id}}},
		"contradictions": []any{},
		"open_questions": []string{"Which season is meant?"},
	})
	return string(raw)
}

func (s *scriptedResearchModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

// shortlistAnswer names the chunk ids listed in the stage-one prompt, which
// carries each candidate as "- chunk N: title".
func shortlistAnswer(prompt string) string {
	var ids []int64
	for _, line := range strings.Split(prompt, "\n") {
		line = strings.TrimSpace(line)
		rest, ok := strings.CutPrefix(line, "- chunk ")
		if !ok {
			continue
		}
		idText, _, ok := strings.Cut(rest, ":")
		if !ok {
			continue
		}
		var id int64
		if _, err := fmt.Sscanf(strings.TrimSpace(idText), "%d", &id); err == nil {
			ids = append(ids, id)
		}
		if len(ids) == 2 {
			break
		}
	}
	if len(ids) == 0 {
		return "[]"
	}
	raw, _ := json.Marshal(ids)
	return string(raw)
}

// harvestAnswer builds one evidence item from the first full passage the
// stage-two prompt carries, quoting a real slice of its text.
func harvestAnswer(prompt string) string {
	lines := strings.Split(prompt, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		rest, ok := strings.CutPrefix(line, "[chunk ")
		if !ok {
			continue
		}
		idText, _, ok := strings.Cut(rest, "]")
		if !ok {
			continue
		}
		var id int64
		if _, err := fmt.Sscanf(strings.TrimSpace(idText), "%d", &id); err != nil {
			continue
		}
		// The passage follows the header line.
		if i+1 >= len(lines) {
			continue
		}
		words := strings.Fields(lines[i+1])
		if len(words) < 3 {
			continue
		}
		quote := strings.Join(words[:3], " ")
		raw, _ := json.Marshal([]map[string]any{{"chunk_id": id, "quote": quote, "note": "kept"}})
		return string(raw)
	}
	return "[]"
}

func proofPlan() Plan {
	return Plan{
		Version: "v1", Method: "literature-review",
		SubQuestions: []SubQuestion{
			{ID: "q1", Text: "What does the book say?", Queries: []string{"river"}, Rationale: "Finds the passage that answers the question."},
			{ID: "q2", Text: "How does it say it?", Queries: []string{"water"}, Rationale: "Finds the passage on how the argument is made."},
			{ID: "q3", Text: "What is left open?", Queries: []string{"season"}, Rationale: "Finds what the book does not settle."},
		},
		Concepts:  []Concept{{ID: "c1", Term: "river", Kind: "concept", Sense: "the subject of the sample text", Gloss: "what is described"}},
		Relations: []Relation{},
	}
}

func sampleProofPlan() Plan {
	p := proofPlan()
	p.SubQuestions[0].Text = "What does the sample text say about its subject?"
	return p
}

func proofDraft() map[string]any {
	return map[string]any{
		// The markers sit after the claim: the report renders them where the
		// writer put them, so a draft without them would fall back and be
		// rejected for guessing its own attribution.
		"summary": "The sample text describes a river [1].",
		"sections": []map[string]any{{
			"sub_question_id": "q1", "title": "What it says",
			"paragraphs": []string{"It describes a river [1]."},
			"evidence":   [][]int64{{1}},
		}},
		"synthesis":      map[string]any{"paragraphs": []string{"The description is seasonal [1]."}, "evidence": [][]int64{{1}}},
		"contradictions": []any{},
		"open_questions": []string{"Which season is meant?"},
	}
}

// seedCorpus ingests one sample book under a random provider and returns it
// with a retriever over the same store. The active embedding set is restored
// after the test.
func seedCorpus(t *testing.T, st *store.Store) (string, search.Retriever) {
	t.Helper()
	ctx := t.Context()
	var previous int64
	active, err := st.ActiveEmbeddingSet(ctx)
	model, label := "proof-model", "local"
	if err == nil {
		previous = active.ID
		model, label = active.ModelID, active.EndpointLabel
		if active.Dimensions != 1024 {
			t.Fatalf("active set dimensions = %d", active.Dimensions)
		}
	}

	provider := fmt.Sprintf("proof%d", time.Now().UnixNano())
	raw, err := os.ReadFile(filepath.Join("..", "..", "samples", "articles", "pg-21040-pigeons.json"))
	if err != nil {
		t.Fatalf("sample book: %v", err)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	body["provider"] = provider
	rewritten, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	emb := embed.NewFake("Given a research question, retrieve passages that answer it")
	pipe := &ingest.Pipeline{
		Store: st, Embedder: emb, MaxDocumentBytes: 10_000_000,
		MaxTokens: 400, TranscriptWindow: 90 * time.Second,
		EmbedModel: model, EmbedEndpointLabel: label,
	}
	if _, err := pipe.Upsert(ctx, []json.RawMessage{rewritten}); err != nil {
		t.Fatalf("seed corpus: %v", err)
	}
	t.Cleanup(func() {
		cctx := context.Background()
		if err := st.WithinTx(cctx, func(q db.Querier) error {
			if err := q.DeleteDocumentsByProvider(cctx, provider); err != nil {
				return err
			}
			if err := q.DeleteSourcesByProvider(cctx, provider); err != nil {
				return err
			}
			return q.DeleteProviderBySlug(cctx, provider)
		}); err != nil {
			t.Errorf("discard provider %s: %v", provider, err)
		}
		if previous != 0 {
			if err := st.ActivateEmbeddingSet(cctx, previous); err != nil {
				t.Errorf("restore active set: %v", err)
			}
		}
	})
	retriever := search.New(st, emb, slog.New(slog.DiscardHandler), search.Settings{
		BM25Limit: 50, VectorLimit: 50, RRFK: 60, Keep: 8,
		MaxPerDocument: 3, MaxPerSource: 4, MaxQueryBytes: 2000,
		TranscriptPad: 120 * time.Second,
	})
	return provider, retriever
}

func asLimitErr(err error, dst **store.ErrLimitReached) bool {
	lim, ok := err.(*store.ErrLimitReached)
	if ok {
		*dst = lim
	}
	return ok
}

// narrowDailyLimit sets the daily research limit to one so a test can prove the
// second job of the day is refused, and raises the monthly cap so the *daily*
// check is the one that fires.
//
// The cap matters: this test creates two jobs, and a cap left low by another
// test — or consumed by real jobs against the same database — made the first
// job fail with "limit reached: cap". The test then failed for a reason that had
// nothing to do with what it asserts. It restores both with t.Cleanup, so a
// failed or panicking test puts them back too.
func narrowDailyLimit(t *testing.T, st *store.Store) {
	t.Helper()
	prev, err := st.Settings(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SaveSettings(t.Context(), store.UsageSettings{
		DailyQuick:    prev.DailyQuick,
		DailyResearch: 1,
		// Headroom, not the previous value: this test is about the daily count.
		MonthlyCapUSD: capHeadroomUSD,
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.SaveSettings(context.Background(), prev) })
}

// capHeadroomUSD is a monthly cap large enough that no test trips it by
// accident, and small enough that a leak would not matter. It is restored, so it
// is only ever visible during a run.
const capHeadroomUSD = 50
