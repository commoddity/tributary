package research

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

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
	// Works are the sources the plan is grounded in, with the author and year
	// the corpus records. Kept out of Concepts: an author is not an idea to
	// investigate.
	Works []planWork `json:"works,omitempty"`
	// Expect are the works the corpus actually offers for this plan, discovered by
	// searching the plan's own ideas.
	//
	// Without it the card listed only the works the PLAN NAMED, and for a survey
	// question that is one book or none — while the report went on to cite
	// thirty-eight. The list was honest about what it was, but it answered the
	// wrong question: a reader deciding whether to approve wants to know what will
	// be read, not which titles the model happened to mention.
	Expect []planWork `json:"expect,omitempty"`
	// Scoped is whether the harvest will read only these works.
	//
	// False means the search stays corpus-wide and will find sources this card
	// never named, so the section must not promise that the report cites only what
	// is listed. It is the same rule resolveScope applies, reported to the reader.
	Scoped bool `json:"scoped,omitempty"`
	// FocusOnly is the reader's own choice to confine the search to the named works.
	// The card and the panel both show it, so the switch a reader set is visible on
	// the plan it produced.
	FocusOnly bool `json:"focus_only,omitempty"`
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
	InCorpus bool `json:"in_corpus"`
	// AddedByReader is true for a work the reader added at the checkpoint. Only
	// such a work can be removed: the planner's own choices are the plan's
	// proposal about what to read, and deleting one would let a reader ask a
	// different question while appearing to edit this one.
	AddedByReader bool `json:"added_by_reader,omitempty"`
}

// planWorks resolves the titled works a plan reads, in plan order.
//
// Only `work` concepts become sources. An `actor` is a person — the author of a work —
// not a searchable thing: resolving an author's name by title found no document and
// printed the person under "Background, not in this library", which read as though the
// author of the book were incidental to a question about it. An actor is dropped whether
// it matches a resolved work's author or nothing at all.
//
// A work the corpus does not hold is still returned, with InCorpus false, so the card can
// say the question turns on a text the library lacks.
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

// refreshPlanTurn rewrites the plan turn after an edit, so the card shows the
// plan the job now holds.
//
// An edit used to update the job and leave the turn alone, so the card kept
// rendering the version written at planning time: the reader asked for a source
// to be added, got "I did not change the questions", and saw the same card. A
// stale card after a successful edit is indistinguishable from a broken button.
//
// A missing turn is not an error — an API-only job has none — and a failure here
// must not fail the edit, which has already been stored.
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
	// The works the plan names, with the author and year the corpus records.
	//
	// An author or a title is not an idea to investigate; it is the source the
	// ideas are read in, so it gets its own section. The year comes from the
	// document row, never from the model: a year the model guessed is not a
	// citation.
	payload.Works = s.planWorks(ctx, plan)
	// The card says "each claim in the report cites one of these". That is only
	// true when the harvest is confined to them, which needs the corpus to hold
	// every work the plan named. Otherwise the search is corpus-wide and the
	// report will cite sources this list never showed, so the card has to say so
	// rather than promise a closed set it cannot deliver.
	payload.Scoped = s.planIsScoped(ctx, plan)
	payload.FocusOnly = plan.FocusOnly
	// What the corpus actually holds on this plan, so the card previews the
	// sources rather than only the titles the model named.
	payload.Expect = s.expectedSources(ctx, plan)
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
		// A conversion, not a field-by-field copy: the two types are the same
		// shape, and spelling it out is how the id got dropped once already.
		payload.Concepts = append(payload.Concepts, planConceptOption(c))
	}
	for _, rel := range plan.Relations {
		payload.Relations = append(payload.Relations, planRelation{
			From: rel.From, To: rel.To, Relation: rel.Relation,
			Sentence: relationSentence(terms, rel),
			Why:      rel.Why,
		})
	}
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
	JobID          string                 `json:"job_id"`
	Partial        bool                   `json:"partial"`
	Unanswered     []string               `json:"unanswered,omitempty"`
	Summary        string                 `json:"summary"`
	Sections       []reportSectionPayload `json:"sections"`
	Synthesis      []reportBlockPayload   `json:"synthesis"`
	Contradictions []reportContradiction  `json:"contradictions"`
	OpenQuestions  []string               `json:"open_questions"`
	Exports        map[string]string      `json:"exports"`
	// Method and Works are what a follow-up inherits. They are true forever once the
	// report is written, so the follow-up panel reads them here rather than fetching
	// the job it is continuing.
	Method string     `json:"method,omitempty"`
	Works  []planWork `json:"works,omitempty"`
	// Continues is the sentence linking this report to the one it extends, or empty on
	// a first report. The server composes it from the parent's own row and report, so
	// the thread cannot describe the link differently from the export.
	Continues string `json:"continues,omitempty"`
	// Compiled marks a report that merges every earlier report in the thread. Its
	// exports are the thread's, not one job's.
	Compiled bool `json:"compiled,omitempty"`
}

type reportSectionPayload struct {
	Title  string               `json:"title"`
	Blocks []reportBlockPayload `json:"blocks"`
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
	Note      string `json:"note"`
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
		Summary: rep.Summary, OpenQuestions: rep.OpenQuestions,
		Method: job.Method,
		Exports: map[string]string{
			"markdown": fmt.Sprintf("/v1/research/%s/export.md", job.ID),
			"html":     fmt.Sprintf("/v1/research/%s/export.html", job.ID),
			"epub":     fmt.Sprintf("/v1/research/%s/export.epub", job.ID),
		},
	}
	// The works a follow-up inherits, so its panel never has to fetch the job it
	// continues. A plan that will not decode leaves them out rather than failing the
	// report that already exists.
	if len(job.Plan) > 0 {
		var plan Plan
		if err := json.Unmarshal(job.Plan, &plan); err == nil {
			payload.Works = s.planWorks(ctx, plan)
		}
	}
	if job.FollowUpOf != uuid.Nil {
		// Read from the report that was written, not recomputed: the thread must show
		// the same link the report itself carries.
		if c := s.continuationOf(ctx, job); c != nil {
			payload.Continues = report.Report{Question: job.Question, Continues: c}.Preamble()
		}
	}
	for _, section := range rep.Sections {
		entry := reportSectionPayload{Title: section.Title}
		for _, block := range section.Blocks {
			entry.Blocks = append(entry.Blocks, reportBlockPayload{Text: block.Text, Footnotes: block.Footnotes})
		}
		payload.Sections = append(payload.Sections, entry)
	}
	for _, block := range rep.Synthesis {
		payload.Synthesis = append(payload.Synthesis, reportBlockPayload{Text: block.Text, Footnotes: block.Footnotes})
	}
	for _, c := range rep.Contradictions {
		payload.Contradictions = append(payload.Contradictions, reportContradiction{
			ClaimA: c.ClaimA, EvidenceA: c.EvidenceA,
			ClaimB: c.ClaimB, EvidenceB: c.EvidenceB, Note: c.Note,
		})
	}

	// Citation numbers are per conversation, not per report. A reader following
	// [4] expects it to mean the same passage for as long as the thread lasts,
	// so the report continues from wherever the chat left off, and its prose is
	// shifted by the same amount so a marker and its chip always agree.
	offset := 0
	if h, ok := s.Conversations.(interface {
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
			Locator: src.Locator,
		})
	}
	// The payload's footnotes are shifted with the rows, or the rendered report
	// would point at numbers the citation list does not contain.
	payload = shiftReportFootnotes(payload, offset)
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = s.Conversations.AppendResearchTurn(ctx, store.ResearchTurn{
		ConversationID: conv, Kind: store.MessageKindResearchReport,
		Content: reportContent(payload), Payload: json.RawMessage(raw), Citations: citations,
	})
	return err
}

// shiftReportFootnotes moves every footnote number in a report payload by
// offset, so a report rendered in a thread continues the conversation's
// numbering instead of restarting at 1.
//
// The prose is shifted too, not only the manifest arrays. The comment used to
// claim it did while shifting only the arrays, which was invisible while the
// markers were appended at render time — and would have been a bug the moment
// they moved into the text, which is exactly what happened.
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
	// Every slice is rebuilt rather than written through. The payload's slices
	// belong to the stored report, and a copy of the struct shares them: writing
	// block.Text in place renumbered the export as a side effect of rendering the
	// thread.
	out := reportPayload{
		JobID: payload.JobID, Partial: payload.Partial, Unanswered: payload.Unanswered,
		// The summary cites like any other paragraph, so it shifts like one.
		// Missing it left the report's opening sentence pointing at the previous
		// turn's passages.
		Summary:        shiftMarkers(payload.Summary, offset),
		OpenQuestions:  payload.OpenQuestions,
		Exports:        payload.Exports,
		Method:         payload.Method,
		Works:          payload.Works,
		Continues:      payload.Continues,
		Sections:       make([]reportSectionPayload, 0, len(payload.Sections)),
		Synthesis:      make([]reportBlockPayload, 0, len(payload.Synthesis)),
		Contradictions: make([]reportContradiction, 0, len(payload.Contradictions)),
	}
	for _, section := range payload.Sections {
		blocks := make([]reportBlockPayload, 0, len(section.Blocks))
		for _, block := range section.Blocks {
			blocks = append(blocks, shiftBlock(block))
		}
		out.Sections = append(out.Sections, reportSectionPayload{Title: section.Title, Blocks: blocks})
	}
	for _, block := range payload.Synthesis {
		out.Synthesis = append(out.Synthesis, shiftBlock(block))
	}
	for _, contradiction := range payload.Contradictions {
		contradiction.EvidenceA += offset
		contradiction.EvidenceB += offset
		out.Contradictions = append(out.Contradictions, contradiction)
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
//
// The markers are already in each block's text, so nothing is appended here. It
// also carries the synthesis: the report's own judgement used to be dropped from
// the message body entirely, so the visible answer ended at the last section and
// the payload held paragraphs nothing rendered.
func reportContent(payload reportPayload) string {
	var b strings.Builder
	if payload.Compiled {
		b.WriteString("Every report in this thread, compiled into one document.\n\n")
	}
	if payload.Continues != "" {
		// The plain-text body a CLI or a screen reader reads says it is a continuation
		// too, or the two renderings describe different documents.
		b.WriteString(payload.Continues)
		b.WriteString("\n\n")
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

// progressTurn writes the line and swallows a write failure.
// progressPayload is what a progress turn carries so the thread knows which job
// it describes and, on a failure, that the job is over.
//
// A progress line used to be plain content with no payload. That was enough to
// display and not enough to reason about: after a reload the plan card could see
// "Finished reading the corpus" and nothing else, so it offered Start again and got
// a 409. With the job id and a terminal flag, the card can tell a running job from
// one that stopped.
type progressPayload struct {
	JobID string `json:"job_id"`
	// Failed marks the line that records a job giving up. It is the only terminal
	// progress line: done is implied by the report turn that follows it.
	Failed bool `json:"failed,omitempty"`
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

// noteFailure records in the thread that a job stopped, and why.
//
// The reason is the engine's own error text. It is sanitised before it reaches the
// sentence — see failureSentence — because an operator reading a toast does not
// need a provider's URL in it, and the raw text stays in the job row for whoever is
// debugging.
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
