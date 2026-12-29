package research

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/report"
)

type bundleStore struct {
	detail   store.ConversationDetail
	jobs     []store.ResearchJob
	evidence []store.EvidenceRow
	reports  []store.ReportRevision
	events   []store.EventRow
	trace    []store.TraceEvent
	texts    map[int64]string
	usage    []store.JobUsage
	err      error
}

func (b *bundleStore) UsageByJob(context.Context, uuid.UUID) ([]store.JobUsage, error) {
	return b.usage, b.err
}

func (b *bundleStore) GetConversation(_ context.Context, _ string, id uuid.UUID) (store.ConversationDetail, error) {
	if b.err != nil {
		return store.ConversationDetail{}, b.err
	}
	if id != b.detail.ID {
		return store.ConversationDetail{}, store.ErrConversationNotFound
	}
	return b.detail, nil
}

func (b *bundleStore) ConversationResearchJobs(context.Context, uuid.UUID) ([]store.ResearchJob, error) {
	return b.jobs, b.err
}

func (b *bundleStore) ListEvidence(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	return b.evidence, b.err
}

func (b *bundleStore) ChunkTextsByID(context.Context, []int64) (map[int64]string, error) {
	return b.texts, b.err
}

func (b *bundleStore) ReportRevisions(context.Context, uuid.UUID) ([]store.ReportRevision, error) {
	return b.reports, b.err
}

func (b *bundleStore) ResearchEventRows(context.Context, uuid.UUID) ([]store.EventRow, error) {
	return b.events, b.err
}

func (b *bundleStore) ListTrace(context.Context, uuid.UUID) ([]store.TraceEvent, error) {
	return b.trace, b.err
}

func newBundleService(st *checkpointStore) *Service {
	return &Service{
		Engine:      &Engine{BudgetUSD: 0.25, Lease: 30 * time.Second},
		Store:       st,
		Harvest:     HarvestDeps{SkipRerank: true},
		MethodNames: []string{"literature-review"},
	}
}

type checkpointStore struct{ bundleStore }

func (c *checkpointStore) ListResearchJobs(context.Context, string, int) ([]store.ResearchSummary, error) {
	return nil, nil
}

func (c *checkpointStore) UpdateResearchPlan(context.Context, uuid.UUID, int, []byte, string) (store.ResearchJob, error) {
	return store.ResearchJob{}, nil
}

func TestDebugBundle_carriesEveryPartOfTheRun(t *testing.T) {
	id := uuid.New()
	job := store.ResearchJob{
		ID: id, Question: "what happened", State: string(Done), Method: "literature-review",
		Plan: []byte(`{"sub_questions":[]}`), PlanRevision: 3, BudgetUSD: 0.25, SpendUSD: 0.11,
	}
	st := &checkpointStore{bundleStore{
		detail: store.ConversationDetail{
			ConversationSummary: store.ConversationSummary{ID: id, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
			Messages: []store.ConversationMessage{{
				ID: uuid.New(), Role: "user", Kind: store.MessageKindChat, Content: "what happened",
			}},
		},
		jobs:     []store.ResearchJob{job},
		evidence: []store.EvidenceRow{{ChunkID: 7, SubQuestion: "sq1", Quote: "a span"}},
		texts:    map[int64]string{7: "the whole passage"},
		reports: []store.ReportRevision{{
			Revision: 1, Markdown: "# a report", WriteVersion: "v8",
			Report: report.Report{Summary: "a summary"},
		}},
		events: []store.EventRow{{Sequence: 1, FromState: "planning", ToState: "harvesting"}},
		trace:  []store.TraceEvent{{ID: 1, Stage: "planning", Kind: "plan", Payload: json.RawMessage(`{"prompt":"p"}`)}},
	}}
	svc := newBundleService(st)

	bundle, err := svc.DebugBundle(context.Background(), "dev", id)
	if err != nil {
		t.Fatalf("DebugBundle: %v", err)
	}
	if bundle.Meta.Conversation != id.String() || bundle.Meta.Knobs.JobBudgetUSD != 0.25 {
		t.Fatalf("meta = %+v", bundle.Meta)
	}
	if len(bundle.Conversation.Messages) != 1 || bundle.Conversation.Messages[0].Content != "what happened" {
		t.Fatalf("messages = %+v", bundle.Conversation.Messages)
	}
	if len(bundle.Jobs) != 1 {
		t.Fatalf("jobs = %d", len(bundle.Jobs))
	}
	got := bundle.Jobs[0]
	if len(got.Evidence) != 1 || got.Evidence[0].FullText != "the whole passage" {
		t.Fatalf("evidence did not carry the chunk body: %+v", got.Evidence)
	}
	if len(got.Reports) != 1 || got.Reports[0].Markdown != "# a report" || got.Reports[0].Report.Question != job.Question {
		t.Fatalf("reports = %+v", got.Reports)
	}
	if len(got.Events) != 1 || len(got.Trace) != 1 {
		t.Fatalf("events = %d trace = %d", len(got.Events), len(got.Trace))
	}
	if len(bundle.Prompts) == 0 {
		t.Fatal("prompts are missing, so the bundle cannot show what the model was told")
	}
	for _, p := range bundle.Prompts {
		if p.Text == "" || p.Version == "" {
			t.Fatalf("prompt %q is empty: %+v", p.File, p)
		}
	}
}

func TestDebugBundle_recordsThePromptVersionsTheJobUsed(t *testing.T) {
	id := uuid.New()
	job := store.ResearchJob{
		ID: id, Question: "what happened", State: string(Done), Method: "literature-review",
		Plan: []byte(`{"version":"v12","sub_questions":[]}`),
	}
	st := &checkpointStore{bundleStore{
		detail: store.ConversationDetail{ConversationSummary: store.ConversationSummary{ID: id}},
		jobs:   []store.ResearchJob{job},
		reports: []store.ReportRevision{{
			Revision: 1, Markdown: "# a report", WriteVersion: "v7", ReviewVersion: "v1",
			Report: report.Report{Summary: "a summary"},
		}},
	}}
	svc := newBundleService(st)

	bundle, err := svc.DebugBundle(context.Background(), "dev", id)
	if err != nil {
		t.Fatalf("DebugBundle: %v", err)
	}
	got := bundle.Jobs[0].PromptVersions
	if got[writePromptFile] != "v7" {
		t.Fatalf("write version = %q, want the v7 this job recorded", got[writePromptFile])
	}
	if got[planPromptFile] != "v12" {
		t.Fatalf("plan version = %q, want the v12 this job recorded", got[planPromptFile])
	}

	current, _ := prompts.Loader{}.Version(writePromptFile)
	if current == "" {
		t.Fatal("the binary reports no write prompt version")
	}
	if current == got[writePromptFile] {
		t.Skip("binary and run agree, so this bundle cannot show the mismatch")
	}
	t.Logf("the run used %s and the binary now carries %s: a reader who assumed prompts[] was what ran would be wrong",
		got[writePromptFile], current)
}

func TestDebugBundle_attributesTheSimplePromptsAndCarriesThem(t *testing.T) {
	id := uuid.New()
	job := store.ResearchJob{
		ID: id, Question: "what happened", State: string(Done), Method: simpleRetrievalMethod,
	}
	st := &checkpointStore{bundleStore{
		detail: store.ConversationDetail{ConversationSummary: store.ConversationSummary{ID: id}},
		jobs:   []store.ResearchJob{job},
		reports: []store.ReportRevision{{
			Revision: 1, Markdown: "# a report", WriteVersion: "v2",
			Report: report.Report{
				Summary: "a summary",
				SearchTrail: []report.SearchTrailEntry{
					{Query: "framing effects on belief", Hits: 4, Kept: 1, Source: "rewrite"},
				},
			},
		}},
	}}
	svc := newBundleService(st)

	bundle, err := svc.DebugBundle(context.Background(), "dev", id)
	if err != nil {
		t.Fatalf("DebugBundle: %v", err)
	}
	got := bundle.Jobs[0].PromptVersions
	if got[simpleWritePromptFile] != "v2" {
		t.Fatalf("simple write version = %q, want v2 under %s", got[simpleWritePromptFile], simpleWritePromptFile)
	}
	if _, ok := got[writePromptFile]; ok {
		t.Fatalf("simple-retrieval attributed its write to %s: %v", writePromptFile, got)
	}
	if len(bundle.Jobs[0].Reports) != 1 || len(bundle.Jobs[0].Reports[0].Report.SearchTrail) != 1 {
		t.Fatalf("search trail = %+v, want the query the simple-retrieval report stored", bundle.Jobs[0].Reports)
	}
	if bundle.Jobs[0].Reports[0].Report.SearchTrail[0].Query != "framing effects on belief" {
		t.Fatalf("search trail query = %q", bundle.Jobs[0].Reports[0].Report.SearchTrail[0].Query)
	}
	seen := map[string]bool{}
	for _, p := range bundle.Prompts {
		if p.Text != "" {
			seen[p.File] = true
		}
	}
	for _, name := range []string{simpleWritePromptFile, simpleJudgePromptFile} {
		if !seen[name] {
			t.Fatalf("bundle prompts omit %s", name)
		}
	}
}

func TestDebugBundle_omitsTheParentOfAFirstQuestion(t *testing.T) {
	id, parent := uuid.New(), uuid.New()
	st := &checkpointStore{bundleStore{
		detail: store.ConversationDetail{ConversationSummary: store.ConversationSummary{ID: id}},
		jobs: []store.ResearchJob{
			{ID: parent, Question: "the first question"},
			{ID: uuid.New(), Question: "widen it", FollowUpOf: parent},
		},
	}}
	svc := newBundleService(st)

	bundle, err := svc.DebugBundle(context.Background(), "dev", id)
	if err != nil {
		t.Fatalf("DebugBundle: %v", err)
	}
	raw, err := json.Marshal(bundle.Jobs)
	if err != nil {
		t.Fatal(err)
	}
	var jobs []map[string]any
	if err := json.Unmarshal(raw, &jobs); err != nil {
		t.Fatal(err)
	}
	if _, ok := jobs[0]["follow_up_of"]; ok {
		t.Fatalf("a first question carried a parent: %s", raw)
	}
	if jobs[1]["follow_up_of"] != parent.String() {
		t.Fatalf("follow_up_of = %v, want %s", jobs[1]["follow_up_of"], parent)
	}
}

func TestDebugBundle_carriesTheChatKnobsAClarificationRanUnder(t *testing.T) {
	id := uuid.New()
	st := &checkpointStore{bundleStore{
		detail: store.ConversationDetail{ConversationSummary: store.ConversationSummary{ID: id}},
	}}
	svc := newBundleService(st)
	svc.Clarifier = CorpusClarifier{Engine: &clarify.Engine{
		Budget: reading.Budget{Tokens: 16_000, MinPassages: 3}, Keep: 12,
	}}

	bundle, err := svc.DebugBundle(context.Background(), "dev", id)
	if err != nil {
		t.Fatalf("DebugBundle: %v", err)
	}
	got := bundle.Meta.Knobs.Chat
	if got.ContextBudgetTokens != 16_000 || got.MinPassages != 3 || got.SearchKeep != 12 {
		t.Fatalf("chat knobs = %+v, want the budget, the floor and search.keep", got)
	}
	raw, err := json.Marshal(bundle.Meta.Knobs)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"search_keep":12`) {
		t.Fatalf("the field is not named search_keep, so a reader cannot tell which knob it is: %s", raw)
	}
}

func TestDebugBundle_refusesAnotherOwnersConversation(t *testing.T) {
	id := uuid.New()
	st := &checkpointStore{bundleStore{
		detail: store.ConversationDetail{ConversationSummary: store.ConversationSummary{ID: id}},
	}}
	svc := newBundleService(st)

	if _, err := svc.DebugBundle(context.Background(), "dev", uuid.New()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestDebugBundle_requiresAStoreItCanReadEverythingFrom(t *testing.T) {
	svc := &Service{Engine: &Engine{}, Store: &plainCheckpointStore{}}
	if _, err := svc.DebugBundle(context.Background(), "dev", uuid.New()); !errors.Is(err, ErrDebugUnavailable) {
		t.Fatalf("err = %v, want ErrDebugUnavailable", err)
	}
}

type plainCheckpointStore struct{}

func (plainCheckpointStore) ListResearchJobs(context.Context, string, int) ([]store.ResearchSummary, error) {
	return nil, nil
}

func (plainCheckpointStore) UpdateResearchPlan(context.Context, uuid.UUID, int, []byte, string) (store.ResearchJob, error) {
	return store.ResearchJob{}, nil
}
