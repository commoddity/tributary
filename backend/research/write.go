package research

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/skills"
)

const writePromptFile = "research_write.prompt"

const (
	disagreementAimMarker = "resolve the disagreement"
	disagreementPlural    = "resolve these disagreements"
	openQuestionMarker    = "please address these open questions"
)

func writeFollowUpGuidance(b *strings.Builder, question string) {
	lowered := strings.ToLower(question)
	if strings.Contains(lowered, disagreementAimMarker) || strings.Contains(lowered, disagreementPlural) {
		b.WriteString("\n\nThis follow-up was staged from a disagreement in an earlier report. Treat that disagreement as a suggested focus, not a settled verdict: identify the principal tension and analyse both sides and the conditions their passages state. Name the section titles in the vocabulary of the claims and conditions you are weighing, and keep each title a description of the evidence rather than a verdict.")
	}
	if strings.Contains(lowered, openQuestionMarker) {
		b.WriteString("\n\nThis follow-up was staged from open questions in an earlier report. Use the evidence_supports and remains_to_test lenses where a section says what the evidence now supports and what remains to be tested; keep any suggested reading a suggestion, not a verdict. Name each section title after the open question it takes up, without announcing that the question is closed.")
	}
}

type draftSection struct {
	SubQuestionID string    `json:"sub_question_id"`
	Work          string    `json:"work,omitempty"`
	Period        string    `json:"period,omitempty"`
	Title         string    `json:"title"`
	Lens          string    `json:"lens,omitempty"`
	Paragraphs    []string  `json:"paragraphs"`
	Evidence      [][]int64 `json:"evidence"`
}

type draftContradiction struct {
	ClaimA    string  `json:"claim_a"`
	EvidenceA []int64 `json:"evidence_a"`
	ClaimB    string  `json:"claim_b"`
	EvidenceB []int64 `json:"evidence_b"`
	Note      string  `json:"note"`
}

// writeDraft is the model's answer. It cites evidence by chunk id; the
// footnote numbers are assigned here, never taken from the model.
type writeDraft struct {
	Summary   string         `json:"summary"`
	Sections  []draftSection `json:"sections"`
	Synthesis struct {
		Paragraphs []string  `json:"paragraphs"`
		Evidence   [][]int64 `json:"evidence"`
	} `json:"synthesis"`
	Contradictions []draftContradiction `json:"contradictions"`
	Relations      []draftRelation      `json:"relations"`
	RelationStatus map[string]string    `json:"relation_status"`
	OpenQuestions  []string             `json:"open_questions"`
	Glossary       []GlossaryEntry      `json:"glossary"`
}

type draftRelation struct {
	From      string      `json:"from"`
	To        string      `json:"to"`
	Predicate string      `json:"predicate"`
	Relation  string      `json:"relation"`
	Status    string      `json:"status"`
	Evidence  evidenceIDs `json:"evidence"`
	Note      string      `json:"note"`
}

type looseSection struct {
	SubQuestionID string        `json:"sub_question_id"`
	Work          string        `json:"work,omitempty"`
	Period        string        `json:"period,omitempty"`
	Title         string        `json:"title"`
	Lens          string        `json:"lens,omitempty"`
	Paragraphs    []string      `json:"paragraphs"`
	Evidence      []evidenceIDs `json:"evidence"`
}

// looseDraft is writeDraft with evidence ids that may be quoted or object-shaped.
type looseDraft struct {
	Summary   string         `json:"summary"`
	Sections  []looseSection `json:"sections"`
	Synthesis struct {
		Paragraphs []string      `json:"paragraphs"`
		Evidence   []evidenceIDs `json:"evidence"`
	} `json:"synthesis"`
	Contradictions []struct {
		ClaimA    string      `json:"claim_a"`
		EvidenceA evidenceIDs `json:"evidence_a"`
		ClaimB    string      `json:"claim_b"`
		EvidenceB evidenceIDs `json:"evidence_b"`
		Note      string      `json:"note"`
	} `json:"contradictions"`
	OpenQuestions  []string          `json:"open_questions"`
	Glossary       []GlossaryEntry   `json:"glossary"`
	Relations      []draftRelation   `json:"relations"`
	RelationStatus map[string]string `json:"relation_status"`
}

// toStrict converts a tolerant parse into the strict shape the writer works with.
func (l looseDraft) toStrict() writeDraft {
	out := writeDraft{Summary: l.Summary, OpenQuestions: l.OpenQuestions, Glossary: l.Glossary}
	out.Relations = append(out.Relations, l.Relations...)
	for key, status := range l.RelationStatus {
		from, to, ok := strings.Cut(key, "->")
		if !ok {
			continue
		}
		out.Relations = append(out.Relations, draftRelation{From: strings.TrimSpace(from), To: strings.TrimSpace(to), Status: status})
	}
	for _, s := range l.Sections {
		sec := draftSection{
			SubQuestionID: s.SubQuestionID, Work: s.Work, Period: s.Period,
			Title: s.Title, Lens: s.Lens, Paragraphs: s.Paragraphs,
		}
		for _, ids := range s.Evidence {
			sec.Evidence = append(sec.Evidence, []int64(ids))
		}
		out.Sections = append(out.Sections, sec)
	}
	for _, ids := range l.Synthesis.Evidence {
		out.Synthesis.Evidence = append(out.Synthesis.Evidence, []int64(ids))
	}
	out.Synthesis.Paragraphs = l.Synthesis.Paragraphs
	for _, c := range l.Contradictions {
		out.Contradictions = append(out.Contradictions, draftContradiction{
			ClaimA: c.ClaimA, ClaimB: c.ClaimB, Note: c.Note,
			EvidenceA: []int64(c.EvidenceA), EvidenceB: []int64(c.EvidenceB),
		})
	}
	return out
}

// The kinds of thing a report section can stand for.
const (
	sectionKindWork        = "work"
	sectionKindPeriod      = "period"
	sectionKindSubQuestion = "sub_question"
)

var validSectionLenses = map[string]bool{
	"principal_tension": true,
	"both_sides":        true,
	"what_would_shift":  true,
	"evidence_supports": true,
	"remains_to_test":   true,
}

func normalizedLens(lens string) string {
	value := strings.TrimSpace(strings.ToLower(lens))
	if validSectionLenses[value] {
		return value
	}
	return ""
}

func sectionIdentity(section draftSection) string {
	if work := strings.TrimSpace(section.Work); work != "" {
		return work
	}
	if period := strings.TrimSpace(section.Period); period != "" {
		return period
	}
	return section.SubQuestionID
}

func sectionKind(section draftSection) string {
	if strings.TrimSpace(section.Work) != "" {
		return sectionKindWork
	}
	if strings.TrimSpace(section.Period) != "" {
		return sectionKindPeriod
	}
	return sectionKindSubQuestion
}

// WriteDeps is what the writer needs.
type WriteDeps struct {
	Model   model.Model
	Loader  prompts.Loader
	Store   ReportStore
	Partial bool
	// Continues marks the report as a follow-up of an earlier one and carries what
	// that one asked and concluded. Set by the service for a follow-up job only.
	Continues *report.Continuation
	// Unanswered names sub-questions the harvest could not fill. They are
	// carried into the report so a thin report says why it is thin.
	Unanswered []string
	Thin       []string
	DraftNotes []string
	Method     func(name string) (sections skills.Sections)
	Scope      *SubQuestionScope
	// PassageText resolves a cited chunk to the text the writer should read.
	PassageText        func(ctx context.Context, chunkID int64) (string, bool)
	PassageLocator     func(ctx context.Context, chunkID int64) (reading.Locator, bool)
	OnEvidence         func(EvidenceSizes)
	WriterNoThinking   bool
	ReviewerNoThinking bool
}

func evidenceProvenance(row store.EvidenceRow) string {
	parts := make([]string, 0, 5)
	if len(row.Authors) > 0 {
		parts = append(parts, strings.Join(row.Authors, ", "))
	}
	if row.Kind != "" {
		parts = append(parts, row.Kind)
	}
	if row.PublishedAt != nil {
		parts = append(parts, row.PublishedAt.UTC().Format("2006-01-02"))
	}
	if path := strings.Join(row.SectionPath, " > "); strings.TrimSpace(path) != "" {
		parts = append(parts, path)
	}
	if row.ReproducedWork != "" {
		reproduced := "reproduces " + row.ReproducedWork
		if len(row.ReproducedAuthors) > 0 {
			reproduced += " (" + strings.Join(row.ReproducedAuthors, ", ") + ")"
		}
		parts = append(parts, reproduced)
	}
	return strings.Join(parts, " · ")
}

// EvidenceSizes records the assembled evidence input for one writing or review step.
type EvidenceSizes struct {
	Tokens int
	Rows   []EvidenceRowSize
}

// EvidenceRowSize records one evidence row's expanded passage size.
type EvidenceRowSize struct {
	ChunkID int64
	Chars   int
}

// evidenceTokenCeiling is the single input ceiling on assembled evidence.
const evidenceTokenCeiling = 1_000_000

// ReportStore persists and reads reports.
type ReportStore interface {
	EvidenceRows(ctx context.Context, jobID uuid.UUID) ([]store.EvidenceRow, error)
	SaveReport(ctx context.Context, jobID uuid.UUID, revision int, rep report.Report, writeVersion, reviewVersion string) error
	LatestReport(ctx context.Context, jobID uuid.UUID) (report.Report, error)
}

// OpenQuestionStore is the extra capability the continue panel needs. A store
// without it still writes reports; only saving a reader's question edits needs it.
type OpenQuestionStore interface {
	SetReportOpenQuestions(ctx context.Context, jobID uuid.UUID, edited, dismissed []byte) error
}

func evidenceRowSizes(rows []EvidenceRowSize) []map[string]any {
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{"chunk_id": row.ChunkID, "chars": row.Chars})
	}
	return out
}

func evidenceBlockWithCeiling(ctx context.Context, rows []store.EvidenceRow, d WriteDeps, ceiling int) (string, error) {
	var b strings.Builder
	firstByDoc := make(map[int64]int64, len(rows))
	for _, row := range rows {
		if _, seen := firstByDoc[row.DocumentID]; !seen && row.DocumentID != 0 {
			firstByDoc[row.DocumentID] = row.ChunkID
		}
	}
	sizes := make([]EvidenceRowSize, 0, len(rows))
	for _, row := range rows {
		text := writerPassageText(ctx, d, row)
		sizes = append(sizes, EvidenceRowSize{ChunkID: row.ChunkID, Chars: len(text)})
		fmt.Fprintf(&b, "\n[%d] %s · %s\n", row.ChunkID, row.SourceName, row.Title)
		if prov := evidenceProvenance(row); prov != "" {
			fmt.Fprintf(&b, "%s\n", prov)
		}
		if first, ok := firstByDoc[row.DocumentID]; ok && first != row.ChunkID {
			fmt.Fprintf(&b, "Same document as [%d], a different passage: cite this id only for what this passage says.\n", first)
		}
		fmt.Fprintf(&b, "%s\n", text)
	}
	tokens, err := chunk.Count(b.String())
	if err != nil {
		return "", fmt.Errorf("evidence count: %w", err)
	}
	if tokens > ceiling {
		return "", fmt.Errorf("evidence_over_budget: assembled evidence is %d tokens, ceiling is %d", tokens, ceiling)
	}
	if d.OnEvidence != nil {
		d.OnEvidence(EvidenceSizes{Tokens: tokens, Rows: sizes})
	}
	return b.String(), nil
}

func sectionsBlock(plan Plan, unread map[string]bool) string {
	shape := shapeFor(plan.Method)
	if shape.sectionKey == sectionKindSubQuestion {
		return ""
	}
	var b strings.Builder
	names := compareWorks(plan)
	label := "This comparison organises its sections by work"
	if shape.sectionKey == sectionKindPeriod {
		names = planPeriods(plan)
		label = "This timeline organises its sections by period, in this order"
	}
	if len(names) == 0 {
		return ""
	}
	fmt.Fprintf(&b, "\n\n%s. Each section carries `%s`, copied from this list:\n", label, shape.sectionKey)
	for _, name := range names {
		fmt.Fprintf(&b, "- %s", name)
		if unread[strings.ToLower(name)] {
			b.WriteString(" (the evidence holds no passage from this one: name the gap in open questions instead of writing its section)")
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func skeletonBlock(plan Plan, unread map[string]bool) string {
	ideas := make([]Concept, 0, len(plan.Concepts))
	byID := make(map[string]Concept, len(plan.Concepts))
	for _, concept := range plan.Concepts {
		byID[concept.ID] = concept
		if !isSourceKind(concept.Kind) {
			ideas = append(ideas, concept)
		}
	}
	var glossary strings.Builder
	if len(plan.Glossary) > 0 {
		glossary.WriteString("\n\nPlan terms already defined, which this report's glossary keeps first:\n")
		for _, entry := range plan.Glossary {
			fmt.Fprintf(&glossary, "- %s: %s\n", entry.Term, entry.Definition)
		}
	}
	if len(ideas) == 0 && len(plan.Relations) == 0 {
		return sectionsBlock(plan, unread) + glossary.String()
	}
	var b strings.Builder
	b.WriteString(sectionsBlock(plan, unread))
	b.WriteString("\n\nThe plan's argument, which this report must answer:\n")
	for _, concept := range ideas {
		fmt.Fprintf(&b, "- %s", concept.Term)
		if kind := strings.TrimSpace(concept.Kind); kind != "" && kind != "concept" {
			fmt.Fprintf(&b, " (%s)", kind)
		}
		if sense := strings.TrimSpace(concept.Sense); sense != "" {
			fmt.Fprintf(&b, ": %s", sense)
		}
		b.WriteByte('\n')
	}
	if len(plan.Relations) > 0 {
		b.WriteString("How they connect:\n")
		for _, rel := range plan.Relations {
			from, okFrom := byID[rel.From]
			to, okTo := byID[rel.To]
			if !okFrom || !okTo {
				continue
			}
			fmt.Fprintf(&b, "- %s %s %s [from: %s, to: %s]", from.Term, rel.Relation, to.Term, from.ID, to.ID)
			if why := strings.TrimSpace(rel.Why); why != "" {
				fmt.Fprintf(&b, ": %s", why)
			}
			b.WriteByte('\n')
		}
	}
	b.WriteString("Every relation above is a claim this report has to make or refute, not a note " +
		"about the plan. Give each relation a disposition in the `relations` array: " +
		"`confirmed`, `refuted` or `not_reached`, with its predicate, the evidence ids that carry it " +
		"and a short note. Where the evidence cannot reach one, mark it `not_reached` and say so " +
		"in open questions.\n")
	b.WriteString(glossary.String())
	return b.String()
}

func acceptDraft(job store.ResearchJob, plan Plan, draft writeDraft, sources map[int64]report.Source, unread map[string]bool) (report.Report, error) {
	draft = orderSections(plan, draft)
	if err := checkShape(plan, draft, unread); err != nil {
		return report.Report{}, err
	}
	return assemble(job, plan, draft, sources)
}

func repairDraft(ctx context.Context, d WriteDeps, job store.ResearchJob, plan Plan, retry string, sources map[int64]report.Source, unread map[string]bool) (report.Report, error) {
	resp, err := d.Model.Generate(ctx, model.GenerateRequest{
		Messages:  []model.Message{{Role: "user", Content: retry}},
		MaxTokens: writeTokens(len(retry)), Role: model.RoleChat, AllowShort: true,
		ReasoningEffort: model.ReasoningEffortLow, NoThinking: d.WriterNoThinking,
	})
	if err != nil {
		return report.Report{}, err
	}
	draft, err := parseDraft(resp.Text)
	if err != nil {
		return report.Report{}, err
	}
	return acceptDraft(job, plan, draft, sources, unread)
}

func unreadWorks(plan Plan, scope *SubQuestionScope, rows []store.EvidenceRow) (map[string]bool, []string) {
	if shapeFor(plan.Method).sectionKey != sectionKindWork {
		return nil, nil
	}
	if scope == nil || len(scope.DocumentIDs) == 0 {
		return unreadByTitle(plan, rows)
	}
	read := make(map[int64]bool, len(rows))
	for _, row := range rows {
		read[row.DocumentID] = true
	}
	var skip map[string]bool
	var names []string
	for i, id := range scope.DocumentIDs {
		if read[id] || i >= len(scope.Titles) {
			continue
		}
		work := scope.Titles[i]
		if strings.TrimSpace(work) == "" {
			continue
		}
		if skip == nil {
			skip = make(map[string]bool, len(scope.Titles))
		}
		skip[strings.ToLower(work)] = true
		names = append(names, work)
	}
	resolved := make(map[string]bool, len(scope.Titles))
	for _, title := range scope.Titles {
		if trimmed := strings.ToLower(strings.TrimSpace(title)); trimmed != "" {
			resolved[trimmed] = true
		}
	}
	for _, work := range compareWorks(plan) {
		key := strings.ToLower(strings.TrimSpace(work))
		if key == "" || resolved[key] {
			continue
		}
		if skip == nil {
			skip = make(map[string]bool, len(plan.Concepts))
		}
		skip[key] = true
		names = append(names, work)
	}
	return skip, names
}

func unreadByTitle(plan Plan, rows []store.EvidenceRow) (map[string]bool, []string) {
	read := make(map[string]bool, len(rows))
	for _, row := range rows {
		read[strings.ToLower(strings.TrimSpace(row.Title))] = true
		if source := strings.ToLower(strings.TrimSpace(row.SourceName)); source != "" {
			read[source] = true
		}
	}
	var skip map[string]bool
	var names []string
	for _, work := range compareWorks(plan) {
		key := strings.ToLower(work)
		if key == "" || read[key] {
			continue
		}
		if skip == nil {
			skip = make(map[string]bool, len(plan.Concepts))
		}
		skip[key] = true
		names = append(names, work)
	}
	return skip, names
}

// Write builds the report for a job from its stored evidence.
func Write(ctx context.Context, job store.ResearchJob, plan Plan, revision int, d WriteDeps) (report.Report, error) {
	if d.Model == nil || d.Store == nil {
		return report.Report{}, fmt.Errorf("research: writer is not configured")
	}
	rows, err := d.Store.EvidenceRows(ctx, job.ID)
	if err != nil {
		return report.Report{}, err
	}
	if len(rows) == 0 {
		return report.Report{}, fmt.Errorf("research: no evidence")
	}
	prompt, err := d.Loader.Text(writePromptFile)
	if err != nil {
		return report.Report{}, err
	}
	sources := sourcesOf(rows)
	alignSourcesToWriter(ctx, sources, rows, d)
	unread, unreadNames := unreadWorks(plan, d.Scope, rows)
	var b strings.Builder
	b.WriteString(prompt)
	b.WriteString("\n\nQuestion: ")
	b.WriteString(job.Question)
	writeFollowUpGuidance(&b, job.Question)
	if d.Continues != nil && strings.TrimSpace(d.Continues.Question) != "" {
		b.WriteString("\n\nThis report continues an earlier one, whose question was: ")
		b.WriteString(strings.TrimSpace(d.Continues.Question))
		b.WriteString("\nA pronoun or a bare noun in this question refers to that report's subject, not to the corpus at large.")
	}
	if sections := methodOf(d, plan.Method); sections.Write != "" {
		b.WriteString("\n\nMethod:\n")
		b.WriteString(sections.Write)
		if len(sections.Glossary) > 0 {
			b.WriteString("\nTerms:\n")
			terms := make([]string, 0, len(sections.Glossary))
			for term := range sections.Glossary {
				terms = append(terms, term)
			}
			slices.Sort(terms)
			for _, term := range terms {
				fmt.Fprintf(&b, "- %s: %s\n", term, sections.Glossary[term])
			}
		}
	}
	b.WriteString(skeletonBlock(plan, unread))
	if len(d.Thin) > 0 {
		b.WriteString("\n\nThe harvest marked these sub-questions as having thin evidence. Say so where the report answers them rather than treating them as settled:\n")
		for _, thin := range d.Thin {
			fmt.Fprintf(&b, "- %s\n", thin)
		}
	}
	if len(d.DraftNotes) > 0 {
		b.WriteString("\n\nIts own review rejected the previous draft for these reasons. Fix each one using only the evidence below:\n")
		for _, note := range d.DraftNotes {
			fmt.Fprintf(&b, "- %s\n", note)
		}
	}
	b.WriteString("\n\nSub-questions:\n")
	for _, sub := range plan.SubQuestions {
		fmt.Fprintf(&b, "- %s: %s\n", sub.ID, sub.Text)
	}
	b.WriteString("\nEvidence (cite the id):\n")
	block, err := evidenceBlockWithCeiling(ctx, rows, d, evidenceTokenCeiling)
	if err != nil {
		return report.Report{}, err
	}
	b.WriteString(block)

	promptText := b.String()
	req := model.GenerateRequest{
		Messages:   []model.Message{{Role: "user", Content: promptText}},
		MaxTokens:  writeTokens(len(promptText)),
		Role:       model.RoleChat,
		AllowShort: true, NoThinking: d.WriterNoThinking,
	}
	if revision > 1 {
		req.ReasoningEffort = model.ReasoningEffortLow
	}
	resp, err := d.Model.Generate(ctx, req)
	if err != nil {
		return report.Report{}, err
	}
	draft, err := parseDraft(resp.Text)
	if err != nil && resp.FinishReason == "length" {
		bigger := writeTokens(len(promptText)) * 2
		if bigger > 32_000 {
			bigger = 32_000
		}
		effort := model.ReasoningEffortLow
		if again, serr := d.Model.Generate(ctx, model.GenerateRequest{
			Messages:  []model.Message{{Role: "user", Content: promptText}},
			MaxTokens: bigger, Role: model.RoleChat, AllowShort: true,
			ReasoningEffort: effort, NoThinking: d.WriterNoThinking,
		}); serr == nil && again.FinishReason != "length" {
			if redraft, perr := parseDraft(again.Text); perr == nil {
				draft, err = redraft, nil
			}
		}
	}
	if err != nil {
		return report.Report{}, err
	}
	rep, err := acceptDraft(job, plan, draft, sources, unread)
	if errors.Is(err, ErrNoInlineCitations) {
		rejected := err
		retry := b.String() + "\n\nThe previous draft was rejected: " + rejected.Error() +
			"\nPut the evidence id in the paragraph text, immediately after the claim it supports."
		if fixed, rerr := repairDraft(ctx, d, job, plan, retry, sources, unread); rerr == nil {
			rep, err = fixed, nil
		}
	}
	if errors.Is(err, ErrWrongShape) {
		rejected := err
		retry := b.String() + "\n\nThe previous draft was rejected: " + rejected.Error() +
			"\nReorganise the sections to match the method above."
		if fixed, rerr := repairDraft(ctx, d, job, plan, retry, sources, unread); rerr == nil {
			rep, err = fixed, nil
		}
	}
	if err == nil && revision == 1 {
		if fixed, changed := repairGrounding(ctx, d, job, plan, b.String(), rep, rows, sources, unread); changed {
			rep = fixed
		}
	}
	if err != nil {
		return report.Report{}, err
	}
	rep.Partial = d.Partial
	rep.Unanswered = append(slices.Clone(d.Unanswered), unreadNames...)
	rep.Continues = d.Continues
	rep.GeneratedAt = time.Now().UTC()
	writeVersion, _ := d.Loader.Version(writePromptFile)
	if err := d.Store.SaveReport(ctx, job.ID, revision, rep, writeVersion, ""); err != nil {
		return report.Report{}, err
	}
	return rep, nil
}

func methodOf(d WriteDeps, name string) skills.Sections {
	if d.Method == nil {
		return skills.Sections{}
	}
	return d.Method(name)
}

// ReviewerDraft is what the reviewer returns.
type ReviewerDraft struct {
	Unsupported []string        `json:"unsupported"`
	Gaps        []string        `json:"gaps"`
	Tensions    []ReviewTension `json:"tensions"`
}

// ReviewTension is one disagreement or tension the reviewer found in the
// evidence that the draft did not report. It parses from either a plain string
// or an object naming the passages, works, periods and claims.
type ReviewTension struct {
	Claim         string   `json:"claim"`
	Passages      []int64  `json:"chunk_ids,omitempty"`
	Works         []string `json:"works,omitempty"`
	Periods       []string `json:"periods,omitempty"`
	NeedsEvidence bool     `json:"needs_evidence,omitempty"`
}

// UnmarshalJSON accepts a tension as a bare sentence or as an object.
func (t *ReviewTension) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, `"`) {
		var claim string
		if err := json.Unmarshal(data, &claim); err != nil {
			return err
		}
		t.Claim = claim
		return nil
	}
	type plain ReviewTension
	var p plain
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	*t = ReviewTension(p)
	return nil
}

// Sentence renders the tension as one rewrite note or gap sentence.
func (t ReviewTension) Sentence() string {
	claim := strings.TrimSpace(t.Claim)
	if claim == "" {
		return ""
	}
	var parts []string
	if len(t.Works) > 0 {
		parts = append(parts, "works: "+strings.Join(t.Works, ", "))
	}
	if len(t.Periods) > 0 {
		parts = append(parts, "periods: "+strings.Join(t.Periods, ", "))
	}
	if len(t.Passages) > 0 {
		ids := make([]string, 0, len(t.Passages))
		for _, id := range t.Passages {
			ids = append(ids, fmt.Sprintf("[%d]", id))
		}
		parts = append(parts, "passages: "+strings.Join(ids, " "))
	}
	if len(parts) == 0 {
		return claim
	}
	return claim + " (" + strings.Join(parts, "; ") + ")"
}

const reviewPromptFile = "research_review.prompt"

// reviewTokensFloor is the reviewer's minimum output budget, which scales with its prompt.
const reviewTokensFloor = 16_000

func reviewTokens(promptChars int) int {
	n := 8_000 + promptChars
	if n < reviewTokensFloor {
		return reviewTokensFloor
	}
	if n > 32_000 {
		return 32_000
	}
	return n
}

// Review asks the reviewer which claims the evidence does not support and
// what is missing. A failed review call is not fatal: the report is done.
func Review(ctx context.Context, job store.ResearchJob, plan Plan, rep report.Report, d WriteDeps) (ReviewerDraft, error) {
	if d.Model == nil {
		return ReviewerDraft{}, nil
	}
	prompt, err := d.Loader.Text(reviewPromptFile)
	if err != nil {
		return ReviewerDraft{}, err
	}
	var b strings.Builder
	b.WriteString(prompt)
	b.WriteString("\n\nQuestion: ")
	b.WriteString(job.Question)
	b.WriteString(skeletonBlock(plan, nil))
	b.WriteString("\n\nDraft:\n")
	b.WriteString(rep.Markdown())
	if d.Store != nil {
		if rows, rerr := d.Store.EvidenceRows(ctx, job.ID); rerr == nil && len(rows) > 0 {
			b.WriteString("\n\nEvidence (cite the id):\n")
			block, berr := evidenceBlockWithCeiling(ctx, rows, d, evidenceTokenCeiling)
			if berr != nil {
				return ReviewerDraft{}, berr
			}
			b.WriteString(block)
		}
	}
	reviewPrompt := b.String()
	resp, err := d.Model.Generate(ctx, model.GenerateRequest{
		Messages:        []model.Message{{Role: "user", Content: reviewPrompt}},
		MaxTokens:       reviewTokens(len(reviewPrompt)),
		Role:            model.RoleUtility,
		ReasoningEffort: model.ReasoningEffortLow,
		NoThinking:      d.ReviewerNoThinking,
		AllowShort:      true,
	})
	if err != nil {
		return ReviewerDraft{}, err
	}
	start := strings.Index(resp.Text, "{")
	end := strings.LastIndex(resp.Text, "}")
	if start < 0 || end <= start {
		return ReviewerDraft{}, fmt.Errorf("research: the review returned no verdict (finish reason %q); raise the output budget", resp.FinishReason)
	}
	var draft ReviewerDraft
	if err := json.Unmarshal([]byte(resp.Text[start:end+1]), &draft); err != nil {
		return ReviewerDraft{}, fmt.Errorf("research: the review verdict is not JSON: %w", err)
	}
	return draft, nil
}

// writeTokens sizes the writer's output budget from its prompt. The ceiling is 32_000
// because a reasoning model spends thousands of tokens thinking before it writes a word:
// measured, a 16_000 ceiling was consumed entirely by reasoning and returned no draft, so
// every revision paid for a second call.
func writeTokens(promptChars int) int {
	n := 8_000 + promptChars
	if n > 32_000 {
		return 32_000
	}
	return n
}

// sourcesOf indexes the stored evidence by chunk id, in no particular order.
func scopeOf(job store.ResearchJob, plan Plan) *report.Scope {
	scope := &report.Scope{
		Method: job.Method, Kinds: job.Scope.Kinds,
		NewsExcluded: !job.Scope.IncludeJournalism,
		NewsOnly:     job.Scope.NewsMode == "only",
		After:        job.Scope.PublishedAfter, Before: job.Scope.PublishedBefore,
	}
	if job.Method == methodCompareSources {
		for _, concept := range plan.Concepts {
			if isWorkKind(concept.Kind) {
				scope.Works = append(scope.Works, concept.Term)
			}
		}
	}
	return scope
}

func sourcesOf(rows []store.EvidenceRow) map[int64]report.Source {
	out := make(map[int64]report.Source, len(rows))
	for _, row := range rows {
		if prev, seen := out[row.ChunkID]; seen {
			prev.Quote = mergeHarvestQuote("", prev.Quote, row.Quote)
			out[row.ChunkID] = prev
			continue
		}
		out[row.ChunkID] = report.Source{
			ChunkID: row.ChunkID, DocumentID: row.DocumentID,
			Title: row.Title, Kind: row.Kind, Authors: row.Authors,
			SourceName: row.SourceName, PublishedAt: row.PublishedAt,
			SectionPath: row.SectionPath, DeepLink: row.DeepLink,
			SourceLink: row.SourceLink, Quote: row.Quote, Truncated: row.Truncated,
			Locator: row.Locator, ReproducedWork: row.ReproducedWork,
			ReproducedAuthors: append([]string(nil), row.ReproducedAuthors...),
			Claim:             row.Note,
		}
	}
	return out
}

func writerPassageText(ctx context.Context, d WriteDeps, row store.EvidenceRow) string {
	text := row.Quote
	if d.PassageText != nil {
		if full, ok := d.PassageText(ctx, row.ChunkID); ok && strings.TrimSpace(full) != "" {
			text = full
		}
	}
	return text
}

func alignSourcesToWriter(ctx context.Context, sources map[int64]report.Source, rows []store.EvidenceRow, d WriteDeps) {
	byID := make(map[int64]store.EvidenceRow, len(rows))
	for _, row := range rows {
		if _, seen := byID[row.ChunkID]; !seen {
			byID[row.ChunkID] = row
		}
	}
	for id, src := range sources {
		text := writerPassageText(ctx, d, byID[id])
		if strings.TrimSpace(text) == "" {
			continue
		}
		src.Quote = text
		if d.PassageLocator != nil {
			if loc, ok := d.PassageLocator(ctx, id); ok && loc.StartChar != nil {
				l := loc
				l.DocumentID = src.Locator.DocumentID
				if len(l.SectionPath) == 0 {
					l.SectionPath = src.Locator.SectionPath
				}
				src.Locator = l
			}
		}
		sources[id] = src
	}
}

// citer assigns dense footnote numbers in the order the reader meets them.
type citer struct {
	rows    map[int64]report.Source
	order   []spanKey
	numbers map[spanKey]int
	spans   map[spanKey]report.Source
	alias   map[int64]int64
}

type spanKey struct {
	chunkID int64
	quote   string
}

type citationRef struct {
	id    int64
	quote string
	claim string
}

func newCiter(rows map[int64]report.Source) *citer {
	c := &citer{
		rows:    rows,
		numbers: make(map[spanKey]int, len(rows)),
		spans:   make(map[spanKey]report.Source, len(rows)),
		alias:   make(map[int64]int64),
	}
	seen := make(map[string]int64, len(rows))
	ids := make([]int64, 0, len(rows))
	for id := range rows {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		key := sourceDedupeKey(rows[id])
		if key == "" {
			continue
		}
		if keep, ok := seen[key]; ok {
			c.alias[id] = keep
			continue
		}
		seen[key] = id
	}
	return c
}

// numberRef returns the footnote number for a citation, allocating the next one
// on first use. False means the id is not in this job's evidence.
func (c *citer) numberRef(ref citationRef) (int, bool) {
	id := ref.id
	if keep, ok := c.alias[id]; ok {
		id = keep
	}
	base, ok := c.rows[id]
	if !ok {
		return 0, false
	}
	key, span := c.resolveSpan(id, base, ref)
	if n, seen := c.numbers[key]; seen {
		return n, true
	}
	c.order = append(c.order, key)
	n := len(c.order)
	c.numbers[key] = n
	c.spans[key] = span
	return n, true
}

func (c *citer) resolveSpan(id int64, base report.Source, ref citationRef) (spanKey, report.Source) {
	quote := strings.TrimSpace(ref.quote)
	if quote == "" {
		return spanKey{chunkID: id}, base
	}
	start, end, ok := reading.QuoteSpan(base.Quote, quote)
	if !ok {
		return spanKey{chunkID: id}, base
	}
	norm := reading.NormalizeQuote(quote)
	if norm == "" {
		return spanKey{chunkID: id}, base
	}
	key := spanKey{chunkID: id, quote: norm}
	span := base
	span.Quote = quote
	if base.Locator.StartChar != nil {
		s := *base.Locator.StartChar + start
		e := *base.Locator.StartChar + end
		span.Locator.StartChar = &s
		span.Locator.EndChar = &e
	}
	if claim := strings.TrimSpace(ref.claim); claim != "" {
		span.Claim = claim
	}
	return key, span
}

// sources is the sources list, in citation order, with number N at index N-1.
func (c *citer) sources() []report.Source {
	out := make([]report.Source, 0, len(c.order))
	for _, key := range c.order {
		out = append(out, c.spans[key])
	}
	return out
}

// assemble validates the draft against stored evidence and builds the model.
func assemble(job store.ResearchJob, plan Plan, draft writeDraft, rows map[int64]report.Source) (report.Report, error) {
	c := newCiter(rows)
	rep := report.Report{Question: job.Question, Method: job.Method}
	rep.Scope = scopeOf(job, plan)

	summary, _, _ := placeMarkers(draft.Summary, nil, c)
	rep.Summary = summary

	titles := make(map[string]string, len(plan.SubQuestions))
	for _, sub := range plan.SubQuestions {
		titles[sub.ID] = sub.Text
	}
	fallbacks := 0
	for _, section := range draft.Sections {
		blocks, used := buildBlocks(section.Paragraphs, section.Evidence, c, &sentenceMarkerDeduper{})
		fallbacks += used
		if len(blocks) == 0 {
			continue
		}
		title := section.Title
		if title == "" {
			title = titles[section.SubQuestionID]
		}
		rep.Sections = append(rep.Sections, report.Section{
			ID: sectionIdentity(section), Kind: sectionKind(section), Title: title, Lens: normalizedLens(section.Lens), Blocks: blocks,
		})
	}
	if len(draft.Synthesis.Paragraphs) > 0 {
		blocks, used := buildBlocks(draft.Synthesis.Paragraphs, draft.Synthesis.Evidence, c, &sentenceMarkerDeduper{})
		fallbacks += used
		rep.Synthesis = append(rep.Synthesis, blocks...)
	}
	for _, contradiction := range draft.Contradictions {
		if built, ok := buildContradiction(c, contradiction); ok {
			rep.Contradictions = append(rep.Contradictions, built)
		}
	}
	appendOpenQuestions(&rep, c, draft.OpenQuestions)
	dispositions, relationQuestions := relationDispositions(plan, draft, c)
	rep.RelationDispositions = dispositions
	rep.OpenQuestions = append(rep.OpenQuestions, relationQuestions...)
	rep.RelationsOmitted = len(plan.Relations) - len(dispositions)
	prependMissingPeriodQuestions(&rep, job, plan)
	rep.Glossary = mergeGlossary(plan.Glossary, draft.Glossary)
	rep.Sources = c.sources()
	if total := countBlocks(rep); fallbacks > 0 && total > 0 && fallbacks*2 > total {
		return rep, fmt.Errorf("%w: %d of %d paragraphs cited nothing after the claim", ErrNoInlineCitations, fallbacks, total)
	}
	return rep, nil
}

func prependMissingPeriodQuestions(rep *report.Report, job store.ResearchJob, plan Plan) {
	if !isTimelineMethod(job.Method) && !isTimelineMethod(plan.Method) {
		return
	}
	periods := planPeriods(plan)
	if len(periods) == 0 {
		return
	}
	covered := make(map[string]bool, len(rep.Sections))
	for _, section := range rep.Sections {
		if section.Kind == sectionKindPeriod {
			covered[strings.ToLower(strings.TrimSpace(section.ID))] = true
		}
	}
	questions := make([]string, 0, len(periods)+len(rep.OpenQuestions))
	for _, period := range periods {
		if covered[strings.ToLower(strings.TrimSpace(period))] {
			continue
		}
		questions = append(questions, fmt.Sprintf("The evidence holds no passage for the period %q.", period))
	}
	rep.OpenQuestions = append(questions, rep.OpenQuestions...)
}

func isTimelineMethod(method string) bool {
	return method == methodTimeline
}

func buildContradiction(c *citer, contradiction draftContradiction) (report.Contradiction, bool) {
	idsA := validEvidenceIDs(contradiction.EvidenceA, c)
	idsB := validEvidenceIDs(contradiction.EvidenceB, c)
	if len(idsA) == 0 || len(idsB) == 0 || sameSourceWork(c.rows[idsA[0]], c.rows[idsB[0]]) {
		return report.Contradiction{}, false
	}
	if clarify.SameEvidenceSides(idsA, idsB) || clarify.VagueContradictionSubject(contradiction.Note) {
		return report.Contradiction{}, false
	}
	if clarify.ReportedContradictionClaim(contradiction.ClaimA, c.rows[idsA[0]].Authors) ||
		clarify.ReportedContradictionClaim(contradiction.ClaimB, c.rows[idsB[0]].Authors) {
		return report.Contradiction{}, false
	}
	numbersA := c.numberIDs(idsA)
	numbersB := c.numberIDs(idsB)
	if len(numbersA) == 0 || len(numbersB) == 0 {
		return report.Contradiction{}, false
	}
	claimA := tidyAfterDroppedMarker(strings.TrimSpace(rewriteIDs(contradiction.ClaimA, c)))
	claimB := tidyAfterDroppedMarker(strings.TrimSpace(rewriteIDs(contradiction.ClaimB, c)))
	if claimA == "" || claimB == "" {
		return report.Contradiction{}, false
	}
	return report.Contradiction{
		ClaimA: claimA, EvidenceA: numbersA[0], ClaimB: claimB, EvidenceB: numbersB[0],
		ExtraA: numbersA[1:], ExtraB: numbersB[1:], Note: contradiction.Note,
	}, true
}

const maxReportGlossaryEntries = 12

func mergeGlossary(planTerms, written []GlossaryEntry) []report.GlossaryEntry {
	combined := normalizeGlossary(append(append([]GlossaryEntry(nil), planTerms...), written...))
	out := make([]report.GlossaryEntry, 0, len(combined))
	for _, entry := range combined {
		if len(out) >= maxReportGlossaryEntries {
			break
		}
		out = append(out, report.GlossaryEntry{Term: entry.Term, Definition: entry.Definition})
	}
	return out
}

func appendOpenQuestions(rep *report.Report, c *citer, questions []string) {
	for _, question := range questions {
		if rewritten := rewriteIDs(question, c); strings.TrimSpace(rewritten) != "" {
			rep.OpenQuestions = append(rep.OpenQuestions, rewritten)
		}
	}
}

func sourceDedupeKey(src report.Source) string {
	q := strings.Join(strings.Fields(strings.ToLower(src.Quote)), " ")
	if q == "" {
		return ""
	}
	return q
}

func validEvidenceIDs(ids []int64, c *citer) []int64 {
	out := make([]int64, 0, len(ids))
	seen := make(map[int64]bool, len(ids))
	for _, id := range ids {
		canon := canonicalID(id, c)
		if _, exists := c.rows[canon]; !exists || seen[canon] {
			continue
		}
		seen[canon] = true
		out = append(out, canon)
	}
	return out
}

func (c *citer) numberIDs(ids []int64) []int {
	out := make([]int, 0, len(ids))
	seen := make(map[int]bool, len(ids))
	for _, id := range ids {
		n, ok := c.numberRef(citationRef{id: id})
		if !ok || seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
	}
	return out
}

func canonicalID(id int64, c *citer) int64 {
	if keep, ok := c.alias[id]; ok {
		return keep
	}
	return id
}

func sameSourceWork(sa, sb report.Source) bool {
	if sa.ChunkID > 0 && sa.ChunkID == sb.ChunkID {
		return true
	}
	if sa.DocumentID > 0 && sa.DocumentID == sb.DocumentID {
		return true
	}
	ta := strings.ToLower(strings.TrimSpace(sa.Title))
	tb := strings.ToLower(strings.TrimSpace(sb.Title))
	return ta != "" && ta == tb
}

func countBlocks(rep report.Report) int {
	n := len(rep.Synthesis)
	for _, section := range rep.Sections {
		n += len(section.Blocks)
	}
	return n
}

// buildBlocks turns paragraphs into blocks, placing each marker after the claim
// it supports. `used` counts paragraphs that fell back to their evidence array
// because the prose carried no marker of its own.
func buildBlocks(paragraphs []string, evidence [][]int64, c *citer, deduper *sentenceMarkerDeduper) (blocks []report.Block, used int) {
	blocks = make([]report.Block, 0, len(paragraphs))
	for i, text := range paragraphs {
		if strings.TrimSpace(text) == "" {
			continue
		}
		var fallback []int64
		if i < len(evidence) {
			fallback = evidence[i]
		}
		placed, fell, ok := placeMarkers(text, fallback, c)
		if !ok || strings.TrimSpace(placed) == "" {
			continue
		}
		if fell {
			used++
		}
		text := deduper.apply(placed)
		blocks = append(blocks, report.Block{
			Text:      text,
			Footnotes: footnoteOrder(text),
		})
	}
	return blocks, used
}

func placeMarkers(text string, fallback []int64, c *citer) (string, bool, bool) {
	out := rewriteIDs(text, c)
	numbers := footnoteOrder(out)
	if len(numbers) > 0 {
		return out, false, true
	}
	applied := make([]int, 0, len(fallback))
	for _, id := range fallback {
		if n, ok := c.numberRef(citationRef{id: id}); ok {
			applied = append(applied, n)
		}
	}
	if len(applied) == 0 {
		return "", false, false
	}
	var marks strings.Builder
	for _, n := range applied {
		fmt.Fprintf(&marks, " [%d]", n)
	}
	return appendAfterLastSentence(out, marks.String()), true, true
}

func appendAfterLastSentence(text, marks string) string {
	trimmed := strings.TrimRight(text, " \t\n")
	if trimmed == "" {
		return marks
	}
	end := len(trimmed)
	for end > 0 && strings.ContainsRune("\"'”’)]", rune(trimmed[end-1])) {
		end--
	}
	if end > 0 && strings.ContainsRune(".!?", rune(trimmed[end-1])) {
		end--
	}
	if end == 0 {
		return trimmed + marks
	}
	return trimmed[:end] + marks + trimmed[end:]
}

var markerPattern = regexp.MustCompile(`\[(\d{1,9})\]`)

var spanMarkerPattern = regexp.MustCompile(`\[(\d{1,9})(?::("(?:[^"\\]|\\.)*"))?\]`)

// markerIDs lists the bracketed numbers in a paragraph, in order of appearance.
func markerIDs(text string) []int64 {
	matches := markerPattern.FindAllStringSubmatch(text, -1)
	out := make([]int64, 0, len(matches))
	for _, match := range matches {
		id, err := strconv.ParseInt(match[1], 10, 64)
		if err != nil {
			continue
		}
		out = append(out, id)
	}
	return out
}

func rewriteIDs(text string, c *citer) string {
	if strings.TrimSpace(text) == "" {
		return text
	}
	matches := spanMarkerPattern.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return text
	}
	var b strings.Builder
	b.Grow(len(text))
	last := 0
	for _, loc := range matches {
		b.WriteString(text[last:loc[0]])
		ref, ok := parseCitationMarker(text[loc[0]:loc[1]])
		if ok {
			ref.claim = markerClaim(text, loc[0])
			if n, has := c.numberRef(ref); has {
				fmt.Fprintf(&b, "[%d]", n)
			}
		}
		last = loc[1]
	}
	b.WriteString(text[last:])
	return collapseSameMarkers(b.String())
}

func parseCitationMarker(match string) (citationRef, bool) {
	groups := spanMarkerPattern.FindStringSubmatch(match)
	if groups == nil {
		return citationRef{}, false
	}
	id, err := strconv.ParseInt(groups[1], 10, 64)
	if err != nil {
		return citationRef{}, false
	}
	ref := citationRef{id: id}
	if groups[2] != "" {
		if quoted, uerr := strconv.Unquote(groups[2]); uerr == nil {
			ref.quote = quoted
		} else {
			ref.quote = strings.Trim(groups[2], `"`)
		}
	}
	return ref, true
}

func markerClaim(text string, matchStart int) string {
	if matchStart <= 0 || matchStart > len(text) {
		return ""
	}
	prefix := text[:matchStart]
	start := 0
	for i := len(prefix) - 1; i > 0; i-- {
		c := prefix[i]
		if c != '.' && c != '!' && c != '?' && c != '\n' {
			continue
		}
		if i+1 >= len(prefix) || prefix[i+1] == ' ' || prefix[i+1] == '\t' || prefix[i+1] == '\n' {
			start = i + 1
			break
		}
	}
	claim := strings.TrimSpace(prefix[start:])
	claim = spanMarkerPattern.ReplaceAllString(claim, "")
	return strings.TrimSpace(claim)
}

var sameMarkerRun = regexp.MustCompile(`\[\d+\](?:\s*\[\d+\])+`)

func collapseSameMarkers(text string) string {
	return sameMarkerRun.ReplaceAllStringFunc(text, func(run string) string {
		nums := markerPattern.FindAllString(run, -1)
		if len(nums) < 2 {
			return run
		}
		kept := nums[:1]
		for _, n := range nums[1:] {
			if n != kept[len(kept)-1] {
				kept = append(kept, n)
			}
		}
		return strings.Join(kept, "")
	})
}

func tidyAfterDroppedMarker(text string) string {
	for strings.Contains(text, "  ") {
		text = strings.ReplaceAll(text, "  ", " ")
	}
	text = strings.ReplaceAll(text, " .", ".")
	text = strings.ReplaceAll(text, " ,", ",")
	return text
}

func footnoteOrder(text string) []int {
	ids := markerIDs(text)
	seen := make(map[int]bool, len(ids))
	out := make([]int, 0, len(ids))
	for _, id := range ids {
		n := int(id)
		if seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
	}
	return out
}

// evidenceIDs is one paragraph's evidence ids, tolerant of how the writer wrote them.
type evidenceIDs []int64

// UnmarshalJSON accepts a number, a quoted number, or an object with an id field.
func (e *evidenceIDs) UnmarshalJSON(b []byte) error {
	var raw []any
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	out := make(evidenceIDs, 0, len(raw))
	for _, v := range raw {
		switch t := v.(type) {
		case float64:
			out = append(out, int64(t))
		case string:
			if n, err := strconv.ParseInt(strings.TrimSpace(t), 10, 64); err == nil {
				out = append(out, n)
			}
		case map[string]any:
			for _, key := range []string{"chunk_id", "id", "evidence_id"} {
				if n, ok := t[key].(float64); ok {
					out = append(out, int64(n))
					break
				}
			}
		}
	}
	*e = out
	return nil
}

func parseDraft(raw string) (writeDraft, error) {
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start < 0 || end <= start {
		return writeDraft{}, fmt.Errorf("research: no report object in the answer")
	}
	body := []byte(raw[start : end+1])
	var draft writeDraft
	if err := json.Unmarshal(body, &draft); err == nil {
		draft.Relations = append(draft.Relations, legacyRelationStatuses(draft.RelationStatus)...)
		return draft, nil
	}
	var loose looseDraft
	if err := json.Unmarshal(body, &loose); err != nil {
		return writeDraft{}, fmt.Errorf("research: report json: %w", err)
	}
	return loose.toStrict(), nil
}

func legacyRelationStatuses(statuses map[string]string) []draftRelation {
	if len(statuses) == 0 {
		return nil
	}
	keys := make([]string, 0, len(statuses))
	for key := range statuses {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	out := make([]draftRelation, 0, len(keys))
	for _, key := range keys {
		from, to, ok := strings.Cut(key, "->")
		if !ok {
			continue
		}
		out = append(out, draftRelation{From: strings.TrimSpace(from), To: strings.TrimSpace(to), Status: statuses[key]})
	}
	return out
}
