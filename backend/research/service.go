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
	"github.com/commoddity/tributary/backend/usage"
)

type VocabularyMatcher interface {
	MatchVocabulary(ctx context.Context, question string, limit int) ([]store.VocabularyCandidate, error)
}

// titleResolver turns a titled work into the document the corpus holds.
type titleResolver interface {
	ResolveDocumentTitles(ctx context.Context, titles []string) (map[string]store.DocumentTitle, error)
}

type reviewVersionRecorder interface {
	SetReportReviewVersion(ctx context.Context, jobID uuid.UUID, revision int, version string) error
}

// expectedSources previews the works a plan will draw on. A confined plan searches
// only its named works, so the preview is confined too: listing the rest of the corpus
// beside a card that promises "only these" is the contradiction readers reported.
func (s *Service) excludedDocuments(ctx context.Context, plan Plan) []int64 {
	if len(plan.ExcludedWorks) == 0 {
		return nil
	}
	resolver, ok := s.Harvest.Store.(titleResolver)
	if !ok {
		return nil
	}
	found, err := resolver.ResolveDocumentTitles(ctx, plan.ExcludedWorks)
	if err != nil || len(found) == 0 {
		return nil
	}
	seen := make(map[int64]bool, len(found))
	out := make([]int64, 0, len(found))
	for _, title := range plan.ExcludedWorks {
		doc, ok := found[title]
		if !ok || seen[doc.ID] {
			continue
		}
		seen[doc.ID] = true
		out = append(out, doc.ID)
	}
	return out
}

func excludedTitleSet(plan Plan) map[string]bool {
	return lowerSet(plan.ExcludedWorks)
}

func normalizeExcludedWorks(titles []string) []string {
	seen := make(map[string]bool, len(titles))
	out := make([]string, 0, len(titles))
	for _, title := range titles {
		clean := strings.Join(strings.Fields(strings.TrimSpace(title)), " ")
		if clean == "" {
			continue
		}
		key := strings.ToLower(clean)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, clean)
	}
	return out
}

func (s *Service) expectedSources(ctx context.Context, plan Plan, scope *SubQuestionScope, jobScope store.JobScope) []planWork {
	if s.Harvest.Retriever == nil || len(plan.Concepts) == 0 {
		return nil
	}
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
	if len(terms) > maxPreviewTerms {
		terms = terms[:maxPreviewTerms]
	}
	req := search.SearchRequest{
		Query:              strings.Join(terms, " "),
		Limit:              previewCandidates,
		SkipRerank:         true,
		ProseOnly:          true,
		Kinds:              jobScope.Kinds,
		NewsOnly:           newsOnly(jobScope),
		ExcludeNews:        newsExcluded(jobScope),
		PublishedAfter:     jobScope.PublishedAfter,
		PublishedBefore:    jobScope.PublishedBefore,
		ExcludeDocumentIDs: s.excludedDocuments(ctx, plan),
	}
	if scope != nil {
		req.DocumentIDs = scope.DocumentIDs
	}
	resp, err := s.Harvest.Retriever.Search(ctx, req)
	if err != nil || len(resp.Hits) == 0 {
		return nil
	}
	seen := make(map[int64]bool, len(resp.Hits))
	seenWork := make(map[string]bool, len(resp.Hits))
	out := make([]planWork, 0, previewCandidates)
	excludedTitles := excludedTitleSet(plan)
	for _, hit := range resp.Hits {
		if hit.DocumentID == 0 || seen[hit.DocumentID] {
			continue
		}
		if excludedTitles[strings.ToLower(strings.TrimSpace(hit.Title))] {
			continue
		}
		seen[hit.DocumentID] = true
		key := workDedupeKey(hit.Title, hit.Authors)
		if key != "" && seenWork[key] {
			continue
		}
		if key != "" {
			seenWork[key] = true
		}
		work := planWork{Title: hit.Title, InCorpus: true, Kind: string(hit.Kind)}
		work.URL = workURL(string(hit.Kind), hit.CanonicalURL, hit.SourceLink)
		if len(hit.Authors) > 0 {
			work.Author = strings.Join(hit.Authors, ", ")
		}
		if hit.PublishedAt != nil && !hit.PublishedAt.IsZero() {
			work.Year = hit.PublishedAt.Year()
		}
		out = append(out, work)
	}
	return out
}

func workDedupeKey(title string, authors []string) string {
	t := strings.Join(strings.Fields(strings.ToLower(title)), " ")
	if t == "" {
		return ""
	}
	names := make([]string, 0, len(authors))
	for _, a := range authors {
		names = append(names, strings.Join(strings.Fields(strings.ToLower(a)), " "))
	}
	return t + "\x00" + strings.Join(names, ",")
}

// maxPreviewTerms bounds how many of a plan's ideas go into the preview query.
const maxPreviewTerms = 6

// previewCandidates is how many works the preview lists. Enough to show the range
// of what will be read, few enough to stay a summary.
const previewCandidates = 8

func (s *Service) planScope(ctx context.Context, plan Plan) *SubQuestionScope {
	resolver, ok := s.Harvest.Store.(titleResolver)
	if !ok {
		return nil
	}
	return s.resolveScope(ctx, resolver, plan)
}

func (s *Service) confinesToWorks(method string) bool {
	if s.Methods == nil {
		return false
	}
	loaded, err := s.Methods.Get(method)
	if err != nil {
		return false
	}
	return loaded.WorksMode == skills.WorksFilter
}

func (s *Service) resolveScope(ctx context.Context, resolver titleResolver, plan Plan) *SubQuestionScope {
	if !plan.FocusOnly && !s.confinesToWorks(plan.Method) {
		return nil
	}
	named := make([]string, 0, len(plan.Concepts))
	for _, c := range plan.Concepts {
		if !isWorkKind(c.Kind) {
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
	if err != nil || len(found) == 0 {
		return nil
	}
	scope := &SubQuestionScope{OnlyNamedWorks: true}
	excluded := s.excludedDocuments(ctx, plan)
	excludedSet := make(map[int64]bool, len(excluded))
	for _, id := range excluded {
		excludedSet[id] = true
	}
	for _, title := range named {
		doc, ok := found[title]
		if !ok || excludedSet[doc.ID] {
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

func (s *Service) extraWorks(ctx context.Context, plan Plan) []int64 {
	if plan.FocusOnly || s.confinesToWorks(plan.Method) {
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
	seen := make(map[int64]bool, len(found))
	excludedSet := excludedTitleSet(plan)
	out := make([]int64, 0, len(found))
	for _, title := range named {
		if excludedSet[strings.ToLower(strings.TrimSpace(title))] {
			continue
		}
		doc, ok := found[title]
		if !ok || seen[doc.ID] {
			continue
		}
		seen[doc.ID] = true
		out = append(out, doc.ID)
	}
	return out
}

func (s *Service) resolvePins(ctx context.Context, resolver titleResolver, plan Plan) Plan {
	titles := make([]string, 0, len(plan.SubQuestions))
	for _, sub := range plan.SubQuestions {
		titles = append(titles, sub.PinnedWorks...)
	}
	if len(titles) == 0 {
		return plan
	}
	found, err := resolver.ResolveDocumentTitles(ctx, titles)
	if err != nil {
		return plan
	}
	for i, sub := range plan.SubQuestions {
		if len(sub.PinnedWorks) == 0 {
			continue
		}
		ids := make([]int64, 0, len(sub.PinnedWorks))
		seen := make(map[int64]bool, len(sub.PinnedWorks))
		for _, title := range sub.PinnedWorks {
			doc, ok := found[title]
			if !ok || seen[doc.ID] {
				continue
			}
			seen[doc.ID] = true
			ids = append(ids, doc.ID)
		}
		plan.SubQuestions[i].PinnedIDs = ids
	}
	return plan
}

// isWorkKind reports whether a concept kind names a work rather than an idea.
func isWorkKind(kind string) bool {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "work", "book", "text", "title", "source":
		return true
	default:
		return false
	}
}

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
	Scope        store.JobScope
	Evidence     int
	ReviewRounds int
	Checkpoint   string
	Coverage     *Coverage
}

// ReportView is the stored report as the HTTP layer returns it.
type ReportView struct {
	Summary        string
	Sections       []map[string]any
	Synthesis      []map[string]any
	Contradictions []map[string]any
	Glossary       []report.GlossaryEntry
	OpenQuestions  []string
	Sources        []map[string]any
	Partial        bool
	Relations      []map[string]any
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

type planSpendStore interface {
	RecordPlanSpend(ctx context.Context, subject string, jobID uuid.UUID, records []store.UsageRecord) error
}

func (s *Service) recordPlanSpend(ctx context.Context, job store.ResearchJob, calls []model.UsageRecord) {
	if len(calls) == 0 {
		return
	}
	writer, ok := s.Store.(planSpendStore)
	if !ok {
		return
	}
	rows := make([]store.UsageRecord, 0, len(calls))
	for _, call := range calls {
		billed, err := s.Engine.Prices.Bill(call.Usage, call.Provider, call.Model, call.At)
		if err != nil {
			if s.Log != nil {
				s.Log.Warn("research", "outcome", "failure", "operation", "plan_spend",
					"job_id", job.ID.String(), "provider", call.Provider, "model", call.Model, "error", err.Error())
			}
			continue
		}
		rows = append(rows, store.UsageRecord{
			Provider: call.Provider, Model: call.Model, Usage: call.Usage,
			CostUSD: billed.USD,
			JobID:   job.ID.String(),
		})
	}
	if err := writer.RecordPlanSpend(ctx, job.Owner, job.ID, rows); err != nil && s.Log != nil {
		s.Log.Warn("research", "outcome", "failure", "operation", "plan_spend", "job_id", job.ID.String())
	}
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
	Clarifier   CorpusClarifier
	Hub         *Hub
	Trace       TraceFunc
	Temperature *float64
	// Log records the conversation writer's own failures, which must never
	// fail the step that produced the content.
	Log        *slog.Logger
	ReviewCaps *ReviewCaps
	// TriggerTerms are the operator's likely-refusal terms. A question carrying
	// one starts on the refusal hop instead of spending a refused call.
	TriggerTerms          []string
	Vocabulary            VocabularyMatcher
	VocabularyEnabled     bool
	PostHarvestCheckpoint bool
	once                  sync.Once
	// nextGaps carries a self-review's gaps into the next harvest.
	nextGaps        []string
	lastGapText     map[string]string
	nextDraftNotes  []string
	priorDraftNotes []string
	priorNotesJob   uuid.UUID
	// lastUnanswered names the sub-questions the last harvest could not fill,
	// so the writer can mark them in the report.
	lastUnanswered    []string
	lastUnansweredJob uuid.UUID
	lastThin          []string
	lastThinJob       uuid.UUID
	// passageMu guards passageLedgers, the chunks each job has already
	// previewed, so neither harvest nor writing re-emits a seen passage.
	passageMu      sync.Mutex
	passageLedgers map[uuid.UUID]*passageLedger
	statusCache    statusCache
}

func (s *Service) ledgerFor(jobID uuid.UUID) *passageLedger {
	s.passageMu.Lock()
	defer s.passageMu.Unlock()
	if s.passageLedgers == nil {
		s.passageLedgers = make(map[uuid.UUID]*passageLedger)
	}
	if ledger := s.passageLedgers[jobID]; ledger != nil {
		return ledger
	}
	ledger := newPassageLedger()
	s.passageLedgers[jobID] = ledger
	return ledger
}

func (s *Service) nextPassages(jobID uuid.UUID, texts map[int64]string, max int) []map[string]any {
	return s.ledgerFor(jobID).next(texts, max)
}

func (s *Service) methodSections() func(string) skills.Sections {
	if s.Methods == nil {
		return nil
	}
	return func(name string) skills.Sections {
		if m, err := s.Methods.Get(name); err == nil {
			sections := m.Sections
			sections.Glossary = m.Glossary
			return sections
		}
		return skills.Sections{}
	}
}

func (s *Service) Start(ctx context.Context, owner string, conversationID *uuid.UUID, attach bool, question, method string) (View, error) {
	return s.start(ctx, owner, conversationID, attach, question, method, uuid.Nil, nil, false, store.DefaultScope())
}

// StartScoped creates a first question with the reader's scope already resolved
// and the works they named carried onto the job. FocusOnly confines the search to
// those works rather than adding them to the corpus, as a follow-up already can.
func (s *Service) StartScoped(ctx context.Context, owner string, conversationID *uuid.UUID, attach bool, question, method string, focusWorks []string, focusOnly bool, scope store.JobScope) (View, error) {
	return s.start(ctx, owner, conversationID, attach, question, method, uuid.Nil, focusWorks, focusOnly, scope)
}

// ResolveJobScopeRequest turns a create's request into the ceiling the job will
// store. It reads the held kinds so an omitted list resolves to what the library
// actually has, rather than to a list compiled into the binary.
func (s *Service) ResolveJobScopeRequest(ctx context.Context, req JobScopeRequest) (store.JobScope, error) {
	facets := s.Facets
	if s.Ground != nil {
		if got, err := s.Ground.ListFacets(ctx); err == nil {
			facets = got
		}
	}
	return ResolveJobScope(req, facets)
}

// CheckScopeRequirement refuses a create whose scope cannot satisfy its method's
// declaration, before any job exists.
func (s *Service) CheckScopeRequirement(method string, scope store.JobScope) error {
	return RequireScope(method, s.MethodRequirements(), scope)
}

// FollowUp is one request to continue a finished report.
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
		method = parent.Method
	}
	var convPtr *uuid.UUID
	if hasConv {
		convPtr = &conversation
	}
	return s.start(ctx, owner, convPtr, hasConv, question, method, parentID, focusWorks, focusOnly, parent.Scope)
}

// jobConversation is the thread a job writes into, when it has one.
func (s *Service) jobConversation(ctx context.Context, id uuid.UUID) (uuid.UUID, bool) {
	if s.Conversations == nil {
		return uuid.Nil, false
	}
	return s.Conversations.ResearchJobConversation(ctx, id)
}

// sectionsOf resolves one method's per-stage instructions, empty when the method
// is not loaded.
func (s *Service) sectionsOf(name string) skills.Sections {
	if resolver := s.methodSections(); resolver != nil {
		return resolver(name)
	}
	return skills.Sections{}
}

func (s *Service) start(ctx context.Context, owner string, conversationID *uuid.UUID, attach bool, question, method string, followUpOf uuid.UUID, focusWorks []string, focusOnly bool, scope store.JobScope) (View, error) {
	if method == "" {
		method = "literature-review"
	}
	if err := s.preflight(question, method); err != nil {
		return View{}, err
	}
	s.ensureStep()
	create := func() (store.ResearchJob, error) {
		if followUpOf != uuid.Nil {
			return s.Engine.CreateFollowUp(ctx, owner, question, method, followUpOf, focusWorks)
		}
		return s.Engine.Create(ctx, owner, question, method, focusWorks)
	}
	job, err := create()
	if err != nil {
		return View{}, err
	}
	if TriggerPinsJob(s.TriggerTerms, s.parentQuestion(ctx, job), question) {
		if err := s.Engine.Backend.SetFallbackPinned(ctx, job.ID, true, model.TriggerReason); err != nil {
			_ = s.Engine.Cancel(context.WithoutCancel(ctx), job.ID, "start")
			return View{}, err
		}
		job.FallbackPinned = true
		job.FallbackReason = model.TriggerReason
	}
	if err := s.Engine.Backend.SetScope(ctx, job.ID, scope); err != nil {
		_ = s.Engine.Cancel(context.WithoutCancel(ctx), job.ID, "start")
		return View{}, err
	}
	job.Scope = scope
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
			_ = s.Engine.Cancel(context.WithoutCancel(ctx), job.ID, "start")
			return View{}, err
		}
		if err := s.linkConversation(ctx, job.ID, conv); err != nil {
			_ = s.Engine.Cancel(context.WithoutCancel(ctx), job.ID, "start")
			return View{}, err
		}
	}
	if _, err := s.Engine.RunJob(ctx, "planner", job.ID); err != nil {
		got, gerr := s.Engine.Backend.Get(context.WithoutCancel(ctx), job.ID)
		if gerr != nil {
			return View{}, err
		}
		if got.State == string(AwaitingReview) {
			view := viewOf(got)
			view.ConversationID = conv
			return view, nil
		}
		if errors.Is(err, model.ErrSubjectKeyMissing) {
			_ = s.Engine.Cancel(context.WithoutCancel(ctx), job.ID, "start")
			return View{}, err
		}
		_ = s.Engine.Cancel(context.WithoutCancel(ctx), job.ID, "start")
		got, gerr = s.Engine.Backend.Get(context.WithoutCancel(ctx), job.ID)
		if gerr != nil {
			return View{}, fmt.Errorf("%w: %w", ErrPlanInvalid, err)
		}
		view := viewOf(got)
		view.ConversationID = conv
		return view, fmt.Errorf("%w: %w", ErrPlanInvalid, err)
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

type UserTurnWriter interface {
	AppendUserTurn(ctx context.Context, owner string, conversationID uuid.UUID, text string) error
}

// ScopedUserTurnWriter also records the works a follow-up was scoped to, so the
// thread can show them as chips instead of leaving them buried in the question's prose.
type ScopedUserTurnWriter interface {
	AppendUserTurnWithWorks(ctx context.Context, owner string, conversationID uuid.UUID, text string, works []string) error
}

func (s *Service) ensureConversation(ctx context.Context, owner string, conversationID *uuid.UUID, question string, works []string) (uuid.UUID, error) {
	if s.Conversations == nil {
		return uuid.Nil, nil
	}
	if conversationID != nil {
		if len(works) > 0 {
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
	if job.Checkpoint == store.CheckpointPostHarvest {
		view.Coverage = s.coverageFor(ctx, job)
	}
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

// parentQuestion returns the question of the job a follow-up continues, or empty.
func (s *Service) parentQuestion(ctx context.Context, job store.ResearchJob) string {
	if job.FollowUpOf == uuid.Nil {
		return ""
	}
	parent, err := s.Engine.Backend.Get(ctx, job.FollowUpOf)
	if err != nil {
		return ""
	}
	return parent.Question
}

func (s *Service) reviewCaps() ReviewCaps {
	if s.ReviewCaps != nil {
		return *s.ReviewCaps
	}
	if s.Engine != nil && s.Engine.ReviewCaps != nil {
		return *s.Engine.ReviewCaps
	}
	return DefaultReviewCaps()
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
		if s.Conversations != nil {
			s.Engine.OnFailed = func(ctx context.Context, job store.ResearchJob, reason string) {
				s.noteFailure(ctx, job, reason)
			}
			s.Engine.OnDone = func(ctx context.Context, job store.ResearchJob) {
				s.finishReportTurn(ctx, job)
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
// finishReportTurn writes the finished report into the thread once the job has
// reached Done, so a report turn only appears after every review round is over.
func (s *Service) finishReportTurn(ctx context.Context, job store.ResearchJob) {
	if s.Conversations == nil || s.Writer.Store == nil {
		return
	}
	rep, err := s.Writer.Store.LatestReport(ctx, job.ID)
	if err != nil {
		if s.Log != nil {
			s.Log.Warn("research_conversation", "outcome", "failed", "operation", "report_load", "job_id", job.ID.String())
		}
		return
	}
	if err := s.reportTurn(ctx, job, rep); err != nil && s.Log != nil {
		s.Log.Warn("research_conversation", "outcome", "failed", "operation", "report_turn", "job_id", job.ID.String())
	}
}

func (s *Service) evidenceRecorder(ctx context.Context, jobID uuid.UUID, stage State) func(EvidenceSizes) {
	return func(sizes EvidenceSizes) {
		s.Trace.record(ctx, s.Log, jobID, TraceEvent{
			Stage: string(stage), Kind: "evidence",
			Payload: map[string]any{
				"detail": fmt.Sprintf("%d assembled evidence tokens", sizes.Tokens),
				"tokens": sizes.Tokens,
				"rows":   evidenceRowSizes(sizes.Rows),
			},
		})
	}
}

func (s *Service) writeStep(ctx context.Context, job store.ResearchJob) (StepResult, error) {
	if s.Writer.Model == nil || s.Writer.Store == nil {
		return StepResult{Next: Reviewing}, nil
	}
	var plan Plan
	if err := json.Unmarshal(job.Plan, &plan); err != nil {
		return StepResult{}, err
	}
	deps := s.Writer
	deps.Partial = job.SpendUSD >= job.BudgetUSD
	deps.Unanswered = s.unansweredNames(job.ID, plan)
	deps.Thin = s.thinNames(job.ID, plan)
	if s.priorNotesJob != job.ID {
		s.priorDraftNotes = nil
		s.priorNotesJob = job.ID
	}
	notes := dedupeNotes(append(append([]string{}, s.priorDraftNotes...), s.nextDraftNotes...))
	deps.DraftNotes = notes
	s.priorDraftNotes = notes
	s.nextDraftNotes = nil
	if resolver, ok := s.Harvest.Store.(titleResolver); ok {
		deps.Scope = s.resolveScope(ctx, resolver, plan)
	}
	deps.Continues = s.continuationOf(ctx, job)
	deps.Model = s.Trace.traced(ctx, s.Log, job.ID, TraceEvent{Stage: string(Writing), Kind: "write"}, deps.Model)
	deps.OnEvidence = s.evidenceRecorder(ctx, job.ID, Writing)
	s.prepareStatus(ctx, job, &plan, writingStatusPhase(job.ReviewRounds+1))
	stopTicks := s.startWriteTicks(ctx, job, plan, job.ReviewRounds+1)
	rep, err := Write(ctx, job, plan, job.ReviewRounds+1, deps)
	stopTicks()
	if err != nil {
		s.Trace.record(ctx, s.Log, job.ID, TraceEvent{
			Stage: string(Writing), Kind: "assemble", Payload: map[string]any{"error": err.Error()},
		})
		return StepResult{}, err
	}
	s.Trace.record(ctx, s.Log, job.ID, TraceEvent{
		Stage: string(Writing), Kind: "assemble",
		Payload: map[string]any{
			"revision": job.ReviewRounds + 1, "sections": len(rep.Sections),
			"synthesis": len(rep.Synthesis), "sources": len(rep.Sources),
			"open_questions": len(rep.OpenQuestions), "partial": rep.Partial,
			"unanswered":            rep.Unanswered,
			"relation_dispositions": rep.RelationDispositions,
			"relations_omitted":     rep.RelationsOmitted,
		},
	})
	if s.Hub != nil {
		reviewRevision := job.ReviewRounds + 1
		phase := "writing"
		if reviewRevision > 1 {
			phase = "rewriting"
		}
		s.prepareStatus(ctx, job, &plan, phase)
		nextState := Reviewing
		if !s.reviewCaps().ReviewAllowed(job.ReviewRounds) {
			nextState = Done
		}
		s.Hub.Publish(job.ID.String(), Event{Name: "progress", Detail: map[string]any{
			"job_id": job.ID.String(), "state": string(nextState), "sections": len(rep.Sections),
			"revision": reviewRevision,
		}})
	}
	if !s.reviewCaps().ReviewAllowed(job.ReviewRounds) {
		return StepResult{Next: Done, Reason: reasonReviewRewriteCap}, nil
	}
	return StepResult{Next: Reviewing}, nil
}

// writeTickInterval is how often a synthetic section tick names the next
// sub-question while the report is being written. The writer is one model call,
// so this pace is an estimate, not real per-section measurement.
const writeTickInterval = 5 * time.Second

func writingStatusPhase(revision int) string {
	if revision > 1 {
		return "rewriting"
	}
	return "writing"
}

// startWriteTicks emits synthetic per-section progress while the report writer
// runs. Each tick carries the sub-question's text, index, total, and the
// passages stored during harvest, so the reading card and writing card stay
// linked. The returned stop function ends the ticker.
func (s *Service) startWriteTicks(ctx context.Context, job store.ResearchJob, plan Plan, revision int) func() {
	if s.Hub == nil || len(plan.SubQuestions) == 0 {
		return func() {}
	}
	tickCtx, cancel := context.WithCancel(ctx)
	go func() {
		total := len(plan.SubQuestions)
		index := 0
		emit := func() {
			sub := plan.SubQuestions[index]
			detail := map[string]any{
				"job_id": job.ID.String(), "state": string(Writing), "revision": revision,
				"sub_question": sub.ID, "sub_question_text": sub.Text,
				"sub_question_index": index + 1, "sub_question_total": total,
				"text": sub.Text,
			}
			s.attachStatusLines(job.ID, writingStatusPhase(revision), detail)
			if passages := s.nextPassages(job.ID, nil, maxReadingPassages); len(passages) > 0 {
				detail["passages"] = passages
			}
			s.Hub.Publish(job.ID.String(), Event{Name: "progress", Detail: detail})
		}
		emit()
		ticker := time.NewTicker(writeTickInterval)
		defer ticker.Stop()
		for {
			select {
			case <-tickCtx.Done():
				return
			case <-ticker.C:
				if index < total-1 {
					index++
				}
				emit()
			}
		}
	}()
	return cancel
}

// continuationOf describes the report a follow-up extends, or nil for a first report.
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
		return nil
	}
	return out
}

// parentReport reads the report a follow-up extends. It returns the question from
// the parent's own row even when the report is missing, because the question alone
// is enough to say what "these" refers to.
func (s *Service) parentReport(ctx context.Context, job store.ResearchJob) *Continuation {
	if job.FollowUpOf == uuid.Nil {
		return nil
	}
	out := &Continuation{}
	if parent, err := s.Engine.Backend.Get(ctx, job.FollowUpOf); err == nil {
		out.Question = parent.Question
	}
	if s.Writer.Store != nil {
		if rep, err := s.Writer.Store.LatestReport(ctx, job.FollowUpOf); err == nil {
			out.Summary = rep.Summary
			out.Works = citedTitles(rep)
		}
	}
	if strings.TrimSpace(out.Question) == "" && strings.TrimSpace(out.Summary) == "" {
		return nil
	}
	return out
}

// maxContinuationWorks bounds the cited titles quoted back to the planner. A long
// report can cite forty; the point is the field it worked in, not the bibliography.
const maxContinuationWorks = 12

// citedTitles lists the works a report cited, in citation order and without repeats.
func citedTitles(rep report.Report) []string {
	seen := make(map[string]bool, len(rep.Sources))
	out := make([]string, 0, maxContinuationWorks)
	for _, src := range rep.Sources {
		title := strings.TrimSpace(src.Title)
		if title == "" || seen[title] {
			continue
		}
		seen[title] = true
		out = append(out, title)
		if len(out) == maxContinuationWorks {
			break
		}
	}
	return out
}

func (s *Service) reviewStep(ctx context.Context, job store.ResearchJob) (StepResult, error) {
	if s.Writer.Model == nil || s.Writer.Store == nil {
		return StepResult{Next: Done}, nil
	}
	if job.SpendUSD >= job.BudgetUSD {
		return StepResult{Next: Done, Reason: "budget_exhausted"}, nil
	}
	rep, err := s.Writer.Store.LatestReport(ctx, job.ID)
	if err != nil {
		rep = report.Report{Question: job.Question}
	}
	reviewDeps := s.Writer
	reviewDeps.Model = s.Trace.traced(ctx, s.Log, job.ID, TraceEvent{Stage: string(Reviewing), Kind: "review"}, s.Writer.Model)
	reviewDeps.OnEvidence = s.evidenceRecorder(ctx, job.ID, Reviewing)
	var plan Plan
	if len(job.Plan) > 0 {
		_ = json.Unmarshal(job.Plan, &plan)
	}
	draft, err := Review(ctx, job, plan, rep, reviewDeps)
	if err != nil {
		return s.skipReview(ctx, job, err)
	}
	if s.Hub != nil {
		s.prepareStatus(ctx, job, &plan, "reviewing")
		reviewDetail := map[string]any{
			"job_id": job.ID.String(), "state": string(Reviewing), "sections": len(rep.Sections),
			"revision": job.ReviewRounds + 1,
		}
		s.attachStatusLines(job.ID, "reviewing", reviewDetail)
		s.Hub.Publish(job.ID.String(), Event{Name: "progress", Detail: reviewDetail})
	}
	relationGaps := skeletonGaps(plan, rep)
	draftNotes := append([]string{}, relationGaps...)
	for _, claim := range draft.Unsupported {
		if trimmed := strings.TrimSpace(claim); trimmed != "" {
			draftNotes = append(draftNotes, "The evidence does not support this claim; drop it or support it from evidence already cited: "+trimmed)
		}
	}
	var tensionGaps []string
	for _, tension := range draft.Tensions {
		sentence := tension.Sentence()
		if sentence == "" {
			continue
		}
		if tension.NeedsEvidence {
			tensionGaps = append(tensionGaps, "A tension the draft did not report needs evidence: "+sentence)
			continue
		}
		draftNotes = append(draftNotes, "The evidence shows a tension the draft did not report. Resolve it in the draft from evidence already cited, or explain the scope difference in the contradiction's note: "+sentence)
	}
	reviewGaps := append(append([]string{}, draft.Gaps...), tensionGaps...)
	reviewVersion, _ := s.Writer.Loader.Version(reviewPromptFile)
	if recorder, ok := s.Writer.Store.(reviewVersionRecorder); ok && reviewVersion != "" {
		if err := recorder.SetReportReviewVersion(ctx, job.ID, job.ReviewRounds+1, reviewVersion); err != nil && s.Log != nil {
			s.Log.Warn("research_review", "outcome", "failed", "operation", "record_version", "job_id", job.ID.String(), "error", err.Error())
		}
	}
	payload := map[string]any{
		"unsupported": draft.Unsupported, "gaps": draft.Gaps,
		"tensions":    draft.Tensions,
		"draft_notes": draftNotes, "rounds": job.ReviewRounds, "prompt_version": reviewVersion,
		"relation_gaps":         relationGaps,
		"relation_dispositions": rep.RelationDispositions,
	}
	caps := s.reviewCaps()
	payload["gap_round_cap"] = caps.GapRounds
	step := StepResult{Next: Done}
	usedRounds := job.ReviewRounds
	switch {
	case len(reviewGaps) > 0 && job.ReviewRounds < caps.GapRounds && job.SpendUSD < job.BudgetUSD:
		step = StepResult{Next: Harvesting, Reason: reasonReviewGaps}
		s.nextGaps = reviewGaps
		usedRounds = job.ReviewRounds + 1
		if len(draftNotes) > 0 {
			s.nextDraftNotes = append(s.nextDraftNotes, draftNotes...)
		}
		s.noteReviewLoop(ctx, job, reviewGaps)
	case len(draftNotes) > 0 && job.ReviewRounds < min(1, caps.RewriteRounds) && job.SpendUSD < job.BudgetUSD:
		step = StepResult{Next: Writing, Reason: reasonReviewRewrite}
		s.nextDraftNotes = append(s.nextDraftNotes, draftNotes...)
		s.noteRewrite(ctx, job, draftNotes)
	case len(draft.Unsupported) > 0 && job.ReviewRounds < caps.RewriteRounds && job.SpendUSD < job.BudgetUSD:
		step = StepResult{Next: Writing, Reason: reasonReviewRewrite}
		s.nextDraftNotes = append(s.nextDraftNotes, draftNotes...)
		s.noteRewrite(ctx, job, draftNotes)
	case len(reviewGaps)+len(draftNotes) > 0:
		step.Reason = reasonReviewGapsUnresolved
		unresolved := append(append([]string{}, reviewGaps...), draftNotes...)
		payload["unresolved"] = unresolved
		s.noteUnresolved(ctx, job, unresolved)
	}
	if _, ok := payload["unresolved"]; !ok && len(reviewGaps) > 0 && step.Reason != reasonReviewGaps {
		payload["unresolved"] = reviewGaps
	}
	payload["gap_rounds_used"] = usedRounds
	s.Trace.record(ctx, s.Log, job.ID, TraceEvent{
		Stage: string(Reviewing), Kind: "review_verdict", Payload: payload,
	})
	return step, nil
}

func (s *Service) skipReview(ctx context.Context, job store.ResearchJob, err error) (StepResult, error) {
	s.Trace.record(ctx, s.Log, job.ID, TraceEvent{
		Stage: string(Reviewing), Kind: "review_skipped", Payload: map[string]any{"error": err.Error()},
	})
	if s.Log != nil {
		s.Log.Warn("research_review", "outcome", "skipped", "job_id", job.ID.String(), "error", err.Error())
	}
	return StepResult{Next: Done}, nil
}

// reasonFocusWorksUnavailable is how a confined search fails when the library lacks its works.
const reasonFocusWorksUnavailable = "focus_works_unavailable"

// reasonReviewGaps is the transition a review takes back to harvest with work left.
const reasonReviewGaps = "review_gaps"

const reasonReviewRewrite = "review_rewrite"

// reasonReviewGapsUnresolved marks a report that finished with a gap the review would have harvested again.
const reasonReviewGapsUnresolved = "review_gaps_unresolved"

// reasonReviewRewriteCap marks a rewritable review round that stands as the final report.
const reasonReviewRewriteCap = "review_rewrite_cap"

// comparePairUncovered checks each work a confined comparison names before the harvest
// spends its budget. A work with no passage for the question cannot be compared, so the
// job fails early and names corpus works that do cover the subject.
func (s *Service) comparePairUncovered(ctx context.Context, job store.ResearchJob, plan Plan, scope *SubQuestionScope) string {
	if scope == nil || len(scope.DocumentIDs) == 0 || !shapeFor(plan.Method).everyWorkRead {
		return ""
	}
	if s.Harvest.Retriever == nil {
		return ""
	}
	const reasonCompareWorkUncovered = "compare_work_uncovered"

	for i, id := range scope.DocumentIDs {
		name := scopeTitleAt(scope, i, id)
		resp, err := s.Harvest.Retriever.Search(ctx, search.SearchRequest{
			Query:       job.Question,
			DocumentIDs: []int64{id},
			Limit:       1,
			SkipRerank:  true,
			ProseOnly:   true,
		})
		if err != nil {
			continue
		}
		if len(resp.Hits) > 0 {
			continue
		}
		alternatives := s.alternativeWorks(ctx, job.Question, s.Harvest)
		return fmt.Sprintf("%s: %s has no evidence for this question%s",
			reasonCompareWorkUncovered, name, alternatives)
	}
	return ""
}

func scopeTitleAt(scope *SubQuestionScope, i int, id int64) string {
	if scope != nil && i < len(scope.Titles) && strings.TrimSpace(scope.Titles[i]) != "" {
		return scope.Titles[i]
	}
	return fmt.Sprintf("work %d", id)
}

func (s *Service) alternativeWorks(ctx context.Context, question string, deps HarvestDeps) string {
	if searcher, ok := s.Harvest.Store.(sourceSearcher); ok {
		found, err := searcher.SearchDocuments(ctx, store.SourceQuery{
			Text: question, Page: 1, PerPage: 3,
		})
		if err == nil && len(found.Works) > 0 {
			titles := make([]string, 0, len(found.Works))
			for _, work := range found.Works {
				if strings.TrimSpace(work.Title) != "" {
					titles = append(titles, work.Title)
				}
			}
			if len(titles) > 0 {
				return ". Other works in your library that cover this topic include: " + strings.Join(titles, ", ")
			}
		}
	}
	if deps.Retriever != nil {
		resp, err := deps.Retriever.Search(ctx, search.SearchRequest{
			Query: question, Limit: 20, SkipRerank: true, ProseOnly: true,
		})
		if err == nil {
			seen := map[string]bool{}
			titles := make([]string, 0, 3)
			for _, hit := range resp.Hits {
				title := strings.TrimSpace(hit.Title)
				if title == "" || seen[strings.ToLower(title)] {
					continue
				}
				seen[strings.ToLower(title)] = true
				titles = append(titles, title)
				if len(titles) == 3 {
					break
				}
			}
			if len(titles) > 0 {
				return ". Other works in your library that cover this topic include: " + strings.Join(titles, ", ")
			}
		}
	}
	return ""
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
	deps.Ledger = s.ledgerFor(job.ID)
	if s.Hub != nil {
		s.prepareStatus(ctx, job, &plan, "harvesting")
		deps.Emit = func(event string, detail map[string]any) {
			if detail == nil {
				detail = map[string]any{}
			}
			detail["job_id"] = job.ID.String()
			if phase, _ := detail["phase"].(string); phase != "" {
				s.prepareStatus(ctx, job, &plan, phase)
				s.attachStatusLines(job.ID, phase, detail)
			}
			s.Hub.Publish(job.ID.String(), Event{Name: event, Detail: detail})
		}
	}
	if len(s.nextGaps) > 0 {
		deps.Gaps = s.nextGaps
		s.nextGaps = nil
		s.lastGapText = make(map[string]string, len(deps.Gaps))
		for i, gap := range deps.Gaps {
			s.lastGapText[gapIDForReviewPass(job, i)] = gap
		}
	}
	deps.Method = s.methodSections()
	if resolver, ok := s.Harvest.Store.(titleResolver); ok {
		if scope := s.resolveScope(ctx, resolver, plan); scope != nil {
			deps.Scope = scope
		}
		plan = s.resolvePins(ctx, resolver, plan)
	}
	if plan.FocusOnly && deps.Scope == nil {
		return StepResult{Next: Failed, Reason: reasonFocusWorksUnavailable}, nil
	}
	if reason := s.comparePairUncovered(ctx, job, plan, deps.Scope); reason != "" {
		return StepResult{Next: Failed, Reason: reason}, nil
	}
	deps.ExtraWorks = s.extraWorks(ctx, plan)
	deps.ExcludeDocumentIDs = s.excludedDocuments(ctx, plan)
	if parent := s.parentReport(ctx, job); parent != nil {
		deps.StandingQuestion = parent.Question
	}
	deps.Trace = s.Trace
	s.Trace.record(ctx, s.Log, job.ID, TraceEvent{
		Stage: string(Harvesting), Kind: "plan",
		Payload: map[string]any{
			"sub_questions": plan.SubQuestions, "gaps": deps.Gaps,
			"gap_round": job.ReviewRounds, "gap_cap": s.reviewCaps().GapRounds,
			"scope": deps.Scope, "extra_works": deps.ExtraWorks,
			"standing_question": deps.StandingQuestion, "candidates": harvestCandidates,
			"max_tool_calls": s.Harvest.Config.MaxToolCalls, "concurrency": s.Harvest.Config.Concurrency,
		},
	})
	result, err := Harvest(ctx, job, plan, deps)
	if err != nil {
		return StepResult{}, err
	}
	if result.Empty() {
		if job.Scope.NewsMode == store.NewsOnly {
			return StepResult{Next: Failed, Reason: "no_evidence_news_scope"}, nil
		}
		if !job.Scope.IncludeJournalism {
			return StepResult{Next: Failed, Reason: "no_evidence_exclude_news"}, nil
		}
		return StepResult{Next: Failed, Reason: "no_evidence"}, nil
	}
	s.lastUnanswered = result.Unanswered
	s.lastUnansweredJob = job.ID
	s.lastThin = result.Thin
	s.lastThinJob = job.ID
	if s.postHarvestPauses(job) {
		coverage := s.coverageFor(ctx, store.ResearchJob{ID: job.ID, Plan: job.Plan, Checkpoint: store.CheckpointPostHarvest})
		if s.Hub != nil {
			s.Hub.Publish(job.ID.String(), Event{Name: "checkpoint", Detail: map[string]any{
				"job_id": job.ID.String(), "state": string(AwaitingReview),
				"phase": store.CheckpointPostHarvest, "coverage": coverage,
			}})
		}
		return StepResult{Next: AwaitingReview, EvidenceDelta: result.Evidence, Checkpoint: store.CheckpointPostHarvest}, nil
	}
	return StepResult{Next: Writing, EvidenceDelta: result.Evidence}, nil
}

func (s *Service) postHarvestPauses(job store.ResearchJob) bool {
	if !s.PostHarvestCheckpoint {
		return false
	}
	if job.FollowUpOf != uuid.Nil {
		return false
	}
	if job.Method == simpleRetrievalMethod {
		return false
	}
	return job.ReviewRounds == 0
}

func (s *Service) thinNames(jobID uuid.UUID, plan Plan) []string {
	if len(s.lastThin) == 0 || s.lastThinJob != jobID {
		return nil
	}
	text := make(map[string]string, len(plan.SubQuestions)+len(s.lastGapText))
	for _, sub := range plan.SubQuestions {
		text[sub.ID] = sub.Text
	}
	for id, gap := range s.lastGapText {
		text[id] = gap
	}
	out := make([]string, 0, len(s.lastThin))
	for _, id := range s.lastThin {
		if sentence, ok := text[id]; ok {
			out = append(out, sentence)
			continue
		}
		out = append(out, id)
	}
	return out
}

func (s *Service) unansweredNames(jobID uuid.UUID, plan Plan) []string {
	if len(s.lastUnanswered) == 0 || s.lastUnansweredJob != jobID {
		return nil
	}
	text := make(map[string]string, len(plan.SubQuestions)+len(s.lastGapText))
	for _, sub := range plan.SubQuestions {
		text[sub.ID] = sub.Text
	}
	for id, gap := range s.lastGapText {
		text[id] = gap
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

func (s *Service) vocabularyCandidates(ctx context.Context, job store.ResearchJob) []store.VocabularyCandidate {
	if !s.VocabularyEnabled || s.Vocabulary == nil {
		return nil
	}
	candidates, err := s.Vocabulary.MatchVocabulary(ctx, job.Question, store.DefaultVocabularyMatchLimit)
	if err != nil {
		if s.Log != nil {
			s.Log.Warn("research_vocabulary", "outcome", "failed", "job_id", job.ID.String())
		}
		return nil
	}
	if len(candidates) > 0 {
		terms := make([]string, 0, len(candidates))
		for _, c := range candidates {
			terms = append(terms, c.Slug)
		}
		s.Trace.record(ctx, s.Log, job.ID, TraceEvent{Stage: string(Planning), Kind: "vocabulary", Payload: map[string]any{"candidates": terms}})
	}
	return candidates
}

func (s *Service) planStep(ctx context.Context, job store.ResearchJob) (StepResult, error) {
	if job.Method == simpleRetrievalMethod {
		return s.simpleRetrievalStep(ctx, job)
	}
	if s.Model == nil {
		return StepResult{}, fmt.Errorf("research: model not configured")
	}
	if s.Hub != nil {
		s.preparePlanningStatus(ctx, job)
	}
	facets := s.Facets
	if s.Ground != nil {
		if got, err := s.Ground.ListFacets(ctx); err == nil {
			facets = got
		}
	}
	vocabulary := s.vocabularyCandidates(ctx, job)
	plan, err := DraftPlanScoped(ctx, s.Trace.traced(ctx, s.Log, job.ID, TraceEvent{Stage: string(Planning), Kind: "plan"}, s.Model),
		s.Loader, facets, job.Question, job.Method, s.MethodNames, job.FocusWorks, s.parentReport(ctx, job), job.Scope,
		s.sectionsOf(job.Method), vocabulary)
	if err != nil {
		s.Trace.record(ctx, s.Log, job.ID, TraceEvent{
			Stage: string(Planning), Kind: "plan_rejected", Payload: map[string]any{"error": err.Error()},
		})
		return StepResult{}, err
	}
	plan = mergeFocusWorks(plan, job.FocusWorks)
	plan.FocusOnly = job.FocusOnly
	plan.FocusSuggestions = s.suggestFocusWorks(ctx, job, plan)
	s.Trace.record(ctx, s.Log, job.ID, TraceEvent{Stage: string(Planning), Kind: "plan_accepted", Payload: plan})
	raw, err := json.Marshal(plan)
	if err != nil {
		return StepResult{}, err
	}
	if job.FollowUpOf != uuid.Nil {
		return StepResult{Next: Harvesting, Plan: raw}, nil
	}
	if err := s.planTurn(ctx, job, plan); err != nil && s.Log != nil {
		s.Log.Warn("research_conversation", "outcome", "failed", "operation", "plan_turn", "job_id", job.ID.String())
	}
	return StepResult{Next: AwaitingReview, Plan: raw}, nil
}

func focusChanged(before, after Plan) bool {
	left := append([]string{}, namedPlanWorks(before)...)
	right := append([]string{}, namedPlanWorks(after)...)
	if len(left) != len(right) {
		return true
	}
	for i := range left {
		if !strings.EqualFold(strings.TrimSpace(left[i]), strings.TrimSpace(right[i])) {
			return true
		}
	}
	return false
}

func mergeFocusWorks(plan Plan, works []string) Plan {
	pinned := make(map[string]bool, len(works))
	for _, work := range works {
		if key := strings.ToLower(strings.TrimSpace(work)); key != "" {
			pinned[key] = true
		}
	}
	seen := make(map[string]bool, len(plan.Concepts))
	sources := 0
	for i, concept := range plan.Concepts {
		key := strings.ToLower(strings.TrimSpace(concept.Term))
		seen[key] = true
		if isSourceKind(concept.Kind) {
			sources++
			if pinned[key] && isWorkKind(concept.Kind) {
				plan.Concepts[i].AddedByReader = true
			}
			if pinned[key] && strings.EqualFold(strings.TrimSpace(concept.Kind), "actor") {
				plan.Concepts[i].Kind = "work"
				plan.Concepts[i].AddedByReader = true
			}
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
		Plan: plan, Error: job.Error, PlanRevision: job.PlanRevision, Scope: job.Scope,
		Evidence: job.Evidence, ReviewRounds: job.ReviewRounds,
		Checkpoint: job.Checkpoint,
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

func (s *Service) MethodSummaries() []map[string]any {
	out := make([]map[string]any, 0, len(s.MethodNames))
	for _, name := range s.MethodNames {
		entry := map[string]any{"name": name}
		if s.Methods != nil {
			if method, err := s.Methods.Get(name); err == nil {
				if method.Description != "" {
					entry["description"] = method.Description
				}
				if method.WhenToUse != "" {
					entry["when_to_use"] = method.WhenToUse
				}
				if method.WorksMode != "" {
					entry["works_mode"] = method.WorksMode
				}
				if method.Requires.StatedRange {
					entry["needs_range"] = true
				}
				if !method.Requires.Empty() {
					entry["requirement"] = requirementSummary(method.Requires)
				}
			}
		}
		out = append(out, entry)
	}
	return out
}

func requirementSummary(req skills.Requirements) string {
	if req.Summary != "" {
		return req.Summary
	}
	var parts []string
	if req.MinWorks > 0 {
		parts = append(parts, fmt.Sprintf("At least %d works", req.MinWorks))
	}
	if req.MinPeriods > 0 {
		parts = append(parts, fmt.Sprintf("At least %d periods", req.MinPeriods))
	}
	if req.StatedRange {
		parts = append(parts, "A stated period or all time")
	}
	return strings.Join(parts, ". ")
}

// MethodRequirements is the declaration each loaded method carries, keyed by name,
// so the create and plan paths check the same text the panel renders.
func (s *Service) MethodRequirements() map[string]skills.Requirements {
	out := map[string]skills.Requirements{}
	if s.Methods == nil {
		return skills.ShippedRequirements()
	}
	for _, name := range s.MethodNames {
		if method, err := s.Methods.Get(name); err == nil && !method.Requires.Empty() {
			out[name] = method.Requires
		}
	}
	return out
}

func (s *Service) settleArrows(ctx context.Context, job store.ResearchJob, stored, plan Plan) (Plan, error) {
	if !planChanged(stored, plan) {
		return plan, nil
	}
	plan, err := s.redraftArrows(ctx, job, plan)
	if err != nil {
		return Plan{}, err
	}
	plan, err = Normalize(plan, s.MethodNames)
	if err != nil {
		return Plan{}, fmt.Errorf("%w: %w", ErrPlanInvalid, err)
	}
	return plan, nil
}

func (s *Service) redraftArrows(ctx context.Context, job store.ResearchJob, plan Plan) (Plan, error) {
	if s.Model == nil {
		return Plan{}, fmt.Errorf("%w: the model that redraws them is not configured", ErrRelationsUnderived)
	}
	updated, err := rederiveRelations(ctx, s.Model, s.Loader, job.Question, plan)
	if err != nil {
		if s.Log != nil {
			s.Log.Warn("research", "outcome", "failed", "operation", "rederive_relations", "job_id", job.ID.String(), "error", err.Error())
		}
		return Plan{}, fmt.Errorf("%w: %v", ErrRelationsUnderived, err)
	}
	return updated, nil
}

func (s *Service) UpdatePlan(ctx context.Context, owner string, id uuid.UUID, revision int, plan Plan) (View, error) {
	calls := &usage.Recorder{}
	ctx = usage.WithRecorder(ctx, calls)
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
	hold := fallbackHoldFor(job)
	ctx = model.WithFallbackHold(ctx, hold)
	defer s.Engine.persistFallbackHold(context.WithoutCancel(ctx), job, hold)
	var stored Plan
	if len(job.Plan) > 0 {
		if err := json.Unmarshal(job.Plan, &stored); err != nil {
			return View{}, err
		}
	}
	plan, err = applyEdits(ctx, s.Model, s.Loader, stored, plan)
	if err != nil {
		return View{}, fmt.Errorf("%w: %w", ErrPlanInvalid, err)
	}
	if len(plan.ExcludedWorks) == 0 && len(stored.ExcludedWorks) > 0 {
		plan.ExcludedWorks = stored.ExcludedWorks
	}
	plan.ExcludedWorks = normalizeExcludedWorks(plan.ExcludedWorks)
	plan = markReaderAdditionsFromStored(stored, plan)
	plan, err = Normalize(plan, s.MethodNames)
	if err != nil {
		return View{}, fmt.Errorf("%w: %w", ErrPlanInvalid, err)
	}
	plan, err = s.settleArrows(ctx, job, stored, plan)
	if err != nil {
		return View{}, err
	}
	if focusChanged(stored, plan) {
		plan.FocusSuggestions = s.suggestFocusWorks(ctx, job, plan)
	} else {
		plan.FocusSuggestions = stored.FocusSuggestions
	}
	raw, err := json.Marshal(plan)
	if err != nil {
		return View{}, err
	}
	updated, err := s.updater().UpdateResearchPlan(ctx, id, revision, raw, plan.Method)
	if err != nil {
		return View{}, err
	}
	s.recordPlanSpend(ctx, job, calls.Records())
	s.refreshPlanTurn(ctx, updated, plan)
	return s.Get(ctx, owner, id)
}

// ClearCheckpoint discards harvests, evidence and round counters for a stopped
// job so the reader's edited plan starts fresh rather than resuming old reading.
func (s *Service) ClearCheckpoint(ctx context.Context, owner string, id uuid.UUID) error {
	job, err := s.ownJob(ctx, owner, id)
	if err != nil {
		return err
	}
	if job.State != string(AwaitingReview) {
		return store.ErrWrongState
	}
	clearer, ok := s.Store.(interface {
		ClearResearchCheckpoint(ctx context.Context, id uuid.UUID) error
	})
	if !ok {
		return nil
	}
	if err := clearer.ClearResearchCheckpoint(ctx, id); err != nil {
		return err
	}
	updated, err := s.Engine.Backend.Get(ctx, id)
	if err == nil && len(updated.Plan) > 0 {
		var plan Plan
		if err := json.Unmarshal(updated.Plan, &plan); err == nil {
			s.refreshPlanTurn(ctx, updated, plan)
		}
	}
	return nil
}

func (s *Service) EditPlan(ctx context.Context, owner string, id uuid.UUID, instruction, method string) (View, string, error) {
	calls := &usage.Recorder{}
	ctx = usage.WithRecorder(ctx, calls)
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
	hold := fallbackHoldFor(job)
	ctx = model.WithFallbackHold(ctx, hold)
	defer s.Engine.persistFallbackHold(context.WithoutCancel(ctx), job, hold)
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
		revised, err = RevisePlan(ctx, s.Model, s.Loader, current, methodSwitchInstruction(method), s.MethodNames)
		if err != nil {
			return View{}, "", fmt.Errorf("research: switch method: %w", err)
		}
	}
	if switched {
		revised.Method = method
	}
	revised.ExcludedWorks = normalizeExcludedWorks(append(append([]string{}, current.ExcludedWorks...), revised.ExcludedWorks...))
	if !contains(s.MethodNames, revised.Method) {
		return View{}, "", fmt.Errorf("research: unknown method %q", revised.Method)
	}
	revised.FocusSuggestions = s.suggestFocusWorks(ctx, job, revised)
	raw, err := json.Marshal(revised)
	if err != nil {
		return View{}, "", err
	}
	updated, err := s.updater().UpdateResearchPlan(ctx, id, job.PlanRevision, raw, revised.Method)
	if err != nil {
		return View{}, "", err
	}
	s.recordPlanSpend(ctx, job, calls.Records())
	s.refreshPlanTurn(ctx, updated, revised)
	view, err := s.Get(ctx, owner, id)
	if err != nil {
		return View{}, "", err
	}
	return view, describePlanChange(current, revised, instruction, switched), nil
}

func methodSwitchInstruction(method string) string {
	return fmt.Sprintf(
		"Use the %s method. Rewrite the sub-questions so they ask what that method asks. "+
			"Leave the concepts and relations as they are unless the method makes one of them wrong.",
		method,
	)
}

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

func diffWorks(before, after Plan) (added, removed int) {
	return diffTerms(before, after, isSourceKind)
}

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
	if job.Checkpoint == store.CheckpointPostHarvest {
		if _, err := s.Engine.RunJob(context.WithoutCancel(ctx), "writer", id); err != nil {
			view, gerr := s.Get(ctx, owner, id)
			if gerr == nil && view.State == string(AwaitingReview) {
				return view, nil
			}
			return View{}, err
		}
		return s.Get(ctx, owner, id)
	}
	if len(job.Plan) == 0 {
		if _, err := s.Engine.RunJob(context.WithoutCancel(ctx), "planner", id); err != nil {
			view, gerr := s.Get(ctx, owner, id)
			if gerr == nil && view.State == string(AwaitingReview) {
				return view, nil
			}
			return View{}, err
		}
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

// Stop pauses a running job and puts its plan back under review. Unlike Cancel it
// leaves the job alive, because a reader who stops a run usually wants to change
// the plan rather than throw the question away.
func (s *Service) Stop(ctx context.Context, owner string, id uuid.UUID) (View, error) {
	job, err := s.ownJob(ctx, owner, id)
	if err != nil {
		return View{}, err
	}
	switch state := State(job.State); {
	case state == AwaitingReview:
		if job.Checkpoint == store.CheckpointPostHarvest {
			if err := s.Engine.Backend.SetCheckpoint(ctx, id, ""); err != nil {
				return View{}, err
			}
			job.Checkpoint = ""
			return s.Get(ctx, owner, id)
		}
		return viewOf(job), nil
	case Terminal(state):
		return View{}, store.ErrWrongState
	}
	if err := s.Engine.Stop(ctx, id, owner); err != nil {
		return View{}, err
	}
	view, err := s.Get(ctx, owner, id)
	if err != nil {
		return View{}, err
	}
	if stopped, err := s.Engine.Backend.Get(ctx, id); err == nil {
		s.stopTurn(ctx, stopped)
	}
	return view, nil
}

func (s *Service) own(ctx context.Context, owner string, id uuid.UUID) error {
	_, err := s.ownJob(ctx, owner, id)
	return err
}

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
	rep.Question = job.Question
	rep.Method = job.Method
	rep.Scope = storedReportScope(job)
	return rep, nil
}

func storedReportScope(job store.ResearchJob) *report.Scope {
	if len(job.Plan) == 0 {
		return nil
	}
	var plan Plan
	if err := json.Unmarshal(job.Plan, &plan); err != nil {
		return nil
	}
	return scopeOf(job, plan)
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
	out := ReportView{Summary: rep.Summary, OpenQuestions: rep.OpenQuestions, Glossary: rep.Glossary, Partial: rep.Partial}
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
		entry := map[string]any{
			"claim_a": c.ClaimA, "evidence_a": c.EvidenceA,
			"claim_b": c.ClaimB, "evidence_b": c.EvidenceB, "note": c.Note,
		}
		if len(c.ExtraA) > 0 {
			entry["extra_a"] = c.ExtraA
		}
		if len(c.ExtraB) > 0 {
			entry["extra_b"] = c.ExtraB
		}
		out.Contradictions = append(out.Contradictions, entry)
	}
	for _, d := range rep.RelationDispositions {
		entry := map[string]any{
			"from": d.From, "to": d.To, "predicate": d.Predicate,
			"why": d.Why, "status": d.Status, "evidence": d.Evidence,
		}
		if d.Note != "" {
			entry["note"] = d.Note
		}
		out.Relations = append(out.Relations, entry)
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
		if src.ReproducedWork != "" {
			entry["reproduced_work"] = src.ReproducedWork
		}
		if len(src.ReproducedAuthors) > 0 {
			entry["reproduced_authors"] = src.ReproducedAuthors
		}
		out.Sources = append(out.Sources, entry)
	}
	return out, nil
}

// SourceOption is one corpus work the checkpoint can add to a plan.
type SourceOption struct {
	ID         int64    `json:"id"`
	Title      string   `json:"title"`
	Authors    []string `json:"authors,omitempty"`
	Year       int      `json:"year,omitempty"`
	Kind       string   `json:"kind,omitempty"`
	SourceName string   `json:"source_name,omitempty"`
}

// SourceSearch is one page of a work search as the API answers it. Total excludes the
// works the reader already chose; Matched includes them, so a picker can say "all
// already chosen" rather than "no match".
type SourceSearch struct {
	Sources []SourceOption `json:"sources"`
	Total   int            `json:"total"`
	Matched int            `json:"matched"`
	Page    int            `json:"page"`
	PerPage int            `json:"per_page"`
}

type sourceSearcher interface {
	SearchDocuments(ctx context.Context, q store.SourceQuery) (store.SourcePage, error)
}

// SearchSources finds corpus works by title, author, publication or subject, one page
// at a time, skipping the works the reader has already chosen.
func (s *Service) SearchSources(ctx context.Context, q SourceQuery) (SourceSearch, error) {
	searcher, ok := s.Harvest.Store.(sourceSearcher)
	if !ok {
		return SourceSearch{Sources: []SourceOption{}, Page: 1, PerPage: SourcePageSize}, nil
	}
	found, err := searcher.SearchDocuments(ctx, store.SourceQuery{
		Text: q.Text, Kinds: q.Kinds, Excluded: q.Excluded,
		Page: q.Page, PerPage: SourcePageSize,
	})
	if err != nil {
		return SourceSearch{}, err
	}
	out := make([]SourceOption, 0, len(found.Works))
	for _, doc := range found.Works {
		out = append(out, SourceOption{
			ID: doc.ID, Title: doc.Title, Authors: doc.Author,
			Year: doc.Year, Kind: doc.Kind, SourceName: doc.SourceName,
		})
	}
	return SourceSearch{
		Sources: out, Total: found.Total, Matched: found.Matched,
		Page: max(q.Page, 1), PerPage: SourcePageSize,
	}, nil
}

func dedupeNotes(notes []string) []string {
	seen := make(map[string]bool, len(notes))
	out := make([]string, 0, len(notes))
	for _, note := range notes {
		if note == "" || seen[note] {
			continue
		}
		seen[note] = true
		out = append(out, note)
	}
	return out
}

// SourcePageSize is how many works one page of a picker shows.
const SourcePageSize = 20

// SourceQuery is a picker's request: what to search for, which media types it may show,
// which works are already chosen, and which page it wants.
type SourceQuery struct {
	Text     string
	Kinds    []string
	Excluded []string
	Page     int
}
