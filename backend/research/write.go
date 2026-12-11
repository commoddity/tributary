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

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

const writePromptFile = "research_write.prompt"

// writeDraft is the model's answer. It cites evidence by chunk id; the
// footnote numbers are assigned here, never taken from the model.
type writeDraft struct {
	Summary  string `json:"summary"`
	Sections []struct {
		SubQuestionID string    `json:"sub_question_id"`
		Title         string    `json:"title"`
		Paragraphs    []string  `json:"paragraphs"`
		Evidence      [][]int64 `json:"evidence"`
	} `json:"sections"`
	Synthesis struct {
		Paragraphs []string  `json:"paragraphs"`
		Evidence   [][]int64 `json:"evidence"`
	} `json:"synthesis"`
	Contradictions []struct {
		ClaimA    string  `json:"claim_a"`
		EvidenceA []int64 `json:"evidence_a"`
		ClaimB    string  `json:"claim_b"`
		EvidenceB []int64 `json:"evidence_b"`
		Note      string  `json:"note"`
	} `json:"contradictions"`
	OpenQuestions []string `json:"open_questions"`
}

// looseDraft is writeDraft with evidence ids that may be quoted or object-shaped.
//
// A reasoning model sometimes writes "3887" instead of 3887, and one question in a
// twelve-question run failed outright because a single evidence id arrived quoted: the whole
// report was lost to a JSON error rather than a usable draft. A quoted number is not a different
// claim, so a second parse accepts it instead of failing the job.
type looseDraft struct {
	Summary  string `json:"summary"`
	Sections []struct {
		SubQuestionID string        `json:"sub_question_id"`
		Title         string        `json:"title"`
		Paragraphs    []string      `json:"paragraphs"`
		Evidence      []evidenceIDs `json:"evidence"`
	} `json:"sections"`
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
	OpenQuestions []string `json:"open_questions"`
}

// toStrict converts a tolerant parse into the strict shape the writer works with.
func (l looseDraft) toStrict() writeDraft {
	out := writeDraft{Summary: l.Summary, OpenQuestions: l.OpenQuestions}
	for _, s := range l.Sections {
		sec := struct {
			SubQuestionID string    `json:"sub_question_id"`
			Title         string    `json:"title"`
			Paragraphs    []string  `json:"paragraphs"`
			Evidence      [][]int64 `json:"evidence"`
		}{SubQuestionID: s.SubQuestionID, Title: s.Title, Paragraphs: s.Paragraphs}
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
		con := struct {
			ClaimA    string  `json:"claim_a"`
			EvidenceA []int64 `json:"evidence_a"`
			ClaimB    string  `json:"claim_b"`
			EvidenceB []int64 `json:"evidence_b"`
			Note      string  `json:"note"`
		}{ClaimA: c.ClaimA, ClaimB: c.ClaimB, Note: c.Note,
			EvidenceA: []int64(c.EvidenceA), EvidenceB: []int64(c.EvidenceB)}
		out.Contradictions = append(out.Contradictions, con)
	}
	return out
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
	Method     func(name string) (string, map[string]string)
	// PassageText resolves a cited chunk to the text the writer should read.
	//
	// The harvest stores the sentence a sub-question relied on, averaging under 200
	// characters, while the chunk it came from averages over 1,800. A writer given only
	// the sentence writes claims about an argument it cannot see: eight of eight reports
	// in a measured run failed faithfulness, citation precision and section fidelity
	// because the cited sentence did not contain the claim it was attached to.
	//
	// Nil falls back to the stored quote.
	PassageText func(ctx context.Context, chunkID int64) (string, bool)
}

// evidenceProvenance is the line telling the writer what a passage is: author, kind, date and
// section. The judge is handed these fields and told to use them — a passage whose kind is
// `book` is primary text, an `article` discussing that theorist is commentary — while the
// writer was given only source and title, so it could not answer the question it is scored on.
func evidenceProvenance(row store.EvidenceRow) string {
	parts := make([]string, 0, 4)
	if len(row.Authors) > 0 {
		parts = append(parts, strings.Join(row.Authors, ", "))
	}
	if row.Kind != "" {
		parts = append(parts, row.Kind)
	}
	if row.PublishedAt != nil {
		parts = append(parts, row.PublishedAt.UTC().Format("2006"))
	}
	if path := strings.Join(row.SectionPath, " > "); strings.TrimSpace(path) != "" {
		parts = append(parts, path)
	}
	return strings.Join(parts, " · ")
}

// evidenceContextChars bounds how much of a chunk the writer reads per source.
//
// A job can harvest seventy rows; at full chunk length that is over 130,000 characters of
// evidence in one prompt, which crowds out the instructions and the sub-questions. This is
// enough to carry the argument a claim rests on and small enough that seventy of them still
// fit.
const evidenceContextChars = 2000

// ReportStore persists and reads reports.
type ReportStore interface {
	EvidenceRows(ctx context.Context, jobID uuid.UUID) ([]store.EvidenceRow, error)
	SaveReport(ctx context.Context, jobID uuid.UUID, revision int, rep report.Report, writeVersion, reviewVersion string) error
	LatestReport(ctx context.Context, jobID uuid.UUID) (report.Report, error)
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
	var b strings.Builder
	b.WriteString(prompt)
	b.WriteString("\n\nQuestion: ")
	b.WriteString(job.Question)
	if body, glossary := methodOf(d, plan.Method); body != "" {
		b.WriteString("\n\nMethod:\n")
		b.WriteString(body)
		if len(glossary) > 0 {
			b.WriteString("\nTerms:\n")
			terms := make([]string, 0, len(glossary))
			for term := range glossary {
				terms = append(terms, term)
			}
			slices.Sort(terms)
			for _, term := range terms {
				fmt.Fprintf(&b, "- %s: %s\n", term, glossary[term])
			}
		}
	}
	b.WriteString("\n\nSub-questions:\n")
	for _, sub := range plan.SubQuestions {
		fmt.Fprintf(&b, "- %s: %s\n", sub.ID, sub.Text)
	}
	b.WriteString("\nEvidence (cite the id):\n")
	for _, row := range rows {
		// The passage the citation points at, not only the sentence the sub-question relied
		// on. A writer shown a 174-character fragment writes claims about an argument it
		// cannot see, and the citation then fails against the section a reader would open.
		text := row.Quote
		if d.PassageText != nil {
			if full, ok := d.PassageText(ctx, row.ChunkID); ok && strings.TrimSpace(full) != "" {
				text = full
			}
		}
		fmt.Fprintf(&b, "\n[%d] %s · %s\n", row.ChunkID, row.SourceName, row.Title)
		if prov := evidenceProvenance(row); prov != "" {
			fmt.Fprintf(&b, "%s\n", prov)
		}
		if len(text) > evidenceContextChars {
			fmt.Fprintf(&b, "%s (clipped)\n", clip(text, evidenceContextChars))
		} else {
			fmt.Fprintf(&b, "%s\n", text)
		}
	}

	promptText := b.String()
	resp, err := d.Model.Generate(ctx, model.GenerateRequest{
		Messages: []model.Message{{Role: "user", Content: promptText}},
		// The answer is one JSON object, and a model that reasons first spends a small
		// budget on reasoning: 3,000 was consumed entirely, the text came back empty,
		// and the caller retried until the job looked wedged. Scaling with the prompt
		// rather than a flat 8,000, because 63 rows of evidence made the reasoning
		// longer and cut the JSON off at the same ceiling on all three attempts.
		// Whether the object is usable is the parser's call, not this caller's.
		MaxTokens:  writeTokens(len(promptText)),
		Role:       model.RoleChat,
		AllowShort: true,
	})
	if err != nil {
		return report.Report{}, err
	}
	draft, err := parseDraft(resp.Text)
	// A report cut off at the ceiling is retried once at double the budget, as the shortlist
	// stage does. Measured: two of five reports were lost this way and the engine's retry
	// re-sent the same budget into the same wall. A refusal is not retried — it would fail
	// again — so the finish reason decides.
	if err != nil && resp.FinishReason == "length" {
		bigger := writeTokens(len(promptText)) * 2
		if bigger > 32_000 {
			bigger = 32_000
		}
		if again, serr := d.Model.Generate(ctx, model.GenerateRequest{
			Messages:  []model.Message{{Role: "user", Content: promptText}},
			MaxTokens: bigger, Role: model.RoleChat, AllowShort: true,
		}); serr == nil && again.FinishReason != "length" {
			if redraft, perr := parseDraft(again.Text); perr == nil {
				draft, err = redraft, nil
			}
		}
	}
	if err != nil {
		return report.Report{}, err
	}
	rep, err := assemble(job, plan, draft, sources)
	// The model wrote an argument but not the attribution: the citation contract
	// is the whole point of the report, so ask once more with the failure named.
	// The same one-retry pattern DraftPlan uses, for the same reason — a
	// deterministic rejection otherwise loops until the job fails.
	if errors.Is(err, ErrNoInlineCitations) {
		retry := b.String() + "\n\nThe previous draft was rejected: " + err.Error() +
			"\nPut the evidence id in the paragraph text, immediately after the claim it supports."
		if again, rerr := d.Model.Generate(ctx, model.GenerateRequest{
			Messages: []model.Message{{Role: "user", Content: retry}}, MaxTokens: writeTokens(len(retry)),
			Role: model.RoleChat, AllowShort: true,
		}); rerr == nil {
			if redraft, perr := parseDraft(again.Text); perr == nil {
				if fixed, aerr := assemble(job, plan, redraft, sources); aerr == nil {
					rep, err = fixed, nil
				}
			}
		}
	}
	if err != nil {
		return report.Report{}, err
	}
	rep.Partial = d.Partial
	rep.Unanswered = d.Unanswered
	// Stamped here rather than inside assemble: the writer never writes the link, so
	// it cannot invent or contradict the report it extends.
	rep.Continues = d.Continues
	rep.GeneratedAt = time.Now().UTC()
	writeVersion, _ := d.Loader.Version(writePromptFile)
	if err := d.Store.SaveReport(ctx, job.ID, revision, rep, writeVersion, ""); err != nil {
		return report.Report{}, err
	}
	return rep, nil
}

func methodOf(d WriteDeps, name string) (string, map[string]string) {
	if d.Method == nil {
		return "", nil
	}
	return d.Method(name)
}

// ReviewerDraft is what the reviewer returns.
type ReviewerDraft struct {
	Unsupported []string `json:"unsupported"`
	Gaps        []string `json:"gaps"`
}

const reviewPromptFile = "research_review.prompt"

// Review asks the reviewer which claims the evidence does not support and
// what is missing. A failed review call is not fatal: the report is done.
func Review(ctx context.Context, job store.ResearchJob, rep report.Report, d WriteDeps) (ReviewerDraft, error) {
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
	b.WriteString("\n\nDraft:\n")
	b.WriteString(rep.Markdown())
	resp, err := d.Model.Generate(ctx, model.GenerateRequest{
		Messages:  []model.Message{{Role: "user", Content: b.String()}},
		MaxTokens: 2_500,
		Role:      model.RoleUtility,
		// A structured answer, like the writer: `{}` means the review found no
		// gaps and is a valid response, so the chat length floor does not apply.
		AllowShort: true,
	})
	if err != nil {
		return ReviewerDraft{}, err
	}
	start := strings.Index(resp.Text, "{")
	end := strings.LastIndex(resp.Text, "}")
	if start < 0 || end <= start {
		return ReviewerDraft{}, nil
	}
	var draft ReviewerDraft
	if err := json.Unmarshal([]byte(resp.Text[start:end+1]), &draft); err != nil {
		return ReviewerDraft{}, nil
	}
	return draft, nil
}

// writeTokens sizes the writer's output budget from its prompt.
//
// The report is the largest thing any call produces and grows with the evidence. A
// flat budget truncated the JSON on a two-work harvest, which parses as "unexpected
// end of JSON input" and retried into the same wall. The cap matches the harvest's so
// one pathological prompt cannot ask for an unbounded completion.
func writeTokens(promptChars int) int {
	n := 8_000 + promptChars
	if n > 16_000 {
		return 16_000
	}
	return n
}

// sourcesOf indexes the stored evidence by chunk id, in no particular order.
//
// Numbering is deliberately not done here. Footnote numbers are assigned in
// reading order by the citer, because the evidence rows arrive sorted by
// sub-question and chunk id — an order with no relation to the order a reader
// meets the citations. Numbering from it produced [1] [3] [4] [6] with the gaps
// in the middle of a paragraph, and a report whose numbers could not be followed.
func sourcesOf(rows []store.EvidenceRow) map[int64]report.Source {
	out := make(map[int64]report.Source, len(rows))
	for _, row := range rows {
		if _, seen := out[row.ChunkID]; seen {
			continue
		}
		out[row.ChunkID] = report.Source{
			ChunkID: row.ChunkID, DocumentID: row.DocumentID,
			Title: row.Title, Kind: row.Kind, Authors: row.Authors,
			SourceName: row.SourceName, PublishedAt: row.PublishedAt,
			SectionPath: row.SectionPath, DeepLink: row.DeepLink,
			SourceLink: row.SourceLink, Quote: row.Quote, Truncated: row.Truncated,
			Locator: row.Locator,
		}
	}
	return out
}

// citer assigns dense footnote numbers in the order the reader meets them.
//
// One citer spans the whole report, so [1] is the first passage cited and [N] the last
// with nothing skipped. Evidence that is never cited holds no number and never reaches
// the sources list: a reader following markers must be able to read them as a sequence.
type citer struct {
	rows    map[int64]report.Source
	order   []int64
	numbers map[int64]int
}

func newCiter(rows map[int64]report.Source) *citer {
	return &citer{rows: rows, numbers: make(map[int64]int, len(rows))}
}

// number returns the footnote number for a chunk, allocating the next one on
// first use. False means the id is not in this job's evidence.
func (c *citer) number(id int64) (int, bool) {
	if _, ok := c.rows[id]; !ok {
		return 0, false
	}
	if n, ok := c.numbers[id]; ok {
		return n, true
	}
	c.order = append(c.order, id)
	n := len(c.order)
	c.numbers[id] = n
	return n, true
}

// sources is the sources list, in citation order, with number N at index N-1.
func (c *citer) sources() []report.Source {
	out := make([]report.Source, 0, len(c.order))
	for _, id := range c.order {
		out = append(out, c.rows[id])
	}
	return out
}

// assemble validates the draft against stored evidence and builds the model.
//
// The model writes the evidence id in place and `placeMarkers` turns each into its
// dense number; a paragraph that arrived with none gets its evidence array appended to
// its last sentence. A paragraph whose citations resolve to nothing is dropped, as is a
// contradiction without a citation on each side. Sources are numbered from the
// citations actually made, so the list has no read-but-unused entry and no gaps.
func assemble(job store.ResearchJob, plan Plan, draft writeDraft, rows map[int64]report.Source) (report.Report, error) {
	c := newCiter(rows)
	rep := report.Report{Question: job.Question, Method: job.Method}

	summary, _, _ := placeMarkers(draft.Summary, nil, c)
	rep.Summary = summary

	titles := make(map[string]string, len(plan.SubQuestions))
	for _, sub := range plan.SubQuestions {
		titles[sub.ID] = sub.Text
	}
	fallbacks := 0
	for _, section := range draft.Sections {
		blocks, used := buildBlocks(section.Paragraphs, section.Evidence, c)
		fallbacks += used
		if len(blocks) == 0 {
			continue
		}
		title := section.Title
		if title == "" {
			title = titles[section.SubQuestionID]
		}
		rep.Sections = append(rep.Sections, report.Section{ID: section.SubQuestionID, Title: title, Blocks: blocks})
	}
	if len(draft.Synthesis.Paragraphs) > 0 {
		blocks, used := buildBlocks(draft.Synthesis.Paragraphs, draft.Synthesis.Evidence, c)
		fallbacks += used
		rep.Synthesis = append(rep.Synthesis, blocks...)
	}
	for _, contradiction := range draft.Contradictions {
		a, okA := firstFootnote(contradiction.EvidenceA, c)
		b, okB := firstFootnote(contradiction.EvidenceB, c)
		if !okA || !okB || strings.TrimSpace(contradiction.ClaimA) == "" || strings.TrimSpace(contradiction.ClaimB) == "" {
			continue
		}
		rep.Contradictions = append(rep.Contradictions, report.Contradiction{
			ClaimA: contradiction.ClaimA, EvidenceA: a, ClaimB: contradiction.ClaimB, EvidenceB: b, Note: contradiction.Note,
		})
	}
	// Open questions go through the same id rewriting as the prose.
	//
	// They were copied verbatim, so a report shipped questions containing raw evidence ids —
	// "which chapter contains the passage in [3944]" — while every marker in the prose had been
	// renumbered to a footnote. A reader cannot resolve a chunk id, and the judge read them as
	// citations pointing at nothing.
	for _, question := range draft.OpenQuestions {
		if rewritten := rewriteIDs(question, c); strings.TrimSpace(rewritten) != "" {
			rep.OpenQuestions = append(rep.OpenQuestions, rewritten)
		}
	}
	rep.Sources = c.sources()
	// A report that leaned on the paragraph arrays for most of its citations is
	// not following the contract, and the marker placement is a guess rather than
	// the model's own attribution. Say so, so the caller retries with this error.
	if total := countBlocks(rep); fallbacks > 0 && total > 0 && fallbacks*2 > total {
		return rep, fmt.Errorf("%w: %d of %d paragraphs cited nothing after the claim", ErrNoInlineCitations, fallbacks, total)
	}
	return rep, nil
}

// ErrNoInlineCitations means the model wrote an argument without saying which
// passage each claim rests on.
var ErrNoInlineCitations = errors.New("research: citations were not placed in the prose")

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
func buildBlocks(paragraphs []string, evidence [][]int64, c *citer) (blocks []report.Block, used int) {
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
		blocks = append(blocks, report.Block{
			Text:      placed,
			Footnotes: footnoteOrder(placed),
		})
	}
	return blocks, used
}

// placeMarkers rewrites the evidence ids in a paragraph to dense footnote
// numbers, in place, right after the claim that carries them.
//
// When the paragraph names none, fallback is appended to the end of its last
// sentence — the paragraph's own claim is then the only thing the citations can
// be attached to, and one trailing run is better than a dropped paragraph. The
// bool reports that the fallback was used, which `assemble` counts.
func placeMarkers(text string, fallback []int64, c *citer) (string, bool, bool) {
	out := rewriteIDs(text, c)
	numbers := footnoteOrder(out)
	if len(numbers) > 0 {
		return out, false, true
	}
	applied := make([]int, 0, len(fallback))
	for _, id := range fallback {
		if n, ok := c.number(id); ok {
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

// appendAfterLastSentence puts markers after the final sentence of a paragraph,
// inside any closing quotation mark and before the sentence's own full stop.
//
// "…is a structural condition." becomes "…is a structural condition [1].": a
// marker outside the quote reads as the quotation being the source rather than
// the claim, and one after the full stop reads as a footnote to the paragraph.
func appendAfterLastSentence(text, marks string) string {
	trimmed := strings.TrimRight(text, " \t\n")
	if trimmed == "" {
		return marks
	}
	// Walk back over trailing closing quotes and the full stop that ends the
	// last sentence, so the marker can be inserted between them.
	end := len(trimmed)
	for end > 0 && strings.ContainsRune("\"'”’)]", rune(trimmed[end-1])) {
		end--
	}
	if end > 0 && strings.ContainsRune(".!?", rune(trimmed[end-1])) {
		end--
	}
	if end == 0 {
		// No sentence terminator at all: the markers close the paragraph.
		return trimmed + marks
	}
	return trimmed[:end] + marks + trimmed[end:]
}

// markerPattern matches a bracketed number in report prose.
var markerPattern = regexp.MustCompile(`\[(\d{1,9})\]`)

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

// rewriteIDs replaces each evidence id in a paragraph with its dense footnote
// number.
//
// The model is given evidence ids and writes them after the claim it is making,
// so a paragraph arrives as "…the surplus [3887]". A chunk id is rewritten to its
// number on first use; a number that resolves to nothing is removed rather than
// left as a link that goes nowhere.
func rewriteIDs(text string, c *citer) string {
	if strings.TrimSpace(text) == "" {
		return text
	}
	return markerPattern.ReplaceAllStringFunc(text, func(match string) string {
		id, err := strconv.ParseInt(match[1:len(match)-1], 10, 64)
		if err != nil {
			return ""
		}
		n, ok := c.number(id)
		if !ok {
			// A number that resolves to nothing is a link to nowhere. Removing it
			// is honest; the claim keeps whatever citations do resolve.
			return ""
		}
		return fmt.Sprintf("[%d]", n)
	})
}

// footnoteOrder lists the numbers a rendered paragraph cites, in order, one
// entry each. It is the block's manifest: the markers are already in the prose,
// so the renderers no longer append anything.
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

func firstFootnote(chunks []int64, c *citer) (int, bool) {
	for _, id := range chunks {
		if n, ok := c.number(id); ok {
			return n, true
		}
	}
	return 0, false
}

// evidenceIDs is one paragraph's evidence ids, tolerant of how the writer wrote them.
//
// The schema says integers, and a reasoning model still sometimes emits "3887" as a string —
// measured: one question in a twelve-question run failed outright because a single evidence id
// arrived quoted, and the whole report was lost to a JSON error rather than a usable draft. A
// quoted number is not a different claim, so it is accepted.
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
			// A model that read the prompt as "cite the evidence object" emits {"chunk_id": 12}.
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
		return draft, nil
	}
	// One quoted evidence id must not cost the whole report. The strict parse is tried first so
	// an ordinary draft takes the ordinary path; the tolerant parse only runs when it fails, and
	// a body neither parser can read is still an error.
	var loose looseDraft
	if err := json.Unmarshal(body, &loose); err != nil {
		return writeDraft{}, fmt.Errorf("research: report json: %w", err)
	}
	return loose.toStrict(), nil
}
