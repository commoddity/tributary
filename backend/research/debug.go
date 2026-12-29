package research

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/buildinfo"
	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

// DebugStore is the persistence a debug bundle reads. It is deliberately wider
// than CheckpointStore: the bundle is a read of everything, not a step.
type DebugStore interface {
	ListEvidence(ctx context.Context, jobID uuid.UUID) ([]store.EvidenceRow, error)
	ReportRevisions(ctx context.Context, jobID uuid.UUID) ([]store.ReportRevision, error)
	ResearchEventRows(ctx context.Context, jobID uuid.UUID) ([]store.EventRow, error)
	ListTrace(ctx context.Context, jobID uuid.UUID) ([]store.TraceEvent, error)
	ConversationResearchJobs(ctx context.Context, conversationID uuid.UUID) ([]store.ResearchJob, error)
	ChunkTextsByID(ctx context.Context, ids []int64) (map[int64]string, error)
	GetConversation(ctx context.Context, owner string, id uuid.UUID) (store.ConversationDetail, error)
	UsageByJob(ctx context.Context, jobID uuid.UUID) ([]store.JobUsage, error)
}

// Bundle is one conversation's debug export: every input, every prompt and
// every output, in an order a person can follow.
type Bundle struct {
	Meta         BundleMeta         `json:"meta"`
	Conversation BundleConversation `json:"conversation"`
	Jobs         []BundleJob        `json:"jobs"`
	Prompts      []BundlePrompt     `json:"prompts"`
}

type BundleMeta struct {
	Version      string        `json:"version"`
	GeneratedAt  time.Time     `json:"generated_at"`
	Conversation string        `json:"conversation_id"`
	Owner        string        `json:"owner_subject"`
	Knobs        BundleKnobs   `json:"knobs"`
	Timing       *BundleTiming `json:"timing,omitempty"`
}

// BundleKnobs restates the settings that shaped the run. They are read from the
// service, not the database: a job row does not carry them, and without them a
// bundle cannot say whether a short report was the model or the window.
type BundleKnobs struct {
	JobBudgetUSD    float64        `json:"job_budget_usd"`
	LeaseTTLSeconds float64        `json:"lease_ttl_seconds"`
	Harvest         HarvestConfig  `json:"harvest"`
	SkipRerank      bool           `json:"skip_rerank"`
	Temperature     *float64       `json:"temperature,omitempty"`
	Methods         []string       `json:"methods"`
	Chat            BundleChat     `json:"chat"`
	Policies        BundlePolicies `json:"policies"`
}

// BundlePolicies is the reasoning and temperature policy sent on each model call.
type BundlePolicies struct {
	QueryRewrite BundleCallPolicy `json:"query_rewrite"`
	Shortlist    BundleCallPolicy `json:"shortlist"`
	Read         BundleCallPolicy `json:"read"`
	Plan         BundleCallPolicy `json:"plan"`
	SimpleJudge  BundleCallPolicy `json:"simple_judge"`
	SimpleWrite  BundleCallPolicy `json:"simple_write"`
	Writer       BundleCallPolicy `json:"writer"`
	Reviewer     BundleCallPolicy `json:"reviewer"`
}

// BundleCallPolicy is one call site's thinking and sampling settings.
type BundleCallPolicy struct {
	ReasoningEffort string   `json:"reasoning_effort,omitempty"`
	NoThinking      bool     `json:"no_thinking"`
	Temperature     *float64 `json:"temperature,omitempty"`
}

// DefaultPolicies is the policy each named call makes unless it overrides it.
func DefaultPolicies() BundlePolicies {
	zero := 0.0
	plain := BundleCallPolicy{NoThinking: true, Temperature: &zero}
	return BundlePolicies{
		QueryRewrite: plain,
		Shortlist:    plain,
		Read:         BundleCallPolicy{},
		Plan:         plain,
		SimpleJudge:  plain,
		SimpleWrite:  BundleCallPolicy{ReasoningEffort: string(model.ReasoningEffortLow), Temperature: &zero},
		Writer:       BundleCallPolicy{},
		Reviewer:     BundleCallPolicy{ReasoningEffort: string(model.ReasoningEffortLow)},
	}
}

func policiesFor(d WriteDeps) BundlePolicies {
	p := DefaultPolicies()
	p.Writer.NoThinking = d.WriterNoThinking
	p.Reviewer.NoThinking = d.ReviewerNoThinking
	return p
}

// BundleChat is the knobs a clarification answers under. They are reported
// together because that is where they act, not because they share a config
// section: SearchKeep is the search.keep setting the clarify engine borrows.
type BundleChat struct {
	ContextBudgetTokens int `json:"context_budget_tokens"`
	MinPassages         int `json:"min_passages"`
	SearchKeep          int `json:"search_keep"`
}

type BundleConversation struct {
	ID        string          `json:"id"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	Messages  []BundleMessage `json:"messages"`
}

type BundleMessage struct {
	ID            string          `json:"id"`
	Role          string          `json:"role"`
	Kind          string          `json:"kind"`
	Content       string          `json:"content"`
	Payload       json.RawMessage `json:"payload,omitempty"`
	Model         string          `json:"model,omitempty"`
	Provider      string          `json:"provider,omitempty"`
	PromptVersion string          `json:"prompt_version,omitempty"`
	InputTokens   int             `json:"input_tokens,omitempty"`
	OutputTokens  int             `json:"output_tokens,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	Citations     int             `json:"citations,omitempty"`
}

// BundleJob is one research job as the bundle carries it. PromptVersions holds
// what the job recorded as it ran, keyed by prompt name; prompts[] holds what the
// current binary carries, so the two disagree after a prompt changes.
type BundleJob struct {
	ID             uuid.UUID            `json:"id"`
	FollowUpOf     string               `json:"follow_up_of,omitempty"`
	Question       string               `json:"question"`
	State          string               `json:"state"`
	Method         string               `json:"method"`
	FocusWorks     []string             `json:"focus_works,omitempty"`
	FocusOnly      bool                 `json:"focus_only,omitempty"`
	FallbackPinned bool                 `json:"fallback_pinned,omitempty"`
	PlanRevision   int                  `json:"plan_revision"`
	BudgetUSD      float64              `json:"budget_usd"`
	SpendUSD       float64              `json:"spend_usd"`
	CostBreakdown  *BundleCostBreakdown `json:"cost_breakdown,omitempty"`
	Error          string               `json:"error,omitempty"`
	Plan           json.RawMessage      `json:"plan,omitempty"`
	Evidence       []BundleEvidence     `json:"evidence"`
	Reports        []BundleReport       `json:"reports"`
	Events         []BundleEvent        `json:"events"`
	Trace          []BundleTrace        `json:"trace"`
	Timing         *BundleTiming        `json:"timing,omitempty"`
	PromptVersions map[string]string    `json:"prompt_versions,omitempty"`
}

// BundleCostBreakdown is a job's bill split by token kind, summed from the
// ledger rows that produced it. TotalUSD is the figure spend_usd also carries.
type BundleCostBreakdown struct {
	TotalUSD          float64             `json:"total_usd"`
	InputTokens       int                 `json:"input_tokens"`
	CachedInputTokens int                 `json:"cached_input_tokens"`
	OutputTokens      int                 `json:"output_tokens"`
	ReasoningTokens   int                 `json:"reasoning_tokens"`
	Calls             []BundleCostCall    `json:"calls,omitempty"`
	Operator          *BundleOperatorLine `json:"operator,omitempty"`
}

// BundleCostCall is one ledger row.
type BundleCostCall struct {
	Kind            string  `json:"kind"`
	Provider        string  `json:"provider"`
	Model           string  `json:"model"`
	InputTokens     int     `json:"input_tokens"`
	CachedTokens    int     `json:"cached_input_tokens,omitempty"`
	OutputTokens    int     `json:"output_tokens"`
	ReasoningTokens int     `json:"reasoning_tokens,omitempty"`
	CostUSD         float64 `json:"cost_usd"`
}

// BundleOperatorLine is priced work the user's monthly cap does not include.
type BundleOperatorLine struct {
	CostUSD float64 `json:"cost_usd"`
	Note    string  `json:"note"`
}

// BundleTrace is one recorded step, as the bundle carries it.
type BundleTrace struct {
	ID            int64           `json:"id"`
	At            time.Time       `json:"at"`
	StartedAt     time.Time       `json:"started_at"`
	FinishedAt    time.Time       `json:"finished_at"`
	DurationMS    int64           `json:"duration_ms"`
	Stage         string          `json:"stage"`
	SubQuestionID string          `json:"sub_question_id,omitempty"`
	Turn          int             `json:"turn,omitempty"`
	Kind          string          `json:"kind"`
	Payload       json.RawMessage `json:"payload"`
}

// BundleTiming is the wall-clock breakdown of a job's trace, so a slow turn can
// be attributed to a stage, a call kind, or a gap between events without hand
// scanning the trace.
type BundleTiming struct {
	TotalMS        int64               `json:"total_ms"`
	SpanMS         int64               `json:"span_ms"`
	IdleMS         int64               `json:"idle_ms"`
	WallMS         int64               `json:"wall_ms"`
	Stages         []BundleStageTiming `json:"stages"`
	Kinds          []BundleKindTiming  `json:"kinds"`
	Slowest        []BundleTraceTiming `json:"slowest"`
	Gaps           []BundleGap         `json:"gaps"`
	CriticalPathMS int64               `json:"critical_path_ms"`
	Estimate       *BundleEstimate     `json:"estimate,omitempty"`
}

// BundleEstimate compares the status clock's phase heuristic with the job's
// measured wall time; the debug bundle carries it so the heuristic can be tuned.
type BundleEstimate struct {
	EstimatedMS  int64 `json:"estimated_ms"`
	ActualMS     int64 `json:"actual_ms"`
	DifferenceMS int64 `json:"difference_ms"`
}

// BundleStageTiming is one stage's total and slowest span.
type BundleStageTiming struct {
	Stage   string `json:"stage"`
	Count   int    `json:"count"`
	TotalMS int64  `json:"total_ms"`
	MaxMS   int64  `json:"max_ms"`
	AvgMS   int64  `json:"avg_ms"`
}

// BundleKindTiming is one call kind's total and slowest span.
type BundleKindTiming struct {
	Stage   string `json:"stage"`
	Kind    string `json:"kind"`
	Count   int    `json:"count"`
	TotalMS int64  `json:"total_ms"`
	MaxMS   int64  `json:"max_ms"`
	AvgMS   int64  `json:"avg_ms"`
}

// BundleTraceTiming is one slow span, clipped for a summary list.
type BundleTraceTiming struct {
	ID            int64     `json:"id"`
	Stage         string    `json:"stage"`
	Kind          string    `json:"kind"`
	SubQuestionID string    `json:"sub_question_id,omitempty"`
	Turn          int       `json:"turn,omitempty"`
	DurationMS    int64     `json:"duration_ms"`
	StartedAt     time.Time `json:"started_at"`
	FinishedAt    time.Time `json:"finished_at"`
}

// BundleGap is the quiet time between two consecutive trace spans. A large gap
// names work that a span did not cover (or queueing between steps).
type BundleGap struct {
	FromID       int64     `json:"from_id"`
	ToID         int64     `json:"to_id"`
	FromStage    string    `json:"from_stage"`
	ToStage      string    `json:"to_stage"`
	FromKind     string    `json:"from_kind"`
	ToKind       string    `json:"to_kind"`
	FromFinished time.Time `json:"from_finished_at"`
	ToStarted    time.Time `json:"to_started_at"`
	DurationMS   int64     `json:"duration_ms"`
}

// BundleEvidence is one kept passage as the bundle carries it, with the whole
// chunk body beside the quote so a reader can check the quote was in it.
type BundleEvidence struct {
	ChunkID     int64      `json:"chunk_id"`
	DocumentID  int64      `json:"document_id"`
	SubQuestion string     `json:"sub_question_id"`
	Quote       string     `json:"quote"`
	Note        string     `json:"note,omitempty"`
	Title       string     `json:"title"`
	Kind        string     `json:"kind,omitempty"`
	SourceName  string     `json:"source_name,omitempty"`
	Authors     []string   `json:"authors,omitempty"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	SectionPath []string   `json:"section_path,omitempty"`
	DeepLink    string     `json:"deep_link,omitempty"`
	SourceLink  string     `json:"source_link,omitempty"`
	Truncated   bool       `json:"truncated"`
	Locator     any        `json:"locator,omitempty"`
	FullText    string     `json:"full_text,omitempty"`
}

type BundleReport struct {
	Revision      int           `json:"revision"`
	Summary       string        `json:"summary"`
	Markdown      string        `json:"markdown"`
	Partial       bool          `json:"partial"`
	WriteVersion  string        `json:"prompt_write,omitempty"`
	ReviewVersion string        `json:"prompt_review,omitempty"`
	CreatedAt     time.Time     `json:"created_at"`
	Report        report.Report `json:"report"`
}

type BundleEvent struct {
	Sequence  int             `json:"sequence"`
	FromState string          `json:"from"`
	ToState   string          `json:"to"`
	Actor     string          `json:"actor"`
	At        time.Time       `json:"at"`
	Details   json.RawMessage `json:"details,omitempty"`
}

// BundlePrompt is a prompt file as the running binary carries it. A run made
// before a prompt changed will not match what its jobs recorded, so compare
// Version here with jobs[].prompt_versions rather than assuming they agree.
type BundlePrompt struct {
	File    string `json:"file"`
	Version string `json:"version"`
	Text    string `json:"text"`
}

var bundlePrompts = []string{
	planPromptFile, harvestPromptFile, writePromptFile, reviewPromptFile, revisePlanPromptFile,
	relationsPromptFile,
	simpleJudgePromptFile, simpleWritePromptFile,
	clarify.PromptFile,
}

func (s *Service) chatKnobs() BundleChat {
	e := s.Clarifier.Engine
	if e == nil {
		return BundleChat{}
	}
	return BundleChat{
		ContextBudgetTokens: e.Budget.Tokens,
		MinPassages:         e.Budget.MinPassages,
		SearchKeep:          e.Keep,
	}
}

// DebugBundle assembles the debug export for one conversation.
func (s *Service) DebugBundle(ctx context.Context, owner string, conversationID uuid.UUID) (Bundle, error) {
	db, ok := s.Store.(DebugStore)
	if !ok {
		return Bundle{}, ErrDebugUnavailable
	}
	detail, err := db.GetConversation(ctx, owner, conversationID)
	if err != nil {
		if errors.Is(err, store.ErrConversationNotFound) {
			return Bundle{}, ErrNotFound
		}
		return Bundle{}, err
	}
	jobs, err := db.ConversationResearchJobs(ctx, conversationID)
	if err != nil {
		return Bundle{}, err
	}
	harvest := s.Harvest.Config
	if harvest.MaxToolCalls <= 0 {
		harvest = DefaultHarvest()
	}
	out := Bundle{
		Meta: BundleMeta{
			Version: buildinfo.Version(), GeneratedAt: time.Now().UTC(),
			Conversation: conversationID.String(), Owner: owner,
			Knobs: BundleKnobs{
				JobBudgetUSD: s.Engine.BudgetUSD, LeaseTTLSeconds: s.Engine.Lease.Seconds(),
				Harvest: harvest, SkipRerank: s.Harvest.SkipRerank,
				Temperature: s.Temperature, Methods: s.MethodNames, Chat: s.chatKnobs(),
				Policies: policiesFor(s.Writer),
			},
		},
		Conversation: BundleConversation{
			ID: detail.ID.String(), CreatedAt: detail.CreatedAt, UpdatedAt: detail.UpdatedAt,
		},
		Prompts: promptCopies(),
	}
	for _, msg := range detail.Messages {
		out.Conversation.Messages = append(out.Conversation.Messages, BundleMessage{
			ID: msg.ID.String(), Role: msg.Role, Kind: msg.Kind, Content: msg.Content,
			Payload: msg.Payload, Model: msg.Model, Provider: msg.Provider,
			PromptVersion: msg.PromptVersion, InputTokens: msg.Usage.InputTokens,
			OutputTokens: msg.Usage.OutputTokens, CreatedAt: msg.CreatedAt,
			Citations: len(msg.Citations),
		})
	}
	for _, job := range jobs {
		bundled, berr := bundleJob(ctx, db, job)
		if berr != nil {
			return Bundle{}, berr
		}
		out.Jobs = append(out.Jobs, bundled)
	}
	out.Meta.Timing = combineTiming(out.Jobs)
	return out, nil
}

// DebugJobBundle assembles the debug export for one job, without needing the
// thread it sits in. An eval run has a job id and no conversation, and it wants
// the same evidence, prompts and trace the conversation bundle carries.
func (s *Service) DebugJobBundle(ctx context.Context, jobID uuid.UUID) (Bundle, error) {
	db, ok := s.Store.(DebugStore)
	if !ok {
		return Bundle{}, ErrDebugUnavailable
	}
	job, err := s.Engine.Backend.Get(ctx, jobID)
	if err != nil {
		return Bundle{}, err
	}
	harvest := s.Harvest.Config
	if harvest.MaxToolCalls <= 0 {
		harvest = DefaultHarvest()
	}
	out := Bundle{
		Meta: BundleMeta{
			Version: buildinfo.Version(), GeneratedAt: time.Now().UTC(),
			Conversation: jobID.String(), Owner: job.Owner,
			Knobs: BundleKnobs{
				JobBudgetUSD: s.Engine.BudgetUSD, LeaseTTLSeconds: s.Engine.Lease.Seconds(),
				Harvest: harvest, SkipRerank: s.Harvest.SkipRerank,
				Temperature: s.Temperature, Methods: s.MethodNames, Chat: s.chatKnobs(),
				Policies: policiesFor(s.Writer),
			},
		},
		Prompts: promptCopies(),
	}
	bundled, err := bundleJob(ctx, db, job)
	if err != nil {
		return Bundle{}, err
	}
	out.Jobs = append(out.Jobs, bundled)
	out.Meta.Timing = combineTiming(out.Jobs)
	return out, nil
}

func bundleJob(ctx context.Context, db DebugStore, job store.ResearchJob) (BundleJob, error) {
	out := BundleJob{
		ID: job.ID, Question: job.Question, State: job.State, Method: job.Method,
		FocusWorks: job.FocusWorks, FocusOnly: job.FocusOnly, FallbackPinned: job.FallbackPinned,
		PlanRevision: job.PlanRevision, BudgetUSD: job.BudgetUSD, SpendUSD: job.SpendUSD,
		Error: job.Error, Plan: json.RawMessage(job.Plan),
	}
	if job.FollowUpOf != uuid.Nil {
		out.FollowUpOf = job.FollowUpOf.String()
	}
	out.CostBreakdown = jobCostBreakdown(ctx, db, job)
	rows, err := db.ListEvidence(ctx, job.ID)
	if err != nil {
		return BundleJob{}, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ChunkID)
	}
	texts, err := db.ChunkTextsByID(ctx, ids)
	if err != nil {
		return BundleJob{}, err
	}
	for _, row := range rows {
		out.Evidence = append(out.Evidence, BundleEvidence{
			ChunkID: row.ChunkID, DocumentID: row.DocumentID, SubQuestion: row.SubQuestion,
			Quote: row.Quote, Note: row.Note, Title: row.Title, Kind: row.Kind,
			SourceName: row.SourceName, Authors: row.Authors, PublishedAt: row.PublishedAt,
			SectionPath: row.SectionPath, DeepLink: row.DeepLink, SourceLink: row.SourceLink,
			Truncated: row.Truncated, Locator: row.Locator, FullText: texts[row.ChunkID],
		})
	}
	revisions, err := db.ReportRevisions(ctx, job.ID)
	if err != nil {
		return BundleJob{}, err
	}
	for _, rev := range revisions {
		rev.Report.Question = job.Question
		if rev.WriteVersion != "" {
			if out.PromptVersions == nil {
				out.PromptVersions = map[string]string{}
			}
			if job.Method == simpleRetrievalMethod {
				out.PromptVersions[simpleWritePromptFile] = rev.WriteVersion
			} else {
				out.PromptVersions[writePromptFile] = rev.WriteVersion
			}
		}
		if rev.ReviewVersion != "" {
			if out.PromptVersions == nil {
				out.PromptVersions = map[string]string{}
			}
			out.PromptVersions[reviewPromptFile] = rev.ReviewVersion
		}
		out.Reports = append(out.Reports, BundleReport{
			Revision: rev.Revision, Summary: rev.Report.Summary, Markdown: rev.Markdown,
			Partial: rev.Report.Partial, WriteVersion: rev.WriteVersion,
			ReviewVersion: rev.ReviewVersion, CreatedAt: rev.CreatedAt, Report: rev.Report,
		})
	}
	var storedPlan Plan
	if err := json.Unmarshal(job.Plan, &storedPlan); err == nil && storedPlan.Version != "" {
		if out.PromptVersions == nil {
			out.PromptVersions = map[string]string{}
		}
		out.PromptVersions[planPromptFile] = storedPlan.Version
	}
	events, err := db.ResearchEventRows(ctx, job.ID)
	if err != nil {
		return BundleJob{}, err
	}
	for _, ev := range events {
		out.Events = append(out.Events, BundleEvent{
			Sequence: ev.Sequence, FromState: ev.FromState, ToState: ev.ToState,
			Actor: ev.Actor, At: ev.At, Details: ev.Details,
		})
	}
	trace, err := db.ListTrace(ctx, job.ID)
	if err != nil {
		return BundleJob{}, err
	}
	for _, ev := range trace {
		out.Trace = append(out.Trace, BundleTrace{
			ID: ev.ID, At: ev.At, StartedAt: ev.StartedAt, FinishedAt: ev.FinishedAt,
			DurationMS: ev.DurationMS, Stage: ev.Stage, SubQuestionID: ev.SubQuestionID,
			Turn: ev.Turn, Kind: ev.Kind, Payload: ev.Payload,
		})
	}
	out.Timing = summarizeTrace(out.Trace)
	return out, nil
}

func promptCopies() []BundlePrompt {
	loader := prompts.Loader{}
	out := make([]BundlePrompt, 0, len(bundlePrompts))
	for _, name := range bundlePrompts {
		text, err := loader.Text(name)
		if err != nil {
			continue
		}
		version, _ := loader.Version(name)
		out = append(out, BundlePrompt{File: name, Version: version, Text: text})
	}
	return out
}

func jobCostBreakdown(ctx context.Context, db DebugStore, job store.ResearchJob) *BundleCostBreakdown {
	out := &BundleCostBreakdown{TotalUSD: job.SpendUSD}
	rows, err := db.UsageByJob(ctx, job.ID)
	if err != nil || len(rows) == 0 {
		return out
	}
	out.TotalUSD = 0
	out.Calls = make([]BundleCostCall, 0, len(rows))
	for _, row := range rows {
		out.TotalUSD += row.CostUSD
		out.InputTokens += row.Usage.InputTokens
		out.CachedInputTokens += row.Usage.CachedInputTokens
		out.OutputTokens += row.Usage.OutputTokens
		out.ReasoningTokens += row.Usage.ReasoningTokens
		out.Calls = append(out.Calls, BundleCostCall{
			Kind: row.Kind, Provider: row.Provider, Model: row.Model,
			InputTokens: row.Usage.InputTokens, CachedTokens: row.Usage.CachedInputTokens,
			OutputTokens: row.Usage.OutputTokens, ReasoningTokens: row.Usage.ReasoningTokens,
			CostUSD: row.CostUSD,
		})
	}
	return out
}
