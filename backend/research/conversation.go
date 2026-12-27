package research

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/report"
)

// ConversationWriter turns research steps into chat turns. A nil writer leaves
// a job without a conversation, which is what a caller that only wants the API
// gets.
type ConversationWriter interface {
	AppendResearchTurn(ctx context.Context, turn store.ResearchTurn) (uuid.UUID, error)
	ResearchJobConversation(ctx context.Context, jobID uuid.UUID) (uuid.UUID, bool)
}

// FocusSuggestions are candidate focus works the corpus search found for a plan,
// split into books and articles so the reader can decide which to add.
type FocusSuggestions struct {
	Books      []planWork `json:"books"`
	Articles   []planWork `json:"articles"`
	Loading    bool       `json:"loading,omitempty"`
	NoneReason string     `json:"none_reason,omitempty"`
}

// planPayload is what the chat view renders for a plan turn.
type planPayload struct {
	JobID        string              `json:"job_id"`
	Question     string              `json:"question"`
	State        string              `json:"state"`
	Version      string              `json:"version"`
	Method       string              `json:"method"`
	SubQuestions []planSubQuestion   `json:"sub_questions"`
	Concepts     []planConceptOption `json:"concepts"`
	Relations    []planRelation      `json:"relations"`
	Glossary     []GlossaryEntry     `json:"glossary,omitempty"`
	// Works are the sources the plan is grounded in, with the author and year
	// the corpus records. Kept out of Concepts: an author is not an idea to
	// investigate.
	Works  []planWork `json:"works,omitempty"`
	Expect []planWork `json:"expect,omitempty"`
	// FocusSuggestions are corpus works not already named in the plan, with a
	// generated rationale for adding them.
	FocusSuggestions *FocusSuggestions `json:"focus_suggestions,omitempty"`
	// Scoped is whether the harvest will read only these works.
	Scoped bool `json:"scoped,omitempty"`
	// FocusOnly is the reader's own choice to confine the search to the named works.
	// The card and the panel both show it, so the switch a reader set is visible on
	// the plan it produced.
	FocusOnly     bool      `json:"focus_only,omitempty"`
	Scope         planScope `json:"scope"`
	ExcludedWorks []string  `json:"excluded_works,omitempty"`
}

type planScope struct {
	Kinds             []string   `json:"kinds,omitempty"`
	IncludeJournalism bool       `json:"include_journalism"`
	NewsMode          string     `json:"news_mode"`
	PublishedAfter    *time.Time `json:"published_after,omitempty"`
	PublishedBefore   *time.Time `json:"published_before,omitempty"`
	RangeStated       bool       `json:"range_stated"`
}

func planScopeOf(scope store.JobScope) planScope {
	return planScope{
		Kinds:             scope.Kinds,
		IncludeJournalism: scope.IncludeJournalism,
		NewsMode:          scope.NewsMode,
		PublishedAfter:    scope.PublishedAfter,
		PublishedBefore:   scope.PublishedBefore,
		RangeStated:       scope.RangeStated,
	}
}

type planSubQuestion struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	// Rationale is what the reader sees under the question. Queries are
	// deliberately absent: they are model instructions, they read as noise,
	// and a person cannot act on them.
	Rationale string `json:"rationale,omitempty"`
}

type planConceptOption struct {
	// ID is required by the plan view's graph: a relation names two concept
	// ids, so a payload without them cannot be drawn — every node arrived with
	// no identity and every edge pointed at nothing.
	ID   string `json:"id"`
	Term string `json:"term"`
	Kind string `json:"kind"`
	// Gloss is what the diagram node shows, distinct from Sense so the drawing
	// does not restate the bullet above it.
	Gloss  string `json:"gloss,omitempty"`
	Period string `json:"period,omitempty"`
	Sense  string `json:"sense,omitempty"`
	// AddedByReader survives into the payload so a reloaded plan knows which
	// works the reader added, and therefore which may be taken back.
	AddedByReader bool `json:"added_by_reader,omitempty"`
}

type planRelation struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Relation string `json:"relation"`
	// Sentence is the readable form, so the view never renders ids.
	Sentence string `json:"sentence"`
	// Why is what the relation claims, shown under the arrow.
	Why string `json:"why,omitempty"`
}

// planWork is one source the plan is grounded in.
type planWork struct {
	Title string `json:"title"`
	// Author is the byline the corpus records, joined for display.
	Author string `json:"author,omitempty"`
	// Year is the publication year the corpus records. Zero when unknown, and
	// the view omits it rather than guessing.
	Year int `json:"year,omitempty"`
	// InCorpus is false when the plan named a work the corpus does not hold.
	// The view still shows it, because a reader deciding whether the plan points
	// the right way needs to know a source is outside the library.
	InCorpus      bool    `json:"in_corpus"`
	AddedByReader bool    `json:"added_by_reader,omitempty"`
	Kind          string  `json:"kind,omitempty"`
	URL           string  `json:"url,omitempty"`
	Why           string  `json:"why,omitempty"`
	Score         float64 `json:"score,omitempty"`
}

// planWorks resolves the titled works a plan reads, in plan order.
func (s *Service) planWorks(ctx context.Context, plan Plan) []planWork {
	seen := make(map[string]bool, len(plan.Concepts))
	out := make([]planWork, 0, 2)
	for _, concept := range plan.Concepts {
		if !isWorkKind(concept.Kind) {
			continue
		}
		term := strings.TrimSpace(concept.Term)
		if term == "" || seen[term] {
			continue
		}
		seen[term] = true
		out = append(out, planWork{Title: term, AddedByReader: concept.AddedByReader})
	}
	if len(out) == 0 {
		return nil
	}
	resolver, ok := s.Harvest.Store.(titleResolver)
	if !ok {
		return out
	}
	titles := make([]string, 0, len(out))
	for _, work := range out {
		titles = append(titles, work.Title)
	}
	found, err := resolver.ResolveDocumentTitles(ctx, titles)
	if err != nil {
		return out
	}
	for i := range out {
		doc, ok := found[out[i].Title]
		if !ok {
			continue
		}
		out[i].InCorpus = true
		out[i].Year = doc.Year
		out[i].Kind = doc.Kind
		out[i].URL = workURL(doc.Kind, doc.CanonicalURL, doc.MediaURL)
		if len(doc.Author) > 0 {
			out[i].Author = strings.Join(doc.Author, ", ")
		}
	}
	return out
}

// planTurn writes the plan into the conversation as a message. The plain
// content is the fallback a CLI or a screen reader reads; the payload is what
// the chat view renders.
func (s *Service) planTurn(ctx context.Context, job store.ResearchJob, plan Plan) error {
	if s.Conversations == nil {
		return nil
	}
	conv, ok := s.Conversations.ResearchJobConversation(ctx, job.ID)
	if !ok {
		return nil
	}
	payload := s.planPayload(ctx, job, plan)
	_, err := s.Conversations.AppendResearchTurn(ctx, store.ResearchTurn{
		ConversationID: conv, Kind: store.MessageKindResearchPlan,
		Content: planSummary(job.Question, plan), Payload: payload,
	})
	return err
}

func (s *Service) refreshPlanTurn(ctx context.Context, job store.ResearchJob, plan Plan) {
	if s.Conversations == nil {
		return
	}
	updater, ok := s.Conversations.(interface {
		ReplaceResearchPlanTurn(ctx context.Context, conversationID, jobID uuid.UUID, content string, payload any) (bool, error)
	})
	if !ok {
		return
	}
	conv, found := s.Conversations.ResearchJobConversation(ctx, job.ID)
	if !found {
		return
	}
	if _, err := updater.ReplaceResearchPlanTurn(ctx, conv, job.ID, planSummary(job.Question, plan), s.planPayload(ctx, job, plan)); err != nil && s.Log != nil {
		s.Log.Warn("research_conversation", "outcome", "failed", "operation", "refresh_plan_turn", "job_id", job.ID.String())
	}
}

// planPayload builds the structured part of a plan turn. Both writing the turn
// and refreshing it after an edit go through here, so the card cannot show one
// shape when a plan is drafted and another after it is changed.
func (s *Service) planPayload(ctx context.Context, job store.ResearchJob, plan Plan) planPayload {
	terms := make(map[string]string, len(plan.Concepts))
	payload := planPayload{
		JobID: job.ID.String(), Question: job.Question, State: string(AwaitingReview),
		Version: plan.Version, Method: plan.Method,
	}
	payload.Works = s.planWorks(ctx, plan)
	scope := s.planScope(ctx, plan)
	payload.Scoped = scope != nil
	payload.FocusOnly = plan.FocusOnly
	payload.Expect = s.expectedSources(ctx, plan, scope, job.Scope)
	payload.FocusSuggestions = plan.FocusSuggestions
	payload.ExcludedWorks = plan.ExcludedWorks
	payload.Scope = planScopeOf(job.Scope)
	if len(plan.SubQuestions) > 0 {
		payload.SubQuestions = make([]planSubQuestion, 0, len(plan.SubQuestions))
		for _, sub := range plan.SubQuestions {
			payload.SubQuestions = append(payload.SubQuestions, planSubQuestion{
				ID: sub.ID, Text: sub.Text, Rationale: sub.Rationale,
			})
		}
	}
	for _, c := range plan.Concepts {
		terms[c.ID] = c.Term
		payload.Concepts = append(payload.Concepts, planConceptOption(c))
	}
	for _, rel := range plan.Relations {
		payload.Relations = append(payload.Relations, planRelation{
			From: rel.From, To: rel.To, Relation: rel.Relation,
			Sentence: relationSentence(terms, rel),
			Why:      rel.Why,
		})
	}
	payload.Glossary = plan.Glossary
	return payload
}

// relationSentence says what a relation claims in words a reader can check.
func relationSentence(terms map[string]string, rel Relation) string {
	from, to := terms[rel.From], terms[rel.To]
	if from == "" {
		from = rel.From
	}
	if to == "" {
		to = rel.To
	}
	verb := strings.ReplaceAll(rel.Relation, "_", " ")
	return fmt.Sprintf("%s %s %s.", from, verb, to)
}

// planSummary is the plain sentence a plan turn carries.
func planSummary(question string, plan Plan) string {
	var b strings.Builder
	b.WriteString("Here is the plan for: ")
	b.WriteString(question)
	b.WriteString("\n\n")
	for i, sub := range plan.SubQuestions {
		fmt.Fprintf(&b, "%d. %s\n", i+1, sub.Text)
	}
	if len(plan.Concepts) > 0 {
		terms := make([]string, 0, len(plan.Concepts))
		for _, c := range plan.Concepts {
			terms = append(terms, c.Term)
		}
		fmt.Fprintf(&b, "\nConcepts: %s.\n", strings.Join(terms, ", "))
	}
	return b.String()
}

// reportPayload is what the chat view renders for the finished report.
type reportPayload struct {
	JobID                  string                 `json:"job_id"`
	Partial                bool                   `json:"partial"`
	Unanswered             []string               `json:"unanswered,omitempty"`
	Summary                string                 `json:"summary"`
	Sections               []reportSectionPayload `json:"sections"`
	Synthesis              []reportBlockPayload   `json:"synthesis"`
	Contradictions         []reportContradiction  `json:"contradictions"`
	Glossary               []report.GlossaryEntry `json:"glossary,omitempty"`
	OpenQuestions          []string               `json:"open_questions"`
	OpenQuestionsEdited    map[string]string      `json:"open_questions_edited,omitempty"`
	OpenQuestionsDismissed []string               `json:"open_questions_dismissed,omitempty"`
	Exports                map[string]string      `json:"exports"`
	// Method and Works are what a follow-up inherits. They are true forever once the
	// report is written, so the follow-up panel reads them here rather than fetching
	// the job it is continuing.
	Method string     `json:"method,omitempty"`
	Works  []planWork `json:"works,omitempty"`
	// Continues is the sentence linking this report to the one it extends, or empty on
	// a first report. The server composes it from the parent's own row and report, so
	// the thread cannot describe the link differently from the export.
	Continues string `json:"continues,omitempty"`
	// Continuation carries the same link in parts, so the chat can lay the parent's
	// question and conclusion out as lines instead of one clipped paragraph.
	Continuation *continuationPayload `json:"continuation,omitempty"`
	// Compiled marks a report that merges every earlier report in the thread. Its
	// exports are the thread's, not one job's.
	Compiled bool `json:"compiled,omitempty"`
	Revision int  `json:"revision,omitempty"`
}

type continuationPayload struct {
	Question string `json:"question"`
	Summary  string `json:"summary,omitempty"`
	Asked    string `json:"asked,omitempty"`
}

type reportSectionPayload struct {
	Title    string               `json:"title"`
	Identity string               `json:"identity,omitempty"`
	Kind     string               `json:"identity_kind,omitempty"`
	Lens     string               `json:"lens,omitempty"`
	Blocks   []reportBlockPayload `json:"blocks"`
}

type reportBlockPayload struct {
	Text      string `json:"text"`
	Footnotes []int  `json:"footnotes"`
}

type reportContradiction struct {
	ClaimA    string `json:"claim_a"`
	EvidenceA int    `json:"evidence_a"`
	ClaimB    string `json:"claim_b"`
	EvidenceB int    `json:"evidence_b"`
	ExtraA    []int  `json:"extra_a,omitempty"`
	ExtraB    []int  `json:"extra_b,omitempty"`
	Note      string `json:"note"`
}

func contradictionPayload(c report.Contradiction) reportContradiction {
	return reportContradiction{
		ClaimA: c.ClaimA, EvidenceA: c.EvidenceA,
		ClaimB: c.ClaimB, EvidenceB: c.EvidenceB,
		ExtraA: c.ExtraA, ExtraB: c.ExtraB, Note: c.Note,
	}
}

// reportTurn writes the finished report into the conversation with the same
// citation rows a chat answer stores, so the chips open the same popover.
func (s *Service) reportTurn(ctx context.Context, job store.ResearchJob, rep report.Report) error {
	if s.Conversations == nil {
		return nil
	}
	conv, ok := s.Conversations.ResearchJobConversation(ctx, job.ID)
	if !ok {
		return nil
	}
	payload := reportPayload{
		JobID: job.ID.String(), Partial: rep.Partial, Unanswered: rep.Unanswered,
		Revision: job.ReviewRounds + 1,
		Summary:  rep.Summary, OpenQuestions: rep.OpenQuestions,
		OpenQuestionsEdited:    rep.OpenQuestionsEdited,
		OpenQuestionsDismissed: rep.OpenQuestionsDismissed,
		Glossary:               rep.Glossary,
		Method:                 job.Method,
		Exports: map[string]string{
			"markdown": fmt.Sprintf("/v1/research/%s/export.md", job.ID),
			"html":     fmt.Sprintf("/v1/research/%s/export.html", job.ID),
			"epub":     fmt.Sprintf("/v1/research/%s/export.epub", job.ID),
		},
	}
	if len(job.Plan) > 0 {
		var plan Plan
		if err := json.Unmarshal(job.Plan, &plan); err == nil {
			payload.Works = s.planWorks(ctx, plan)
		}
	}
	if job.FollowUpOf != uuid.Nil {
		if c := s.continuationOf(ctx, job); c != nil {
			payload.Continues = report.Report{Question: job.Question, Continues: c}.Preamble()
			payload.Continuation = &continuationPayload{
				Question: strings.TrimSpace(c.Question),
				Summary:  strings.TrimSpace(c.Summary),
				Asked:    strings.TrimSpace(job.Question),
			}
		}
	}
	for _, section := range rep.Sections {
		entry := reportSectionPayload{Title: section.Title, Identity: section.ID, Kind: section.Kind, Lens: section.Lens}
		for _, block := range section.Blocks {
			entry.Blocks = append(entry.Blocks, reportBlockPayload{Text: block.Text, Footnotes: block.Footnotes})
		}
		payload.Sections = append(payload.Sections, entry)
	}
	for _, block := range rep.Synthesis {
		payload.Synthesis = append(payload.Synthesis, reportBlockPayload{Text: block.Text, Footnotes: block.Footnotes})
	}
	for _, c := range rep.Contradictions {
		payload.Contradictions = append(payload.Contradictions, contradictionPayload(c))
	}

	offset := 0
	if h, ok := s.Conversations.(interface {
		HighestCitationNumberExcluding(ctx context.Context, conversationID, jobID uuid.UUID) (int, error)
	}); ok {
		if highest, err := h.HighestCitationNumberExcluding(ctx, conv, job.ID); err == nil {
			offset = highest
		}
	} else if h, ok := s.Conversations.(interface {
		HighestCitationNumber(ctx context.Context, conversationID uuid.UUID) (int, error)
	}); ok {
		if highest, err := h.HighestCitationNumber(ctx, conv); err == nil {
			offset = highest
		}
	}
	citations := make([]store.StoredCitation, 0, len(rep.Sources))
	for i, src := range rep.Sources {
		citations = append(citations, store.StoredCitation{
			N: i + 1 + offset, ChunkID: src.ChunkID, DocumentID: src.DocumentID,
			Title: src.Title, Kind: src.Kind,
			SourceName: src.SourceName, Authors: src.Authors, PublishedAt: src.PublishedAt,
			Quote: src.Quote, DeepLink: src.DeepLink, SourceLink: src.SourceLink,
			Locator:        src.Locator,
			ReproducedWork: src.ReproducedWork, ReproducedAuthors: append([]string(nil), src.ReproducedAuthors...),
			Claim: src.Claim,
		})
	}
	payload = shiftReportFootnotes(payload, offset)
	turn := store.ResearchTurn{
		ConversationID: conv, Kind: store.MessageKindResearchReport,
		Content: reportContent(payload), Payload: payload, Citations: citations,
	}
	if r, ok := s.Conversations.(interface {
		ReplaceResearchReportTurn(ctx context.Context, turn store.ResearchTurn, jobID uuid.UUID) (found, replaced bool, err error)
	}); ok {
		found, _, err := r.ReplaceResearchReportTurn(ctx, turn, job.ID)
		if err != nil {
			return err
		}
		if found {
			return nil
		}
	}
	_, err := s.Conversations.AppendResearchTurn(ctx, turn)
	return err
}

func shiftReportFootnotes(payload reportPayload, offset int) reportPayload {
	if offset <= 0 {
		return payload
	}
	shift := func(ns []int) []int {
		if len(ns) == 0 {
			return ns
		}
		out := make([]int, len(ns))
		for i, n := range ns {
			out[i] = n + offset
		}
		return out
	}
	shiftBlock := func(block reportBlockPayload) reportBlockPayload {
		return reportBlockPayload{
			Text:      shiftMarkers(block.Text, offset),
			Footnotes: shift(block.Footnotes),
		}
	}
	out := reportPayload{
		JobID: payload.JobID, Partial: payload.Partial, Unanswered: payload.Unanswered,
		Summary:                shiftMarkers(payload.Summary, offset),
		OpenQuestions:          payload.OpenQuestions,
		OpenQuestionsEdited:    payload.OpenQuestionsEdited,
		OpenQuestionsDismissed: payload.OpenQuestionsDismissed,
		Glossary:               payload.Glossary,
		Exports:                payload.Exports,
		Method:                 payload.Method,
		Works:                  payload.Works,
		Continues:              payload.Continues,
		Sections:               make([]reportSectionPayload, 0, len(payload.Sections)),
		Synthesis:              make([]reportBlockPayload, 0, len(payload.Synthesis)),
		Contradictions:         make([]reportContradiction, 0, len(payload.Contradictions)),
	}
	for _, section := range payload.Sections {
		blocks := make([]reportBlockPayload, 0, len(section.Blocks))
		for _, block := range section.Blocks {
			blocks = append(blocks, shiftBlock(block))
		}
		out.Sections = append(out.Sections, reportSectionPayload{
			Title: section.Title, Identity: section.Identity, Kind: section.Kind, Lens: section.Lens, Blocks: blocks,
		})
	}
	for _, block := range payload.Synthesis {
		out.Synthesis = append(out.Synthesis, shiftBlock(block))
	}
	for _, contradiction := range payload.Contradictions {
		contradiction.EvidenceA += offset
		contradiction.EvidenceB += offset
		contradiction.ExtraA = shiftNumbers(contradiction.ExtraA, offset)
		contradiction.ExtraB = shiftNumbers(contradiction.ExtraB, offset)
		out.Contradictions = append(out.Contradictions, contradiction)
	}
	return out
}

func shiftNumbers(ns []int, offset int) []int {
	if len(ns) == 0 || offset <= 0 {
		return ns
	}
	out := make([]int, len(ns))
	for i, n := range ns {
		out[i] = n + offset
	}
	return out
}

// reportMarker matches a rendered citation marker in report prose.
var reportMarker = regexp.MustCompile(`\[(\d{1,9})\]`)

// shiftMarkers renumbers the [n] markers in report prose by offset.
func shiftMarkers(text string, offset int) string {
	if offset <= 0 || text == "" {
		return text
	}
	return reportMarker.ReplaceAllStringFunc(text, func(match string) string {
		n, err := strconv.Atoi(match[1 : len(match)-1])
		if err != nil {
			return match
		}
		return fmt.Sprintf("[%d]", n+offset)
	})
}

// reportContent is the prose a consumer that does not render the payload sees.
// It omits the continuation sentence, which the card and every export draw
// themselves; a copy here printed it twice.
func reportContent(payload reportPayload) string {
	var b strings.Builder
	if payload.Compiled {
		b.WriteString("Every report in this thread, compiled into one document.\n\n")
	}
	if payload.Partial {
		b.WriteString("Partial report: the job reached its budget before every section finished.\n\n")
	}
	if len(payload.Unanswered) > 0 {
		b.WriteString("The corpus did not yield a usable passage for: ")
		b.WriteString(strings.Join(payload.Unanswered, "; "))
		b.WriteString(".\n\n")
	}
	if payload.Summary != "" {
		b.WriteString(payload.Summary)
		b.WriteString("\n\n")
	}
	for _, section := range payload.Sections {
		b.WriteString("## ")
		b.WriteString(section.Title)
		b.WriteString("\n\n")
		for _, block := range section.Blocks {
			b.WriteString(block.Text)
			b.WriteString("\n\n")
		}
	}
	if len(payload.Synthesis) > 0 {
		b.WriteString("## Synthesis\n\n")
		for _, block := range payload.Synthesis {
			b.WriteString(block.Text)
			b.WriteString("\n\n")
		}
	}
	return b.String()
}

// NoteProgress records one progress line, so a finished thread still shows what
// happened after a reload. Failures are ignored: the thread is a record, not the
// live signal, and a missing line must never fail a step that worked.
func (s *Service) NoteProgress(ctx context.Context, job store.ResearchJob, line string) {
	s.progressTurn(ctx, job, line)
}

// progressPayload is what a progress turn carries besides its sentence. A report card
// groups the turns its own job wrote, so each one names the round it opened and the items
// it found: the sentence truncates them, and a card that lists them needs every item.
type progressPayload struct {
	JobID        string   `json:"job_id"`
	Failed       bool     `json:"failed,omitempty"`
	Stopped      bool     `json:"stopped,omitempty"`
	Rounds       int      `json:"rounds,omitempty"`
	Gaps         []string `json:"gaps,omitempty"`
	Unsupported  []string `json:"unsupported,omitempty"`
	Unresolved   []string `json:"unresolved,omitempty"`
	Reading      int      `json:"reading,omitempty"`
	Evidence     int      `json:"evidence,omitempty"`
	SubQuestions int      `json:"sub_questions,omitempty"`
}

func stopSentence(payload progressPayload) string {
	if payload.SubQuestions == 0 && payload.Reading == 0 && payload.Evidence == 0 {
		return "Research stopped. Press Resume research to try this question again, or change the plan first."
	}
	var b strings.Builder
	b.WriteString("Research stopped.")
	if payload.Reading > 0 || payload.Evidence > 0 {
		fmt.Fprintf(&b, " What has been read is kept: %d of %d questions finished", payload.Reading, payload.SubQuestions)
		if payload.Evidence > 0 {
			fmt.Fprintf(&b, ", %d passages kept", payload.Evidence)
		}
		b.WriteString(".")
	}
	b.WriteString(" Resume this plan from here, or change the plan first.")
	if payload.Rounds > 0 {
		fmt.Fprintf(&b, " (%d review %s already used.)", payload.Rounds, plural(payload.Rounds, "round", "rounds"))
	}
	return b.String()
}

func (s *Service) stopTurn(ctx context.Context, job store.ResearchJob) {
	if s.Conversations == nil {
		return
	}
	conv, ok := s.Conversations.ResearchJobConversation(ctx, job.ID)
	if !ok {
		return
	}
	payload := progressPayload{
		JobID: job.ID.String(), Stopped: true,
		Rounds: job.ReviewRounds, Evidence: job.Evidence,
	}
	if len(job.Plan) > 0 {
		var plan Plan
		if err := json.Unmarshal(job.Plan, &plan); err == nil {
			payload.SubQuestions = len(plan.SubQuestions)
		}
	}
	if counter, ok := s.Harvest.Store.(interface {
		FinishedHarvests(ctx context.Context, jobID uuid.UUID) (map[string]string, error)
	}); ok {
		if done, err := counter.FinishedHarvests(ctx, job.ID); err == nil {
			payload.Reading = len(done)
		}
	}
	_, _ = s.Conversations.AppendResearchTurn(ctx, store.ResearchTurn{
		ConversationID: conv, Kind: store.MessageKindResearchProgress,
		Content: stopSentence(payload), Payload: payload,
	})
}

func (s *Service) progressTurn(ctx context.Context, job store.ResearchJob, line string) {
	if s.Conversations == nil {
		return
	}
	conv, ok := s.Conversations.ResearchJobConversation(ctx, job.ID)
	if !ok {
		return
	}
	_, _ = s.Conversations.AppendResearchTurn(ctx, store.ResearchTurn{
		ConversationID: conv, Kind: store.MessageKindResearchProgress, Content: line,
		Payload: progressPayload{JobID: job.ID.String()},
	})
}

func (s *Service) noteUnresolved(_ context.Context, _ store.ResearchJob, _ []string) {}

func (s *Service) progressFact(job store.ResearchJob, state State, line string) {
	if s.Hub == nil || line == "" {
		return
	}
	s.Hub.Publish(job.ID.String(), Event{Name: "progress", Detail: map[string]any{
		"job_id": job.ID.String(), "state": string(state), "text": line,
	}})
}

func (s *Service) noteReviewLoop(_ context.Context, job store.ResearchJob, gaps []string) {
	if len(gaps) == 0 {
		return
	}
	s.progressFact(job, Harvesting, ReviewLoopSentence(gaps))
}

func (s *Service) noteRewrite(_ context.Context, job store.ResearchJob, notes []string) {
	if len(notes) == 0 {
		return
	}
	s.progressFact(job, Writing, RewriteSentence(notes))
}

func (s *Service) noteFailure(ctx context.Context, job store.ResearchJob, reason string) {
	if s.Conversations == nil {
		return
	}
	conv, ok := s.Conversations.ResearchJobConversation(ctx, job.ID)
	if !ok {
		return
	}
	_, _ = s.Conversations.AppendResearchTurn(ctx, store.ResearchTurn{
		ConversationID: conv, Kind: store.MessageKindResearchProgress,
		Content: FailureSentence(job.Method, reason),
		Payload: progressPayload{JobID: job.ID.String(), Failed: true},
	})
}

func workURL(kind, canonicalURL, mediaURL string) string {
	if kind == "book" {
		if mediaURL != "" {
			return mediaURL
		}
		return canonicalURL
	}
	if canonicalURL != "" {
		return canonicalURL
	}
	return mediaURL
}
