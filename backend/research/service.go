package research

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/skills"
)

// titleResolver turns a titled work into the document the corpus holds.
type titleResolver interface {
	ResolveDocumentTitles(ctx context.Context, titles []string) (map[string]store.DocumentTitle, error)
}

// expectedSources previews the works a plan will draw on.
//
// A survey plan names no works, so the card showed one book (or nothing) beside a
// note saying the search was not limited to it, while the report went on to cite
// thirty-eight. So this runs the plan's own ideas through the index: same retrieval
// the harvest will do, one query, no rerank — a remote ranking call per concept
// would put a second of model latency in front of a checkpoint meant to appear at
// once.
func (s *Service) expectedSources(ctx context.Context, plan Plan) []planWork {
	if s.Harvest.Retriever == nil || len(plan.Concepts) == 0 {
		return nil
	}
	// The concepts carry the plan's own vocabulary, so they are the honest query.
	// Named works and actors are skipped: a title in the query is what scoped
	// search exists to avoid, because it makes the book's title page the best
	// match.
	terms := make([]string, 0, len(plan.Concepts))
	for _, c := range plan.Concepts {
		if isWorkKind(c.Kind) || strings.EqualFold(strings.TrimSpace(c.Kind), "actor") {
			continue
		}
		if term := strings.TrimSpace(c.Term); term != "" {
			terms = append(terms, term)
		}
	}
	if len(terms) == 0 {
		return nil
	}
	// Bounded, so a plan with eight ideas does not become eight searches: the
	// reader is waiting on this.
	if len(terms) > maxPreviewTerms {
		terms = terms[:maxPreviewTerms]
	}
	resp, err := s.Harvest.Retriever.Search(ctx, search.SearchRequest{
		Query:      strings.Join(terms, " "),
		Limit:      previewCandidates,
		SkipRerank: true,
		ProseOnly:  true,
	})
	if err != nil || len(resp.Hits) == 0 {
		// A preview that cannot be computed is not an error: the card falls back to
		// the named works and its existing note.
		return nil
	}
	seen := make(map[int64]bool, len(resp.Hits))
	out := make([]planWork, 0, previewCandidates)
	for _, hit := range resp.Hits {
		if hit.DocumentID == 0 || seen[hit.DocumentID] {
			continue
		}
		seen[hit.DocumentID] = true
		work := planWork{Title: hit.Title, InCorpus: true}
		if len(hit.Authors) > 0 {
			work.Author = strings.Join(hit.Authors, ", ")
		}
		if !hit.PublishedAt.IsZero() {
			work.Year = hit.PublishedAt.Year()
		}
		out = append(out, work)
	}
	return out
}

// minScopedWorks is how many of a plan's named works the corpus must hold before
// the search is confined to them.
//
// One is a monograph, not a comparison, and confining to it is the bug that made a
// six-source question return one source. Two is the smallest set where confining
// still answers the question asked.
const minScopedWorks = 2

// maxPreviewTerms bounds how many of a plan's ideas go into the preview query.
const maxPreviewTerms = 6

// previewCandidates is how many works the preview lists. Enough to show the range
// of what will be read, few enough to stay a summary.
const previewCandidates = 8

// planIsScoped reports whether the harvest will be confined to the plan's named
// works.
//
// One predicate, used twice: the harvest calls it through resolveScope to decide what
// to search, and the plan card to decide what to promise. Separate checks would drift
// into the card promising a closed set while the search ranged over the whole corpus.
func (s *Service) planIsScoped(ctx context.Context, plan Plan) bool {
	resolver, ok := s.Harvest.Store.(titleResolver)
	if !ok {
		return false
	}
	return s.resolveScope(ctx, resolver, plan) != nil
}

// resolveScope decides whether a sub-question's searches are confined to the
// works the plan named.
//
// Two different intents produce a named work, and only one of them means "confine the
// search":
//
//   - The planner named it, because the question turns on that text. Confining is the
//     point: a book gets depth instead of competing with every article about it. Two
//     held works is the floor, because one is a monograph rather than a comparison.
//   - The reader added it at the checkpoint, which means "read this as well". Confining
//     there deleted the corpus from a survey: a reader added three works, all held, and
//     the harvest read only those three, so a report on four mechanisms cited two works
//     and one of the added works was a two-chunk article that yielded nothing.
//
// Plan.FocusOnly is the reader saying they do want the narrower question, and then every
// named work confines the search however many there are, down to one.
func (s *Service) resolveScope(ctx context.Context, resolver titleResolver, plan Plan) *SubQuestionScope {
	named := make([]string, 0, len(plan.Concepts))
	for _, c := range plan.Concepts {
		if !isWorkKind(c.Kind) {
			continue
		}
		if plan.FocusOnly || !c.AddedByReader {
			if term := strings.TrimSpace(c.Term); term != "" {
				named = append(named, term)
			}
		}
	}
	if len(named) == 0 {
		return nil
	}
	found, err := resolver.ResolveDocumentTitles(ctx, named)
	if err != nil || len(found) == 0 {
		return nil
	}
	// Two held works is the floor for a plan that is not explicitly focus-only.
	//
	// Scoping to a single document is what produced a report citing one book for a
	// question about six. But abandoning the scope whenever one name is absent threw away
	// the depth it exists for: a held book gets 24 passages instead of 6. Two is the
	// smallest number that is a comparison rather than a monograph.
	if !plan.FocusOnly && len(found) < minScopedWorks {
		return nil
	}
	// Deterministic when a question names several works: the planner's order, so
	// a re-run scopes the same way.
	scope := &SubQuestionScope{}
	for _, title := range named {
		doc, ok := found[title]
		if !ok {
			continue
		}
		scope.Titles = append(scope.Titles, title)
		scope.DocumentIDs = append(scope.DocumentIDs, doc.ID)
	}
	if len(scope.Titles) == 0 {
		return nil
	}
	return scope
}

// extraWorks resolves the works the reader added, which are searched in addition to
// the corpus rather than instead of it.
//
// Nil when the plan is focus-only, because then resolveScope already confines the search
// to every named work including these, and a second pass would be the same query twice.
func (s *Service) extraWorks(ctx context.Context, plan Plan) []int64 {
	if plan.FocusOnly {
		return nil
	}
	resolver, ok := s.Harvest.Store.(titleResolver)
	if !ok {
		return nil
	}
	named := make([]string, 0, len(plan.Concepts))
	for _, c := range plan.Concepts {
		if !isWorkKind(c.Kind) || !c.AddedByReader {
			continue
		}
		if term := strings.TrimSpace(c.Term); term != "" {
			named = append(named, term)
		}
	}
	if len(named) == 0 {
		return nil
	}
	found, err := resolver.ResolveDocumentTitles(ctx, named)
	if err != nil {
		return nil
	}
	// One id per document, so a title the corpus holds once is not searched twice.
	seen := make(map[int64]bool, len(found))
	out := make([]int64, 0, len(found))
	for _, title := range named {
		doc, ok := found[title]
		if !ok || seen[doc.ID] {
			continue
		}
		seen[doc.ID] = true
		out = append(out, doc.ID)
	}
	return out
}

// isWorkKind reports whether a concept kind names a work rather than an idea.
//
// It deliberately excludes `actor`. A person is the author of a work, not a text
// the corpus can hold: resolving an author's name by title found no document and
// printed them under "not in this library", which read as though the author of a
// book were incidental to a question about that book.
func isWorkKind(kind string) bool {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "work", "book", "text", "title", "source":
		return true
	default:
		return false
	}
}

// ErrNotFound is a missing job or a job owned by someone else.
var ErrNotFound = errors.New("research: job not found")

// ErrPlanInvalid means the model did not produce a valid plan. The job stays
// in planning.
var ErrPlanInvalid = errors.New("research: plan invalid")

// View is what the API returns for one job.
type View struct {
	ID             uuid.UUID
	Question       string
	State          string
	Method         string
	Plan           json.RawMessage
	Error          string
	ConversationID uuid.UUID
	// PlanRevision is what an edit must send back. It is monotonic, so a second
	// editor holding an old number is refused rather than overwriting.
	PlanRevision int
}

// ReportView is the stored report as the HTTP layer returns it.
type ReportView struct {
	Summary        string
	Sections       []map[string]any
	Synthesis      []map[string]any
	Contradictions []map[string]any
	OpenQuestions  []string
	Sources        []map[string]any
	Partial        bool
}

// Summary is one row of the caller's jobs list.
type Summary struct {
	ID             uuid.UUID
	Question       string
	State          string
	Method         string
	UpdatedAt      time.Time
	ConversationID uuid.UUID
}

// FacetLister supplies corpus names for the skeleton. It does not retrieve passages.
type FacetLister interface {
	ListFacets(ctx context.Context) (search.Facets, error)
}

// CheckpointStore is the persistence the checkpoint needs beyond the engine.
type CheckpointStore interface {
	ListResearchJobs(ctx context.Context, owner string, limit int) ([]store.ResearchSummary, error)
	UpdateResearchPlan(ctx context.Context, id uuid.UUID, expectedRevision int, plan []byte, method string) (store.ResearchJob, error)
}

// focusOnlyStore records the reader's choice to confine a job's search to the works it
// names. Optional, so a store double that does not care about the switch need not grow
// a method for it.
type focusOnlyStore interface {
	SetResearchFocusOnly(ctx context.Context, id uuid.UUID, focusOnly bool) error
}

// setFocusOnly records the choice when the store can hold it.
func (s *Service) setFocusOnly(ctx context.Context, id uuid.UUID) error {
	writer, ok := s.Store.(focusOnlyStore)
	if !ok {
		return nil
	}
	return writer.SetResearchFocusOnly(ctx, id, true)
}

// Service creates a job and runs the planning step.
type Service struct {
	Engine      *Engine
	Model       model.Model
	Loader      prompts.Loader
	Facets      search.Facets
	Ground      FacetLister
	MethodNames []string
	Store       CheckpointStore
	// Harvest runs the step after approval. Nil leaves the job in harvesting.
	Harvest HarvestDeps
	// Writer writes and reviews the report.
	Writer WriteDeps
	// Methods resolves a method name to its body and glossary.
	Methods *skills.Catalog
	// Conversations writes plan, progress and report turns into the chat
	// thread that asked for the job. Nil keeps a job API-only.
	Conversations ConversationWriter
	// Clarifier answers a follow-up from a finished report. A zero value reports
	// that the job has no report rather than panicking.
	Clarifier CorpusClarifier
	Hub       *Hub
	// Log records the conversation writer's own failures, which must never
	// fail the step that produced the content.
	Log  *slog.Logger
	once sync.Once
	// nextGaps carries a self-review's gaps into the next harvest.
	nextGaps []string
	// lastUnanswered names the sub-questions the last harvest could not fill,
	// so the writer can mark them in the report.
	lastUnanswered    []string
	lastUnansweredJob uuid.UUID
}

// methodLookup returns a resolver for the method body and glossary.
func (s *Service) methodLookup() func(string) (string, map[string]string) {
	if s.Methods == nil {
		return nil
	}
	return func(name string) (string, map[string]string) {
		if m, err := s.Methods.Get(name); err == nil {
			return m.Body, m.Glossary
		}
		return "", nil
	}
}

// Start creates a job and drafts a plan. An empty method uses literature-review
// when that method is loaded. When attach is set, the job is attached to the
// caller's thread, or to a new one, so the plan arrives as a turn in the chat
// that asked for it.
func (s *Service) Start(ctx context.Context, owner string, conversationID *uuid.UUID, attach bool, question, method string) (View, error) {
	return s.start(ctx, owner, conversationID, attach, question, method, uuid.Nil, nil, false)
}

// ErrNotFollowable means the job named as a follow-up's parent cannot be continued:
// it is not the caller's, or it has not finished. A parent that is someone else's
// reports ErrNotFound instead, so a probe cannot tell "not yours" from "missing".
var ErrNotFollowable = errors.New("research: this job cannot be continued")

// FollowUp is one request to continue a finished report.
//
// A struct rather than a parameter list: the inputs already outnumber what a caller can
// read at the call site, and two adjacent booleans in a signature is how arguments get
// swapped. A later field costs one line here and nothing at any caller.
type FollowUp struct {
	// Parent is the finished job being continued.
	Parent uuid.UUID
	// Question is what the reader asked.
	Question string
	// Method overrides the parent's method when the reader chose one.
	Method string
	// FocusWorks are works the reader added, by title.
	FocusWorks []string
	// FocusOnly searches only those works instead of adding them to the corpus.
	FocusOnly bool
}

// StartFollowUp creates a job that continues a finished one.
//
// The parent supplies the method when the caller does not, and the new job skips the
// checkpoint: its plan is drafted and harvested in one request. The caller's thread is
// the parent's thread, because a continuation writes its report into the same place.
func (s *Service) StartFollowUp(ctx context.Context, owner string, req FollowUp) (View, error) {
	parentID := req.Parent
	question, method, focusWorks, focusOnly := req.Question, req.Method, req.FocusWorks, req.FocusOnly
	parent, err := s.ownJob(ctx, owner, parentID)
	if err != nil {
		return View{}, err
	}
	if parent.State != string(Done) {
		return View{}, ErrNotFollowable
	}
	conversation, hasConv := s.jobConversation(ctx, parentID)
	if method == "" {
		// The previous turn's method is the continuation's method unless the reader
		// chose another one. Reading it from the row rather than the plan keeps the two
		// from disagreeing, which they already have once.
		method = parent.Method
	}
	var convPtr *uuid.UUID
	if hasConv {
		convPtr = &conversation
	}
	return s.start(ctx, owner, convPtr, hasConv, question, method, parentID, focusWorks, focusOnly)
}

// jobConversation is the thread a job writes into, when it has one.
func (s *Service) jobConversation(ctx context.Context, id uuid.UUID) (uuid.UUID, bool) {
	if s.Conversations == nil {
		return uuid.Nil, false
	}
	return s.Conversations.ResearchJobConversation(ctx, id)
}

func (s *Service) start(ctx context.Context, owner string, conversationID *uuid.UUID, attach bool, question, method string, followUpOf uuid.UUID, focusWorks []string, focusOnly bool) (View, error) {
	if method == "" {
		method = "literature-review"
	}
	if err := s.preflight(question, method); err != nil {
		return View{}, err
	}
	s.ensureStep()
	// The job is created first, because that is where the limits are enforced.
	// Creating the thread before it left a stranded conversation holding the
	// question with no job behind it: a refused request looked like a question
	// the system had accepted and then ignored, and a refresh showed the question
	// and no answer. A refusal must write nothing at all.
	//
	// Exactly one job is created. Creating a first question and then replacing it with
	// a follow-up left the first row in planning, where a worker's RunOnce claims it and
	// plans a question nobody asked: the follow-up appeared to run twice, and an
	// unrelated job was answered under the wrong thread.
	create := func() (store.ResearchJob, error) {
		if followUpOf != uuid.Nil {
			return s.Engine.CreateFollowUp(ctx, owner, question, method, followUpOf, focusWorks)
		}
		return s.Engine.Create(ctx, owner, question, method)
	}
	job, err := create()
	if err != nil {
		return View{}, err
	}
	// Recorded on the row before the planner runs, because the planner reads the job and
	// a follow-up has no checkpoint where the flag could otherwise be set.
	if focusOnly {
		if err := s.setFocusOnly(ctx, job.ID); err != nil {
			_ = s.Engine.Cancel(context.WithoutCancel(ctx), job.ID, "start")
			return View{}, err
		}
		job.FocusOnly = true
	}
	conv := uuid.Nil
	if attach {
		conv, err = s.ensureConversation(ctx, owner, conversationID, question, focusWorks)
		if err != nil {
			// The job exists now but has nowhere to report. Cancel it rather than
			// leave a job that runs with no reader and no thread to appear in.
			_ = s.Engine.Cancel(context.WithoutCancel(ctx), job.ID, "start")
			return View{}, err
		}
		if err := s.linkConversation(ctx, job.ID, conv); err != nil {
			_ = s.Engine.Cancel(context.WithoutCancel(ctx), job.ID, "start")
			return View{}, err
		}
	}
	if _, err := s.Engine.RunJob(ctx, "planner", job.ID); err != nil {
		// Re-read the job before deciding the plan failed. The step may have
		// committed a good plan and then had the request context cancelled
		// underneath it — the client navigated, or its fetch timed out — in
		// which case RunJob reports an error for a job that is in fact ready.
		// Reporting that as a 500 told the reader "internal error" about a plan
		// sitting in their thread.
		got, gerr := s.Engine.Backend.Get(context.WithoutCancel(ctx), job.ID)
		if gerr != nil {
			return View{}, err
		}
		if got.State == string(AwaitingReview) {
			view := viewOf(got)
			view.ConversationID = conv
			return view, nil
		}
		view := viewOf(got)
		view.ConversationID = conv
		return view, fmt.Errorf("%w: %v", ErrPlanInvalid, err)
	}
	got, err := s.Engine.Backend.Get(ctx, job.ID)
	if err != nil {
		return View{}, err
	}
	view := viewOf(got)
	view.ConversationID = conv
	return view, nil
}

// ConversationStarter creates a thread for a job that was asked from the chat
// composer before that thread existed.
type ConversationStarter interface {
	BeginChatTurn(ctx context.Context, owner string, convID *uuid.UUID, userText string) (store.ChatTurn, error)
}

// ResearchThreadStarter opens a thread with only the question in it. A research
// run writes its own turns, so it must not reserve the empty assistant row that
// a streaming chat answer needs.
type ResearchThreadStarter interface {
	StartResearchThread(ctx context.Context, owner, question string) (uuid.UUID, error)
}

// UserTurnWriter records the question as the user's turn in a thread that
// already exists. It also proves the thread is the caller's: the writer loads
// the conversation under the owner's subject, so a job can never attach to
// someone else's thread.
type UserTurnWriter interface {
	AppendUserTurn(ctx context.Context, owner string, conversationID uuid.UUID, text string) error
}

// ScopedUserTurnWriter also records the works a follow-up was scoped to, so the
// thread can show them as chips instead of leaving them buried in the question's prose.
type ScopedUserTurnWriter interface {
	AppendUserTurnWithWorks(ctx context.Context, owner string, conversationID uuid.UUID, text string, works []string) error
}

// ensureConversation returns the thread a job writes into, creating one when the caller
// asked from chat with no conversation yet; otherwise the plan and report had nowhere to
// appear.
//
// The question is written as the user's turn here, not left to the client. The chat view
// reloads the thread to pick up the plan and a reload replaces the optimistic bubble with
// whatever the server stored, so an empty user turn made the question vanish.
func (s *Service) ensureConversation(ctx context.Context, owner string, conversationID *uuid.UUID, question string, works []string) (uuid.UUID, error) {
	if s.Conversations == nil {
		return uuid.Nil, nil
	}
	if conversationID != nil {
		if len(works) > 0 {
			// The turn the reader will see again after a reload must say what it was
			// scoped to: a comparison whose works are only in the prose cannot be read
			// back as a comparison.
			if writer, ok := s.Conversations.(ScopedUserTurnWriter); ok {
				return *conversationID, writer.AppendUserTurnWithWorks(ctx, owner, *conversationID, question, works)
			}
		}
		if writer, ok := s.Conversations.(UserTurnWriter); ok {
			if err := writer.AppendUserTurn(ctx, owner, *conversationID, question); err != nil {
				return uuid.Nil, err
			}
		}
		return *conversationID, nil
	}
	// Prefer the research-specific opener: it records the question without
	// reserving a placeholder that nothing will ever stream into.
	if starter, ok := s.Conversations.(ResearchThreadStarter); ok {
		return starter.StartResearchThread(ctx, owner, question)
	}
	starter, ok := s.Conversations.(ConversationStarter)
	if !ok {
		return uuid.Nil, nil
	}
	turn, err := starter.BeginChatTurn(ctx, owner, nil, question)
	if err != nil {
		return uuid.Nil, err
	}
	return turn.ConversationID, nil
}

// linkConversation attaches the job to a thread, so its plan and report become
// turns there.
func (s *Service) linkConversation(ctx context.Context, jobID, conversationID uuid.UUID) error {
	linker, ok := s.Conversations.(interface {
		LinkResearchJob(ctx context.Context, jobID, conversationID uuid.UUID) error
	})
	if !ok {
		return nil
	}
	return linker.LinkResearchJob(ctx, jobID, conversationID)
}

// Get returns the job when owner matches. Anyone else gets ErrNotFound.
func (s *Service) Get(ctx context.Context, owner string, id uuid.UUID) (View, error) {
	job, err := s.Engine.Backend.Get(ctx, id)
	if errors.Is(err, store.ErrResearchJobNotFound) {
		return View{}, ErrNotFound
	}
	if err != nil {
		return View{}, err
	}
	if job.Owner != owner {
		return View{}, ErrNotFound
	}
	view := viewOf(job)
	if s.Conversations != nil {
		if conv, ok := s.Conversations.ResearchJobConversation(ctx, id); ok {
			view.ConversationID = conv
		}
	}
	return view, nil
}

func (s *Service) preflight(question, method string) error {
	if question == "" || utf8Len(question) > maxQuestionRunes {
		return fmt.Errorf("research: question length")
	}
	if !contains(s.MethodNames, method) {
		return fmt.Errorf("research: unknown method %q", method)
	}
	return nil
}

func (s *Service) ensureStep() {
	s.once.Do(func() {
		if s.Engine.Steps == nil {
			s.Engine.Steps = map[State]Step{}
		}
		s.Engine.Steps[Planning] = s.planStep
		s.Engine.Steps[Harvesting] = s.harvestStep
		s.Engine.Steps[Writing] = s.writeStep
		s.Engine.Steps[Reviewing] = s.reviewStep
		// A job that gives up records it in its thread, so a reload does not show a
		// plan whose Start button returns 409. The service owns the thread; the
		// engine does not, which is why this is wired here rather than inside it.
		if s.Conversations != nil {
			s.Engine.OnFailed = func(ctx context.Context, job store.ResearchJob, reason string) {
				s.noteFailure(ctx, job, reason)
			}
		}
	})
}

// Steps installs every step handler the service owns. It is safe to call more
// than once, so the server can start a worker before the first request.
func (s *Service) Steps() { s.ensureStep() }

// writeStep writes revision rounds+1 and moves the job to reviewing. The
// revision number grows with each review loop, so a later pass never
// overwrites an earlier one.
func (s *Service) writeStep(ctx context.Context, job store.ResearchJob) (StepResult, error) {
	if s.Writer.Model == nil || s.Writer.Store == nil {
		return StepResult{Next: Reviewing}, nil
	}
	var plan Plan
	if err := json.Unmarshal(job.Plan, &plan); err != nil {
		return StepResult{}, err
	}
	deps := s.Writer
	deps.Partial = job.State == string(Writing) && job.Error == "budget_exhausted"
	deps.Unanswered = s.unansweredNames(job.ID, plan)
	deps.Continues = s.continuationOf(ctx, job)
	rep, err := Write(ctx, job, plan, job.ReviewRounds+1, deps)
	if err != nil {
		return StepResult{}, err
	}
	if err := s.reportTurn(ctx, job, rep); err != nil && s.Log != nil {
		s.Log.Warn("research_conversation", "outcome", "failed", "operation", "report_turn", "job_id", job.ID.String())
	}
	// No progress turn here. The report itself follows in the next turn, so a line
	// saying so added nothing and stayed on the page permanently; the status line
	// covers the moment while it happens.
	if s.Hub != nil {
		s.Hub.Publish(job.ID.String(), Event{Name: "progress", Detail: map[string]any{
			"job_id": job.ID.String(), "state": string(Reviewing), "sections": len(rep.Sections),
		}})
	}
	return StepResult{Next: Reviewing}, nil
}

// continuationOf describes the report a follow-up extends, or nil for a first report.
//
// Read from the parent's own row and its stored report, so the link says what that turn
// actually asked and concluded. A parent whose report cannot be read is reported without
// its conclusion rather than failing this write: the new report is valid on its own.
func (s *Service) continuationOf(ctx context.Context, job store.ResearchJob) *report.Continuation {
	if job.FollowUpOf == uuid.Nil {
		return nil
	}
	out := &report.Continuation{}
	if parent, err := s.Engine.Backend.Get(ctx, job.FollowUpOf); err == nil {
		out.Question = parent.Question
	}
	if s.Writer.Store != nil {
		if rep, err := s.Writer.Store.LatestReport(ctx, job.FollowUpOf); err == nil {
			out.Summary = rep.Summary
		}
	}
	if out.Question == "" && out.Summary == "" {
		// Nothing to link to: a preamble naming neither the question nor its answer
		// would be a heading with no content.
		return nil
	}
	return out
}

// reviewStep asks for gaps. With gaps, rounds left and budget, the job goes
// back to harvesting with that list. Otherwise it is done.
//
// Unsupported claims are folded into the same list. The reviewer names both what is missing
// and what the evidence does not back, and only the first was acted on: a report could ship a
// claim already flagged unsupported. Sending both back to the harvest repairs either — an
// unsupported claim needs evidence it does not have, and with none the writer drops it.
func (s *Service) reviewStep(ctx context.Context, job store.ResearchJob) (StepResult, error) {
	if s.Writer.Model == nil || s.Writer.Store == nil {
		return StepResult{Next: Done}, nil
	}
	rep, err := s.Writer.Store.LatestReport(ctx, job.ID)
	if err != nil {
		rep = report.Report{Question: job.Question}
	}
	draft, err := Review(ctx, job, rep, s.Writer)
	if err != nil {
		return StepResult{Next: Done}, nil
	}
	gaps := append([]string{}, draft.Gaps...)
	for _, claim := range draft.Unsupported {
		if trimmed := strings.TrimSpace(claim); trimmed != "" {
			gaps = append(gaps, "The evidence does not support this claim; find support or drop it: "+trimmed)
		}
	}
	if len(gaps) == 0 {
		return StepResult{Next: Done}, nil
	}
	if job.ReviewRounds >= 2 || job.SpendUSD >= job.BudgetUSD {
		return StepResult{Next: Done}, nil
	}
	s.nextGaps = gaps
	return StepResult{Next: Harvesting, Reason: "review_gaps"}, nil
}

// harvestStep runs the plan's sub-questions and moves the job to writing with
// the evidence it kept. A harvest that kept nothing fails the job with a
// reason rather than writing from an empty evidence set.
func (s *Service) harvestStep(ctx context.Context, job store.ResearchJob) (StepResult, error) {
	if s.Harvest.Retriever == nil || s.Harvest.Model == nil || s.Harvest.Store == nil {
		return StepResult{Next: Writing}, nil
	}
	var plan Plan
	if err := json.Unmarshal(job.Plan, &plan); err != nil {
		return StepResult{}, err
	}
	deps := s.Harvest
	if s.Hub != nil {
		deps.Emit = func(event string, detail map[string]any) {
			if detail == nil {
				detail = map[string]any{}
			}
			detail["job_id"] = job.ID.String()
			s.Hub.Publish(job.ID.String(), Event{Name: event, Detail: detail})
		}
	}
	if len(s.nextGaps) > 0 {
		deps.Gaps = s.nextGaps
		s.nextGaps = nil
	}
	deps.Method = s.methodLookup()
	// Resolve any work the plan names, so its sub-questions read that work rather
	// than the commentary about it.
	if resolver, ok := s.Harvest.Store.(titleResolver); ok {
		if scope := s.resolveScope(ctx, resolver, plan); scope != nil {
			deps.Scope = scope
		}
	}
	// A work the reader added is read as well as the corpus, not instead of it.
	deps.ExtraWorks = s.extraWorks(ctx, plan)
	result, err := Harvest(ctx, job, plan, deps)
	if err != nil {
		return StepResult{}, err
	}
	// No progress turn for finishing the harvest either. It described work that was
	// already over by the time anyone read it, and it sat in the thread above the
	// report as though it were part of the result. The status line is where work in
	// progress belongs; the thread holds the question, the plan and the report.
	//
	// The failure path keeps its turn, because that one is a fact the thread has to
	// remember: it is how a reloaded page knows the job is over rather than still
	// running. It is written by noteFailure, not here.
	if result.Empty() {
		return StepResult{Next: Failed, Reason: "no_evidence"}, nil
	}
	// A sub-question that found nothing is recorded on the job, so the report
	// can say which part of the question the corpus did not answer.
	s.lastUnanswered = result.Unanswered
	s.lastUnansweredJob = job.ID
	return StepResult{Next: Writing, EvidenceDelta: result.Evidence}, nil
}

// unansweredNames turns the harvest's unanswered sub-question ids into the
// sentences from the plan, so the report names the question rather than "sq4".
func (s *Service) unansweredNames(jobID uuid.UUID, plan Plan) []string {
	if len(s.lastUnanswered) == 0 || s.lastUnansweredJob != jobID {
		return nil
	}
	text := make(map[string]string, len(plan.SubQuestions))
	for _, sub := range plan.SubQuestions {
		text[sub.ID] = sub.Text
	}
	out := make([]string, 0, len(s.lastUnanswered))
	for _, id := range s.lastUnanswered {
		if sentence, ok := text[id]; ok {
			out = append(out, sentence)
			continue
		}
		out = append(out, id)
	}
	return out
}

func (s *Service) planStep(ctx context.Context, job store.ResearchJob) (StepResult, error) {
	if s.Model == nil {
		return StepResult{}, fmt.Errorf("research: model not configured")
	}
	facets := s.Facets
	if s.Ground != nil {
		if got, err := s.Ground.ListFacets(ctx); err == nil {
			facets = got
		}
	}
	plan, err := DraftPlan(ctx, s.Model, s.Loader, facets, job.Question, job.Method, s.MethodNames, job.FocusWorks)
	if err != nil {
		return StepResult{}, err
	}
	plan = mergeFocusWorks(plan, job.FocusWorks)
	// The reader's scope switch travels on the job, because the plan is drafted here in
	// a worker and a follow-up has no checkpoint where it could otherwise be set.
	plan.FocusOnly = job.FocusOnly
	raw, err := json.Marshal(plan)
	if err != nil {
		return StepResult{}, err
	}
	if job.FollowUpOf != uuid.Nil {
		// A follow-up is a continuation: its plan was drafted and approved in the same
		// request, so there is no checkpoint for the reader to pass and no plan turn to
		// render. Writing one would put a plan card in the thread that nobody can act on.
		return StepResult{Next: Harvesting, Plan: raw}, nil
	}
	// The plan reaches the thread now that it is stored on the job, so the
	// turn the writer shows is the plan the person approved.
	if err := s.planTurn(ctx, job, plan); err != nil && s.Log != nil {
		s.Log.Warn("research_conversation", "outcome", "failed", "operation", "plan_turn", "job_id", job.ID.String())
	}
	return StepResult{Next: AwaitingReview, Plan: raw}, nil
}

// mergeFocusWorks adds the works the reader pinned to a plan the model drafted.
//
// A follow-up's reader has already named what they want read, and a planner that
// dropped it would answer a different question with no checkpoint to catch it. A work
// the model already named is left alone, so the merge never duplicates a title. It stops
// at the source cap rather than producing a plan the validator would refuse.
func mergeFocusWorks(plan Plan, works []string) Plan {
	seen := make(map[string]bool, len(plan.Concepts))
	sources := 0
	for _, concept := range plan.Concepts {
		seen[strings.ToLower(strings.TrimSpace(concept.Term))] = true
		if isSourceKind(concept.Kind) {
			sources++
		}
	}
	for _, work := range works {
		if sources >= maxSources {
			break
		}
		title := strings.TrimSpace(work)
		if title == "" || seen[strings.ToLower(title)] {
			continue
		}
		seen[strings.ToLower(title)] = true
		sources++
		plan.Concepts = append(plan.Concepts, Concept{
			ID: "reader-" + strconv.Itoa(len(plan.Concepts)+1), Term: title,
			Kind: "work", AddedByReader: true,
		})
	}
	return plan
}

func viewOf(job store.ResearchJob) View {
	plan := json.RawMessage(job.Plan)
	if len(plan) == 0 {
		plan = json.RawMessage(`{}`)
	}
	return View{
		ID: job.ID, Question: job.Question, State: job.State, Method: job.Method,
		Plan: plan, Error: job.Error, PlanRevision: job.PlanRevision,
	}
}

// List returns the caller's jobs, newest first.
func (s *Service) List(ctx context.Context, owner string, limit int) ([]Summary, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	jobs, err := s.lister().ListResearchJobs(ctx, owner, limit)
	if err != nil {
		return nil, err
	}
	out := make([]Summary, len(jobs))
	for i, job := range jobs {
		out[i] = Summary{
			ID: job.ID, Question: job.Question, State: job.State, Method: job.Method,
			UpdatedAt: job.UpdatedAt, ConversationID: job.ConversationID,
		}
	}
	return out, nil
}

// MethodSummaries is the method menu the picker shows. The description and the
// `when_to_use` line travel with the name because neither is guessable: a reader
// choosing between literature-review and compare-sources is choosing what the
// research will do, and the name alone does not say.
func (s *Service) MethodSummaries() []map[string]string {
	out := make([]map[string]string, 0, len(s.MethodNames))
	for _, name := range s.MethodNames {
		entry := map[string]string{"name": name}
		if s.Methods != nil {
			if method, err := s.Methods.Get(name); err == nil {
				if method.Description != "" {
					entry["description"] = method.Description
				}
				if method.WhenToUse != "" {
					entry["when_to_use"] = method.WhenToUse
				}
			}
		}
		out = append(out, entry)
	}
	return out
}

// UpdatePlan replaces a plan that is awaiting review. The caller sends the
// revision it read, and the same validator the planner uses checks the edit.
//
// The plan turn is refreshed afterwards, or the card keeps rendering the plan
// from before the edit.
func (s *Service) UpdatePlan(ctx context.Context, owner string, id uuid.UUID, revision int, plan Plan) (View, error) {
	job, err := s.Engine.Backend.Get(ctx, id)
	if errors.Is(err, store.ErrResearchJobNotFound) {
		return View{}, ErrNotFound
	}
	if err != nil {
		return View{}, err
	}
	if job.Owner != owner {
		return View{}, ErrNotFound
	}
	if err := Validate(plan, s.MethodNames); err != nil {
		return View{}, fmt.Errorf("%w: %v", ErrPlanInvalid, err)
	}
	raw, err := json.Marshal(plan)
	if err != nil {
		return View{}, err
	}
	updated, err := s.updater().UpdateResearchPlan(ctx, id, revision, raw, plan.Method)
	if err != nil {
		return View{}, err
	}
	// The card renders the stored turn, not the job's plan column. Refreshing it
	// here is what makes a staged edit visible; without it the write succeeds and
	// the page looks untouched.
	s.refreshPlanTurn(ctx, updated, plan)
	return s.Get(ctx, owner, id)
}

// EditPlan applies a change a person described in words to a plan awaiting
// review, and reports what changed. The model rewrites the plan and the planner's own
// validator checks the result, so a reply cannot smuggle in an invalid plan; the diff
// is shown rather than the plan silently mutating.
//
// method, when non-empty, sets the plan's method before the rewrite. A separate
// parameter rather than an instruction, because "use the compare-sources method"
// routed through the model looked successful and came back unchanged.
func (s *Service) EditPlan(ctx context.Context, owner string, id uuid.UUID, instruction, method string) (View, string, error) {
	job, err := s.Engine.Backend.Get(ctx, id)
	if errors.Is(err, store.ErrResearchJobNotFound) {
		return View{}, "", ErrNotFound
	}
	if err != nil {
		return View{}, "", err
	}
	if job.Owner != owner {
		return View{}, "", ErrNotFound
	}
	if job.State != string(AwaitingReview) {
		return View{}, "", store.ErrWrongState
	}
	method = strings.TrimSpace(method)
	if method != "" && !contains(s.MethodNames, method) {
		return View{}, "", fmt.Errorf("research: unknown method %q", method)
	}
	if strings.TrimSpace(instruction) == "" && method == "" {
		return View{}, "", fmt.Errorf("research: nothing to change")
	}
	if s.Model == nil {
		return View{}, "", fmt.Errorf("research: model not configured")
	}
	var current Plan
	if err := json.Unmarshal(job.Plan, &current); err != nil {
		return View{}, "", err
	}
	// The method is applied to the plan the model reads, so a re-draft happens
	// under the method the reader picked rather than the old one.
	switched := method != "" && method != current.Method
	if switched {
		current.Method = method
	}
	var revised Plan
	switch {
	case strings.TrimSpace(instruction) != "":
		revised, err = RevisePlan(ctx, s.Model, s.Loader, current, instruction, s.MethodNames)
		if err != nil {
			return View{}, "", fmt.Errorf("research: revise plan: %w", err)
		}
	default:
		// A method change on its own rewrites the questions under the new method.
		//
		// Through RevisePlan rather than a fresh DraftPlan: the plan already holds the
		// concepts and relations and only the questions depend on the method. A
		// re-draft is a second full planning call — measured at 45 seconds — and one
		// failed with a plan that did not validate, surfacing as a 500 with no reason.
		revised, err = RevisePlan(ctx, s.Model, s.Loader, current, methodSwitchInstruction(method), s.MethodNames)
		if err != nil {
			return View{}, "", fmt.Errorf("research: switch method: %w", err)
		}
	}
	// The rewrite must not quietly revert the method the reader chose.
	if switched {
		revised.Method = method
	}
	// A model that ignored the instruction would otherwise store a plan labelled
	// with a method it does not follow.
	if !contains(s.MethodNames, revised.Method) {
		return View{}, "", fmt.Errorf("research: unknown method %q", revised.Method)
	}
	raw, err := json.Marshal(revised)
	if err != nil {
		return View{}, "", err
	}
	updated, err := s.updater().UpdateResearchPlan(ctx, id, job.PlanRevision, raw, revised.Method)
	if err != nil {
		return View{}, "", err
	}
	// The card renders the stored turn, not the job. Refreshing it here is what
	// makes an edit visible: without it the reader is told what changed while
	// looking at a card that did not.
	s.refreshPlanTurn(ctx, updated, revised)
	view, err := s.Get(ctx, owner, id)
	if err != nil {
		return View{}, "", err
	}
	return view, describePlanChange(current, revised, instruction, switched), nil
}

// methodSwitchInstruction is the change typed into RevisePlan when the reader
// picks a different method from the picker.
//
// It is phrased as a question rewrite rather than a re-draft: the concepts and
// relations were written for the question, not for the method, so throwing them
// away would discard work the reader already approved. What changes is which
// passages the questions go after.
func methodSwitchInstruction(method string) string {
	return fmt.Sprintf(
		"Use the %s method. Rewrite the sub-questions so they ask what that method asks. "+
			"Leave the concepts and relations as they are unless the method makes one of them wrong.",
		method,
	)
}

// describePlanChange says what the revision did, in the terms a reader used.
//
// It reports works and concepts as well as sub-questions. A request to add a
// source moved no question, so the note said "I did not change the questions" —
// which was true of the questions and false of the plan, and read as a refusal
// of a change that had in fact been made.
func describePlanChange(before, after Plan, instruction string, switched bool) string {
	var parts []string
	beforeText := make(map[string]bool, len(before.SubQuestions))
	for _, sub := range before.SubQuestions {
		beforeText[sub.Text] = true
	}
	afterText := make(map[string]bool, len(after.SubQuestions))
	for _, sub := range after.SubQuestions {
		afterText[sub.Text] = true
	}
	dropped, added := 0, 0
	for text := range beforeText {
		if !afterText[text] {
			dropped++
		}
	}
	for text := range afterText {
		if !beforeText[text] {
			added++
		}
	}

	addedWorks, removedWorks := diffWorks(before, after)
	addedIdeas, removedIdeas := diffIdeas(before, after)

	switch {
	case dropped == 0 && added == 0:
		// Only say the questions did not move when nothing else did either: on
		// its own the sentence reads as "nothing happened".
		if addedWorks == 0 && removedWorks == 0 && addedIdeas == 0 && removedIdeas == 0 {
			parts = append(parts, "I did not change the plan")
		}
	case dropped > 0 && added > 0:
		parts = append(parts, fmt.Sprintf("I replaced %d question(s)", dropped))
	case dropped > 0:
		parts = append(parts, fmt.Sprintf("I dropped %d question(s)", dropped))
	default:
		parts = append(parts, fmt.Sprintf("I added %d question(s)", added))
	}
	if addedWorks > 0 {
		parts = append(parts, fmt.Sprintf("and added %d source(s)", addedWorks))
	}
	if removedWorks > 0 {
		parts = append(parts, fmt.Sprintf("and removed %d source(s)", removedWorks))
	}
	if addedIdeas > 0 {
		parts = append(parts, fmt.Sprintf("and added %d idea(s)", addedIdeas))
	}
	if removedIdeas > 0 {
		parts = append(parts, fmt.Sprintf("and removed %d idea(s)", removedIdeas))
	}
	if after.Method != before.Method || switched {
		parts = append(parts, fmt.Sprintf("and switched the method to %s", after.Method))
	}
	if len(parts) == 0 {
		parts = append(parts, "I could not change anything")
	}
	if strings.TrimSpace(instruction) == "" {
		return fmt.Sprintf("%s, and re-read the question under the new method.", strings.Join(parts, " "))
	}
	return fmt.Sprintf("%s, as you asked: %s", strings.Join(parts, " "), instruction)
}

// diffWorks counts the sources a revision added and removed, by title.
//
// A source is a `work` or `actor` concept: the thing the research reads, as
// opposed to an idea it reasons with. Case is folded because a model re-emitting
// "collected essays" for "Collected Essays: A Selection" is the same source renamed, not
// two sources.
func diffWorks(before, after Plan) (added, removed int) {
	return diffTerms(before, after, isSourceKind)
}

// diffIdeas counts the ideas a revision added and removed.
func diffIdeas(before, after Plan) (added, removed int) {
	return diffTerms(before, after, func(kind string) bool { return !isSourceKind(kind) })
}

func diffTerms(before, after Plan, want func(kind string) bool) (added, removed int) {
	key := func(c Concept) string {
		return strings.ToLower(strings.TrimSpace(c.Term))
	}
	was := make(map[string]bool, len(before.Concepts))
	for _, c := range before.Concepts {
		if want(c.Kind) && key(c) != "" {
			was[key(c)] = true
		}
	}
	now := make(map[string]bool, len(after.Concepts))
	for _, c := range after.Concepts {
		if want(c.Kind) && key(c) != "" {
			now[key(c)] = true
		}
	}
	for term := range now {
		if !was[term] {
			added++
		}
	}
	for term := range was {
		if !now[term] {
			removed++
		}
	}
	return added, removed
}
func (s *Service) Approve(ctx context.Context, owner string, id uuid.UUID) (View, error) {
	if err := s.own(ctx, owner, id); err != nil {
		return View{}, err
	}
	job, err := s.Engine.Backend.Get(ctx, id)
	if err != nil {
		return View{}, err
	}
	if job.State != string(AwaitingReview) {
		return View{}, store.ErrWrongState
	}
	if err := s.Engine.Approve(ctx, id, owner); err != nil {
		return View{}, err
	}
	return s.Get(ctx, owner, id)
}

// Cancel stops a job. It is a no-op on a finished job.
func (s *Service) Cancel(ctx context.Context, owner string, id uuid.UUID) (View, error) {
	if err := s.own(ctx, owner, id); err != nil {
		return View{}, err
	}
	job, err := s.Engine.Backend.Get(ctx, id)
	if err != nil {
		return View{}, err
	}
	switch job.State {
	case string(Done), string(Failed), string(Cancelled):
		return viewOf(job), nil
	}
	if err := s.Engine.Cancel(ctx, id, owner); err != nil {
		return View{}, err
	}
	return s.Get(ctx, owner, id)
}

func (s *Service) own(ctx context.Context, owner string, id uuid.UUID) error {
	_, err := s.ownJob(ctx, owner, id)
	return err
}

// ownJob is own, returning the job so a caller that needs its fields does not fetch
// it twice. A second Get would also re-check ownership, which reads as diligence but
// is really two places that could disagree.
func (s *Service) ownJob(ctx context.Context, owner string, id uuid.UUID) (store.ResearchJob, error) {
	job, err := s.Engine.Backend.Get(ctx, id)
	if errors.Is(err, store.ErrResearchJobNotFound) {
		return store.ResearchJob{}, ErrNotFound
	}
	if err != nil {
		return store.ResearchJob{}, err
	}
	if job.Owner != owner {
		return store.ResearchJob{}, ErrNotFound
	}
	return job, nil
}

func (s *Service) lister() CheckpointStore  { return s.Store }
func (s *Service) updater() CheckpointStore { return s.Store }

// Subscribe exposes the hub for the SSE route. A service with no hub has no
// live progress, and the route then sends the state and closes.
func (s *Service) Subscribe(jobID string) (<-chan Event, func()) {
	if s.Hub == nil {
		ch := make(chan Event)
		close(ch)
		return ch, func() {}
	}
	return s.Hub.Subscribe(jobID)
}

// Export returns the stored report for rendering.
func (s *Service) Export(ctx context.Context, owner string, id uuid.UUID) (report.Report, error) {
	job, err := s.ownJob(ctx, owner, id)
	if err != nil {
		return report.Report{}, err
	}
	if s.Writer.Store == nil {
		return report.Report{}, store.ErrReportNotFound
	}
	rep, err := s.Writer.Store.LatestReport(ctx, id)
	if err != nil {
		return report.Report{}, err
	}
	// The stored revision carries the argument, not the question it answers. Without
	// this every export opened with an empty "# " heading and an empty <title>, so a
	// reader of a downloaded report could not tell what it was a report about.
	rep.Question = job.Question
	return rep, nil
}

// Report returns the stored report, with the same ownership rule as the job.
func (s *Service) Report(ctx context.Context, owner string, id uuid.UUID) (ReportView, error) {
	if err := s.own(ctx, owner, id); err != nil {
		return ReportView{}, err
	}
	if s.Writer.Store == nil {
		return ReportView{}, store.ErrReportNotFound
	}
	rep, err := s.Writer.Store.LatestReport(ctx, id)
	if err != nil {
		return ReportView{}, err
	}
	out := ReportView{Summary: rep.Summary, OpenQuestions: rep.OpenQuestions, Partial: rep.Partial}
	for _, section := range rep.Sections {
		blocks := make([]map[string]any, len(section.Blocks))
		for i, block := range section.Blocks {
			blocks[i] = map[string]any{"text": block.Text, "footnotes": block.Footnotes}
		}
		out.Sections = append(out.Sections, map[string]any{
			"id": section.ID, "title": section.Title, "blocks": blocks,
		})
	}
	for _, block := range rep.Synthesis {
		out.Synthesis = append(out.Synthesis, map[string]any{"text": block.Text, "footnotes": block.Footnotes})
	}
	for _, c := range rep.Contradictions {
		out.Contradictions = append(out.Contradictions, map[string]any{
			"claim_a": c.ClaimA, "evidence_a": c.EvidenceA,
			"claim_b": c.ClaimB, "evidence_b": c.EvidenceB, "note": c.Note,
		})
	}
	for i, src := range rep.Sources {
		entry := map[string]any{
			"n": i + 1, "title": src.Title, "kind": src.Kind, "authors": src.Authors,
			"source_name": src.SourceName, "section_path": src.SectionPath,
			"deep_link": src.DeepLink, "source_link": src.SourceLink,
			"quote": src.Quote, "truncated": src.Truncated,
		}
		if src.PublishedAt != nil {
			entry["published_at"] = src.PublishedAt.UTC().Format(time.RFC3339)
		}
		out.Sources = append(out.Sources, entry)
	}
	return out, nil
}

// SourceOption is one corpus work the checkpoint can add to a plan.
//
// The id is used at pick time to confirm the reader chose a work the corpus
// holds; the plan itself carries only the title, because that is the shape
// resolveScope and planWorks already understand. Kind and SourceName are here so
// two works sharing a title can be told apart in the list.
type SourceOption struct {
	ID         int64    `json:"id"`
	Title      string   `json:"title"`
	Authors    []string `json:"authors,omitempty"`
	Year       int      `json:"year,omitempty"`
	Kind       string   `json:"kind,omitempty"`
	SourceName string   `json:"source_name,omitempty"`
}

// SearchSources finds corpus works by title for the Modify plan section.
//
// A title search cannot be satisfied from the plan's own payload: the payload
// carries titles, not the corpus, and the reader is choosing something the plan
// does not yet name. This is the only endpoint that reads `documents` by text.
func (s *Service) SearchSources(ctx context.Context, query string) ([]SourceOption, error) {
	searcher, ok := s.Harvest.Store.(interface {
		SearchDocuments(ctx context.Context, query string, limit int) ([]store.DocumentTitle, error)
	})
	if !ok {
		// A service without a corpus-backed store cannot offer sources. An empty
		// list is honest here: the control renders "no matches" rather than
		// failing a checkpoint the reader can otherwise use.
		return nil, nil
	}
	found, err := searcher.SearchDocuments(ctx, query, 0)
	if err != nil {
		return nil, err
	}
	out := make([]SourceOption, 0, len(found))
	for _, doc := range found {
		out = append(out, SourceOption{
			ID: doc.ID, Title: doc.Title, Authors: doc.Author,
			Year: doc.Year, Kind: doc.Kind, SourceName: doc.SourceName,
		})
	}
	return out, nil
}
