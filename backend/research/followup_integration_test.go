//go:build integration

package research

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/skills"
)

// followUpModel answers the report writer and the clarification prompt from the
// evidence the prompt carries, so both paths run against real stored text.
type followUpModel struct {
	mu       sync.Mutex
	clarifyQ string
	plans    int
}

func (m *followUpModel) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	prompt := ""
	if len(req.Messages) > 0 {
		prompt = req.Messages[0].Content
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	switch {
	case strings.Contains(prompt, "You answer one question about a finished research report"):
		m.clarifyQ = questionOf(prompt)
		// Cite the first numbered passage the prompt supplied, quoting its opening so
		// the quote check has something real to verify.
		id, text := firstPassage(prompt)
		if id == 0 {
			// No evidence at all: the answer must abstain, and this is what a model
			// that ignores the rule writes. The code drops it.
			return model.GenerateResponse{Text: "Rupture is a term from geology.", Provider: "fake", Model: "fake"}, nil
		}
		quote := firstSentence(text)
		raw, _ := json.Marshal(fmt.Sprintf("The report uses the word for %s [%d].", quote, id))
		return model.GenerateResponse{Text: string(raw), Provider: "fake", Model: "fake"}, nil
	case strings.Contains(prompt, "You draft a research plan"):
		m.plans++
		raw, _ := json.Marshal(proofPlan())
		return model.GenerateResponse{Text: string(raw), Provider: "fake", Model: "fake"}, nil
	case strings.Contains(prompt, "Stage 1 of 2"):
		return model.GenerateResponse{Text: shortlistAnswer(prompt), Provider: "fake", Model: "fake"}, nil
	case strings.Contains(prompt, "Stage 2 of 2"):
		if a := harvestAnswer(prompt); a != "" {
			return model.GenerateResponse{Text: a, Provider: "fake", Model: "fake"}, nil
		}
		return model.GenerateResponse{Text: `[]`, Provider: "fake", Model: "fake"}, nil
	case strings.Contains(prompt, "You review a draft"):
		return model.GenerateResponse{Text: `{"unsupported":[],"gaps":[]}`, Provider: "fake", Model: "fake"}, nil
	case strings.Contains(prompt, "You write a research report"):
		return model.GenerateResponse{Text: writeAnswer(prompt), Provider: "fake", Model: "fake"}, nil
	default:
		raw, _ := json.Marshal(proofDraft())
		return model.GenerateResponse{Text: string(raw), Provider: "fake", Model: "fake"}, nil
	}
}

func (m *followUpModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

// questionOf reads the question a clarification prompt ends with.
func questionOf(prompt string) string {
	if i := strings.Index(prompt, "## Question"); i >= 0 {
		return strings.TrimSpace(prompt[i+len("## Question"):])
	}
	return ""
}

// firstPassage returns the id and text of the first "[n] title" block a prompt lists.
func firstPassage(prompt string) (int, string) {
	lines := strings.Split(prompt, "\n")
	for i, line := range lines {
		trim := strings.TrimSpace(line)
		rest, ok := strings.CutPrefix(trim, "[")
		if !ok {
			continue
		}
		idText, _, ok := strings.Cut(rest, "]")
		if !ok {
			continue
		}
		var id int
		if _, err := fmt.Sscanf(idText, "%d", &id); err != nil || id <= 0 {
			continue
		}
		// The passage text follows the heading and its provenance label.
		var body []string
		for _, next := range lines[i+1:] {
			if strings.TrimSpace(next) == "" && len(body) > 0 {
				break
			}
			if strings.HasPrefix(strings.TrimSpace(next), "[") || strings.HasPrefix(strings.TrimSpace(next), "## ") {
				break
			}
			body = append(body, next)
		}
		return id, strings.Join(body, " ")
	}
	return 0, ""
}

// firstSentence is the opening sentence of a passage, which is a real substring.
func firstSentence(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if i := strings.IndexAny(text, ".!?"); i > 0 {
		return text[:i+1]
	}
	if len(text) > 120 {
		return text[:120]
	}
	return text
}

// TestFollowUpPaths is the F10 proof: a finished report is clarified from its own
// evidence, and the same report is continued by research further with no checkpoint.
// Retrieval, storage and the report writer are real; the model is scripted.
func TestFollowUpPaths(t *testing.T) {
	ctx := t.Context()
	st := openResearchDB(t)
	widenLimits(t, st)

	provider, retriever := seedCorpus(t, st)
	_ = provider
	mdl := &followUpModel{}
	cat, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	svc := &Service{
		Engine: &Engine{
			Backend: StoreBackend{Store: st}, BudgetUSD: 1, Lease: 30 * time.Second,
			Log: slog.New(slog.DiscardHandler),
		},
		Model: mdl, Loader: prompts.Loader{}, Store: st, Methods: &cat,
		MethodNames:   []string{"literature-review"},
		Harvest:       HarvestDeps{Retriever: retriever, Model: mdl, Store: st, Config: DefaultHarvest()},
		Writer:        WriteDeps{Model: mdl, Loader: prompts.Loader{}, Store: st},
		Ground:        retriever,
		Conversations: st,
		Clarifier: CorpusClarifier{
			Store: st, Prompts: prompts.Loader{},
			Engine: clarify.NewEngine(retriever, nil, slog.New(slog.DiscardHandler), 12),
		},
	}
	svc.Steps()
	// The clarifier's engine answers, so give it the scripted model through a chain.
	svc.Clarifier.Engine.Chain = chainOf(mdl)

	owner := fmt.Sprintf("f10-proof-%d", time.Now().UnixNano())
	cleanOwner(t, st, owner)
	conv, err := st.BeginChatTurn(ctx, owner, nil, "What does the sample book say about its subject?")
	if err != nil {
		t.Fatalf("conversation: %v", err)
	}
	view, err := svc.Start(ctx, owner, &conv.ConversationID, true, "What does the sample book say about its subject?", "literature-review")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if view.State != string(AwaitingReview) {
		t.Fatalf("state %s", view.State)
	}
	if _, err := svc.Approve(ctx, owner, view.ID); err != nil {
		t.Fatalf("approve: %v", err)
	}
	driveToDone(t, ctx, svc, st, view.ID)

	// --- Path 1: a clarification answers from the report's evidence. ---
	var convID uuid.UUID
	convID = conv.ConversationID
	var events []clarify.Event
	err = svc.Clarify(ctx, owner, view.ID, "What does rupture mean in this context?", func(ev clarify.Event) error {
		events = append(events, ev)
		return nil
	})
	if err != nil {
		t.Fatalf("clarify: %v", err)
	}
	var text strings.Builder
	var cites int
	for _, ev := range events {
		switch ev.Type {
		case clarify.EventToken:
			text.WriteString(ev.Text)
		case clarify.EventCitation:
			cites++
		}
	}
	if cites == 0 {
		t.Fatalf("no citation survived: %q", text.String())
	}
	if strings.Contains(text.String(), "geology") {
		t.Fatal("an answer with no valid citation was printed")
	}
	// It created no job: the thread's job count is unchanged.
	jobs, err := st.ListResearchJobs(ctx, owner, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 {
		t.Fatalf("a clarification created a job: %d jobs", len(jobs))
	}
	// The answer is a turn in the same thread, and its citation resolves.
	detail, err := st.GetConversation(ctx, owner, convID)
	if err != nil {
		t.Fatal(err)
	}
	var clarifyTurn bool
	for _, m := range detail.Messages {
		if m.Role != "assistant" || len(m.Citations) == 0 {
			continue
		}
		for _, c := range m.Citations {
			if c.Quote != "" {
				clarifyTurn = true
			}
		}
	}
	if !clarifyTurn {
		t.Fatalf("the clarification left no cited turn in the thread: %d messages", len(detail.Messages))
	}

	// --- Path 2: research further continues the report with no checkpoint. ---
	before := mdl.plans
	next, err := svc.StartFollowUp(ctx, owner, view.ID, "Widen this to the reception", "", nil)
	if err != nil {
		t.Fatalf("follow up: %v", err)
	}
	if next.ID == view.ID {
		t.Fatal("the follow-up reused the parent's job")
	}
	if next.State == string(AwaitingReview) {
		t.Fatal("a follow-up stopped at the checkpoint")
	}
	if next.Method != view.Method {
		t.Fatalf("method = %q, want the inherited %q", next.Method, view.Method)
	}
	if mdl.plans <= before {
		t.Fatal("the follow-up was not planned")
	}
	parent, err := st.GetResearchJob(ctx, next.ID)
	if err != nil {
		t.Fatal(err)
	}
	if parent.FollowUpOf != view.ID {
		t.Fatalf("follow_up_of = %s, want %s", parent.FollowUpOf, view.ID)
	}
	driveToDone(t, ctx, svc, st, next.ID)

	// Its report lands as a new turn in the same thread.
	after, err := st.GetConversation(ctx, owner, convID)
	if err != nil {
		t.Fatal(err)
	}
	var reports int
	for _, m := range after.Messages {
		if m.Role == "assistant" && m.Kind == store.MessageKindResearchReport {
			reports++
		}
	}
	if reports < 2 {
		t.Fatalf("the follow-up wrote no report turn: %d reports", reports)
	}
}

// abstainModel answers every clarification with a confident sentence and no citation,
// which is what a model does when it ignores the evidence rule. The code must replace
// that with the abstention rather than print it.
type abstainModel struct{}

func (abstainModel) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	prompt := ""
	if len(req.Messages) > 0 {
		prompt = req.Messages[0].Content
	}
	if strings.Contains(prompt, "You answer one question about a finished research report") {
		return model.GenerateResponse{
			Text: "Rupture is a geological term for a break in rock.", Provider: "fake", Model: "fake",
		}, nil
	}
	return model.GenerateResponse{Text: `{}`, Provider: "fake", Model: "fake"}, nil
}

func (abstainModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

// TestClarificationAbstainsWithoutACitedClaim is Success 3: a report whose works cannot
// answer the question gets the abstention, not an uncited answer from the model's own
// knowledge. The claim is fluent and plausible, which is exactly why the code check has
// to catch it.
func TestClarificationAbstainsWithoutACitedClaim(t *testing.T) {
	ctx := t.Context()
	st := openResearchDB(t)
	widenLimits(t, st)

	_, retriever := seedCorpus(t, st)
	owner := fmt.Sprintf("f10-abstain-%d", time.Now().UnixNano())
	job, err := st.CreateResearchJob(ctx, owner, "q", "literature-review", uuid.Nil, nil, 0.1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	cleanOwner(t, st, owner)
	conv, err := st.StartResearchThread(ctx, owner, "q")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.LinkResearchJob(ctx, job.ID, conv); err != nil {
		t.Fatal(err)
	}
	// One stored report citing one real chunk, so there is evidence to cite and the
	// model still refuses to cite it.
	resp, err := retriever.Search(ctx, searchRequestForEvidence())
	if err != nil || len(resp.Hits) == 0 {
		t.Fatalf("no chunk to cite: %v", err)
	}
	rep := report.Report{Question: "q", Sources: []report.Source{{
		ChunkID: resp.Hits[0].ChunkIDs[0], DocumentID: resp.Hits[0].DocumentID,
		Title: resp.Hits[0].Title, Kind: string(resp.Hits[0].Kind),
	}}}
	if err := st.SaveReport(ctx, job.ID, 1, rep, "test", "test"); err != nil {
		t.Fatal(err)
	}

	c := CorpusClarifier{
		Store: st, Prompts: prompts.Loader{},
		Engine: clarify.NewEngine(retriever, chainOf(abstainModel{}), slog.New(slog.DiscardHandler), 12),
	}
	var text strings.Builder
	if err := c.Clarify(ctx, owner, job.ID, "What does rupture mean?", func(ev clarify.Event) error {
		if ev.Type == clarify.EventToken {
			text.WriteString(ev.Text)
		}
		return nil
	}); err != nil {
		t.Fatalf("clarify: %v", err)
	}
	if strings.Contains(text.String(), "geological") {
		t.Fatalf("an uncited answer was printed: %q", text.String())
	}
	if !strings.Contains(text.String(), "No passage") {
		t.Fatalf("the answer did not abstain: %q", text.String())
	}
}

// chainOf wraps a model for the clarification engine.
func chainOf(m model.Model) *model.Chain {
	hop := model.Hop{Provider: "fake", Model: "fake", Caller: modelCaller{m: m}}
	return &model.Chain{Chat: []model.Hop{hop}, Utility: []model.Hop{hop}}
}

type modelCaller struct{ m model.Model }

func (c modelCaller) Generate(ctx context.Context, _ string, req model.GenerateRequest) (model.GenerateResponse, error) {
	return c.m.Generate(ctx, req)
}

func (c modelCaller) Stream(ctx context.Context, _ string, req model.GenerateRequest) (model.Stream, error) {
	return c.m.Stream(ctx, req)
}

// searchRequestForEvidence is the unscoped search that finds any stored chunk.
func searchRequestForEvidence() search.SearchRequest {
	return search.SearchRequest{Query: "river", Limit: 5, ProseOnly: true}
}

// cleanOwner removes every row a test created for one subject, in dependency order.
//
// The shared database is why this matters: a job left in planning is runnable, so a
// later test's `RunOnce` claims it and counts a planner call against itself. Events and
// effects have no cascade, so deleting the job first silently fails and leaves the
// subject behind — which is how this was found.
func cleanOwner(t *testing.T, st *store.Store, owner string) {
	t.Helper()
	t.Cleanup(func() {
		cctx := context.Background()
		for _, stmt := range []string{
			"DELETE FROM research_events WHERE job_id IN (SELECT id FROM research_jobs WHERE owner_subject = $1)",
			"DELETE FROM research_effects WHERE job_id IN (SELECT id FROM research_jobs WHERE owner_subject = $1)",
			"DELETE FROM usage_reservations WHERE subject = $1",
			"DELETE FROM usage_events WHERE subject = $1",
			"DELETE FROM conversations WHERE owner_subject = $1",
			"DELETE FROM research_jobs WHERE owner_subject = $1",
		} {
			if _, err := st.ExecForTest(cctx, stmt, owner); err != nil {
				t.Errorf("clean up %q: %v", stmt, err)
			}
		}
	})
}

// driveToDone runs the worker until one job reaches a terminal state.
func driveToDone(t *testing.T, ctx context.Context, svc *Service, st *store.Store, id uuid.UUID) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Minute)
	for {
		// RunJob, not RunOnce: RunOnce claims the oldest runnable job in the shared
		// database, so it stepped another test's job and was counted against this one.
		if _, err := svc.Engine.RunJob(ctx, "proof", id); err != nil {
			t.Fatalf("worker: %v", err)
		}
		got, err := st.GetResearchJob(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if got.State == string(Done) || got.State == string(Failed) {
			if got.State != string(Done) {
				t.Fatalf("job %s ended %s: %s", id, got.State, got.Error)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("job %s stuck in %s", id, got.State)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
