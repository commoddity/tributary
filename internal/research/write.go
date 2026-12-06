package research

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/internal/model"
	"github.com/commoddity/tributary/internal/prompts"
	"github.com/commoddity/tributary/internal/report"
	"github.com/commoddity/tributary/internal/store"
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

// WriteDeps is what the writer needs.
type WriteDeps struct {
	Model   model.Model
	Loader  prompts.Loader
	Store   ReportStore
	Partial bool
	// Unanswered names sub-questions the harvest could not fill. They are
	// carried into the report so a thin report says why it is thin.
	Unanswered []string
	Method     func(name string) (string, map[string]string)
}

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
	sources, byChunk := sourcesOf(rows)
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
		fmt.Fprintf(&b, "\n[%d] %s · %s\n%s\n", row.ChunkID, row.SourceName, row.Title, clip(row.Quote, 600))
	}

	resp, err := d.Model.Generate(ctx, model.GenerateRequest{
		Messages:  []model.Message{{Role: "user", Content: b.String()}},
		MaxTokens: 8_000,
		Role:      model.RoleChat,
		// The answer is one JSON object, and a model that reasons before writing
		// spends most of a small budget on reasoning: the earlier 3000 was
		// entirely consumed, the text came back empty, and the chain reported
		// "near-empty answer" — which retried writing until the job looked
		// wedged. The parser below decides whether the object is usable, so the
		// length floor is not this caller's guard.
		AllowShort: true,
	})
	if err != nil {
		return report.Report{}, err
	}
	draft, err := parseDraft(resp.Text)
	if err != nil {
		return report.Report{}, err
	}
	rep := assemble(job, plan, draft, sources, byChunk)
	rep.Partial = d.Partial
	rep.Unanswered = d.Unanswered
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

// sourcesOf builds the footnote sources in evidence order and a lookup from
// chunk id to footnote number.
func sourcesOf(rows []store.EvidenceRow) ([]report.Source, map[int64]int) {
	sources := make([]report.Source, 0, len(rows))
	byChunk := make(map[int64]int, len(rows))
	for _, row := range rows {
		if _, seen := byChunk[row.ChunkID]; seen {
			continue
		}
		byChunk[row.ChunkID] = len(sources) + 1
		sources = append(sources, report.Source{
			ChunkID: row.ChunkID, Title: row.Title, Kind: row.Kind, Authors: row.Authors,
			SourceName: row.SourceName, PublishedAt: row.PublishedAt,
			SectionPath: row.SectionPath, DeepLink: row.DeepLink,
			SourceLink: row.SourceLink, Quote: row.Quote, Truncated: row.Truncated,
			Locator: row.Locator,
		})
	}
	return sources, byChunk
}

// assemble validates the draft against stored evidence and builds the model.
// A claim whose citations do not resolve is dropped, and so is a contradiction
// without a valid citation on each side.
func assemble(job store.ResearchJob, plan Plan, draft writeDraft, sources []report.Source, byChunk map[int64]int) report.Report {
	rep := report.Report{Question: job.Question, Method: job.Method, Summary: rewriteMarkers(draft.Summary, byChunk), Sources: sources}
	titles := make(map[string]string, len(plan.SubQuestions))
	for _, sub := range plan.SubQuestions {
		titles[sub.ID] = sub.Text
	}
	for _, section := range draft.Sections {
		blocks := buildBlocks(section.Paragraphs, section.Evidence, byChunk)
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
		rep.Synthesis = append(rep.Synthesis, buildBlocks(draft.Synthesis.Paragraphs, draft.Synthesis.Evidence, byChunk)...)
	}
	for _, c := range draft.Contradictions {
		a, okA := firstFootnote(c.EvidenceA, byChunk)
		b, okB := firstFootnote(c.EvidenceB, byChunk)
		if !okA || !okB || strings.TrimSpace(c.ClaimA) == "" || strings.TrimSpace(c.ClaimB) == "" {
			continue
		}
		rep.Contradictions = append(rep.Contradictions, report.Contradiction{
			ClaimA: c.ClaimA, EvidenceA: a, ClaimB: c.ClaimB, EvidenceB: b, Note: c.Note,
		})
	}
	rep.OpenQuestions = draft.OpenQuestions
	return rep
}

func buildBlocks(paragraphs []string, evidence [][]int64, byChunk map[int64]int) []report.Block {
	blocks := make([]report.Block, 0, len(paragraphs))
	for i, text := range paragraphs {
		text = rewriteMarkers(text, byChunk)
		if strings.TrimSpace(text) == "" {
			continue
		}
		var cited []int64
		if i < len(evidence) {
			cited = evidence[i]
		}
		marks := footnotesFor(cited, byChunk)
		if len(marks) == 0 {
			// A substantive claim with no resolvable source is dropped rather
			// than presented as sourced.
			continue
		}
		blocks = append(blocks, report.Block{Text: text, Footnotes: marks})
	}
	return blocks
}

// markerPattern matches a bracketed number in report prose.
var markerPattern = regexp.MustCompile(`\[(\d{1,9})\]`)

// rewriteMarkers makes the numbers in a paragraph agree with the footnotes the
// report will render.
//
// The model is given evidence ids and naturally writes them into the prose, so a
// paragraph arrives as "…the surplus [3887]" while the report's footnotes are
// numbered 1..n. The prose marker pointed at nothing: the page showed a dead
// grey [3887] and had to name the work in words instead. A chunk id is rewritten
// to its footnote number; a number that resolves to nothing is removed rather
// than left as a link that goes nowhere.
func rewriteMarkers(text string, byChunk map[int64]int) string {
	valid := make(map[int64]bool, len(byChunk))
	for _, n := range byChunk {
		valid[int64(n)] = true
	}
	return markerPattern.ReplaceAllStringFunc(text, func(match string) string {
		id, err := strconv.ParseInt(match[1:len(match)-1], 10, 64)
		if err != nil {
			return ""
		}
		if n, ok := byChunk[id]; ok {
			return fmt.Sprintf("[%d]", n)
		}
		if valid[id] {
			// Already a footnote number this report has.
			return match
		}
		// A number that resolves to nothing is a link to nowhere. Removing it is
		// honest; the paragraph still carries its assigned footnotes.
		return ""
	})
}

func footnotesFor(chunks []int64, byChunk map[int64]int) []int {
	seen := map[int]bool{}
	out := make([]int, 0, len(chunks))
	for _, id := range chunks {
		if n, ok := byChunk[id]; ok && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

func firstFootnote(chunks []int64, byChunk map[int64]int) (int, bool) {
	for _, id := range chunks {
		if n, ok := byChunk[id]; ok {
			return n, true
		}
	}
	return 0, false
}

func parseDraft(raw string) (writeDraft, error) {
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start < 0 || end <= start {
		return writeDraft{}, fmt.Errorf("research: no report object in the answer")
	}
	var draft writeDraft
	if err := json.Unmarshal([]byte(raw[start:end+1]), &draft); err != nil {
		return writeDraft{}, fmt.Errorf("research: report json: %w", err)
	}
	return draft, nil
}
