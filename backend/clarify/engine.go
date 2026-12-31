package clarify

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"unicode"

	"github.com/commoddity/tributary/backend/model"
	internprompts "github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
)

// PromptFile is the clarification answer prompt. Exported so the debug bundle
// lists the prompt a clarify turn ran, not just the research prompts.
const PromptFile = "clarify_answer.prompt"

// Engine answers one question from a supplied set of passages.
type Engine struct {
	Retriever search.Retriever
	Chain     *model.Chain
	Prompts   internprompts.Loader
	Log       *slog.Logger
	Keep      int
	// Budget bounds the total passage text in one answer. A zero Tokens value
	// leaves the per-passage cap in force, which is what tests that do not care
	// about budgeting get.
	Budget     reading.Budget
	ForceUnit  SelectionUnit
	ChunkTexts func(ctx context.Context, ids []int64) (map[int64]string, error)
	OnPassages func([]Passage)
	OnRenumber func(map[int]int)
}

// NewEngine returns an engine with defaults applied.
func NewEngine(r search.Retriever, chain *model.Chain, log *slog.Logger, keep int) *Engine {
	if keep <= 0 {
		keep = 12
	}
	if log == nil {
		log = slog.Default()
	}
	return &Engine{Retriever: r, Chain: chain, Log: log.With(slog.String("component", "clarify")), Keep: keep}
}

// Answer runs retrieve → generate → verify → stream.
func (e *Engine) Answer(ctx context.Context, question string, filters search.SearchRequest, sink Sink) error {
	_ = sink(Event{Type: EventStatus, Phase: StatusSearching})
	gathered, err := InitialRetrieve(ctx, e.Retriever, question, filters, e.Keep, e.Budget, e.Log)
	if err != nil {
		return err
	}
	return e.AnswerFrom(ctx, question, gathered, 0, sink)
}

// AnswerFrom answers from a set someone else selected. in is the passages and what the
// selection was, and the prompt states the selection, so an absence in a reduced set is
// not read as a finding about the report. start is the numbering offset, for a turn
// that continues a conversation.
func (e *Engine) AnswerFrom(ctx context.Context, question string, in Context, start int, sink Sink) error {
	ansText, err := e.Prompts.Text(PromptFile)
	if err != nil {
		return err
	}
	ansVer, err := e.Prompts.Version(PromptFile)
	if err != nil {
		return err
	}
	e.Log.Info("answer_start", slog.String("prompt_version", ansVer))

	passages := in.Passages
	emit := func(ev Event) error { return sink(ev) }
	if len(passages) == 0 {
		return streamNotCovered(emit)
	}
	if e.OnPassages != nil {
		e.OnPassages(passages)
	}

	resp, err := e.Chain.Generate(ctx, model.GenerateRequest{
		Role:       model.RoleChat,
		Messages:   []model.Message{{Role: "system", Content: answerPrompt(ansText, question, in)}},
		Extra:      map[string]any{"prompt_version": ansVer},
		AllowShort: true,
	})
	if err != nil {
		return err
	}
	if strings.TrimSpace(resp.Text) == "" {
		return fmt.Errorf("clarify: the model returned no text (finish reason %q); raise the output budget", resp.FinishReason)
	}
	draft := resp.Text
	if repaired, fixes := RepairCitationForm(draft, passages); fixes > 0 {
		e.Log.Info("citation_mechanics_repaired", slog.Int("fixes", fixes))
		draft = repaired
	}
	ok, bad := Verify(draft, passages)
	for _, d := range bad {
		e.Log.Warn("citation_dropped", slog.String("reason", d.Reason), slog.Int("n", d.Ref.N))
	}
	verified, dense := denseCitations(draft, passages, ok)
	if e.OnRenumber != nil {
		e.OnRenumber(dense)
	}
	if start > 0 {
		verified = shiftNumbers(verified, start)
	}
	if resp.ProviderFallback {
		_ = emit(Event{Type: EventWarning, Message: "provider_fallback"})
	}

	if len(ok) == 0 {
		return streamNotCovered(emit)
	}

	_ = emit(Event{Type: EventStatus, Phase: StatusWriting})
	for _, tok := range chunkTokens(verified) {
		if err := emit(Event{Type: EventToken, Text: tok}); err != nil {
			return err
		}
	}

	for _, issue := range AttributionIssues(verified) {
		e.Log.Info("attribution_issue", slog.String("reason", issue.Reason), slog.Int("n", issue.N))
	}

	byN := map[int]Passage{}
	for _, p := range passages {
		byN[p.Number] = p
	}
	claimText := verified
	seen := map[int]bool{}
	for _, v := range ok {
		n := dense[v.PassageN]
		if n == 0 || seen[n] {
			continue
		}
		seen[n] = true
		if start > 0 {
			n += start
		}
		p := byN[v.PassageN]
		_ = emit(Event{
			Type: EventCitation, N: n, ChunkID: p.Unit.ChunkID, DocumentID: p.DocumentID,
			Title: p.Title, Kind: string(p.Kind), Source: p.Source, SourceName: p.SourceName,
			SourceURL: p.SourceURL, Summary: p.Summary, Authors: append([]string(nil), p.Authors...),
			PublishedAt: p.PublishedAt, DatePrecision: string(p.DatePrecision),
			Quote: v.Ref.Quote, Locator: p.Locator, DeepLink: p.DeepLink, SourceLink: p.SourceLink,
			ReproducedWork: p.ReproducedWork, ReproducedAuthors: append([]string(nil), p.ReproducedAuthors...),
			Claim: ClaimFor(claimText, n),
		})
	}
	return emit(Event{Type: EventDone, Model: resp.Model, Provider: resp.Provider, Usage: resp.Usage})
}

// answerPrompt fills the answer template with the numbered passages and the question.
func answerPrompt(tmpl, question string, in Context) string {
	body := strings.ReplaceAll(tmpl, "{{passages}}", formatPassages(in.Passages))
	body = strings.ReplaceAll(body, "{{selection}}", selectionSentence(in.Selection))
	return strings.ReplaceAll(body, "{{question}}", question)
}

func selectionSentence(sel Selection) string {
	switch {
	case sel.Scope == ScopeReport && sel.ReportCited > 0 && sel.ReportSupplied < sel.ReportCited:
		return fmt.Sprintf("These are %d of the report's %d cited passages; the rest were left "+
			"out for length, so an absence here is not evidence about what the report says.",
			sel.ReportSupplied, sel.ReportCited)
	case sel.Scope == ScopeReport && sel.ReportCited > 0:
		return fmt.Sprintf("This is every one of the report's %d cited passages.", sel.ReportCited)
	case sel.Scope == ScopeCorpus:
		return fmt.Sprintf("These are the %d passages a search of the corpus returned for this question.",
			sel.Supplied)
	case sel.ReportCited > 0:
		return fmt.Sprintf("These are %d of the report's %d cited passages.", sel.ReportSupplied, sel.ReportCited)
	default:
		return fmt.Sprintf("These are the %d passages supplied for this question.", sel.Supplied)
	}
}

// formatPassages renders the numbered context the answer model reads.
func formatPassages(ps []Passage) string {
	var b strings.Builder
	firstByDoc := make(map[int64]int, len(ps))
	siblings := make(map[int]int, len(ps))
	for _, p := range ps {
		if p.DocumentID != 0 {
			if first, ok := firstByDoc[p.DocumentID]; ok {
				siblings[p.Number] = first
			} else {
				firstByDoc[p.DocumentID] = p.Number
			}
		}
	}
	for _, p := range ps {
		fmt.Fprintf(&b, "[%d] %s\n", p.Number, p.Title)
		if label := passageLabel(p); label != "" {
			b.WriteString(label)
			b.WriteString("\n")
		}
		if first, ok := siblings[p.Number]; ok && first != p.Number {
			fmt.Fprintf(&b, "Same document as [%d], a different passage: cite this id only for what this passage says.\n", first)
		}
		b.WriteString(p.Text)
		b.WriteString("\n\n")
	}
	return b.String()
}

// passageLabel is the one-line provenance for a passage: author, kind, date and
// section, plus a truncation note. Empty parts are omitted rather than rendered
// as placeholders, so a document without authors still reads cleanly.
func passageLabel(p Passage) string {
	var parts []string
	if len(p.Authors) > 0 {
		parts = append(parts, strings.Join(p.Authors, ", "))
	}
	if p.Kind != "" {
		parts = append(parts, string(p.Kind))
	}
	if p.SourceName != "" {
		parts = append(parts, p.SourceName)
	}
	if p.PublishedAt != nil && !p.PublishedAt.IsZero() {
		parts = append(parts, p.PublishedAt.UTC().Format("2006-01-02"))
	}
	if len(p.Locator.SectionPath) > 0 {
		parts = append(parts, strings.Join(p.Locator.SectionPath, " > "))
	}
	if len(parts) == 0 {
		return ""
	}
	label := strings.Join(parts, " · ")
	if p.Truncated {
		label += " · extract from a longer section, not the whole of it"
	}
	return label
}

// shiftNumbers moves every citation marker in verified prose by start, so an answer
// that continues a conversation does not restart at [1].
func shiftNumbers(text string, start int) string {
	if start <= 0 {
		return text
	}
	return bareMarkerPattern.ReplaceAllStringFunc(text, func(match string) string {
		n, err := strconv.Atoi(match[1 : len(match)-1])
		if err != nil {
			return match
		}
		return "[" + strconv.Itoa(n+start) + "]"
	})
}

func chunkTokens(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	var cur strings.Builder
	for _, r := range s {
		cur.WriteRune(r)
		if unicode.IsSpace(r) {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func streamNotCovered(emit func(Event) error) error {
	_ = emit(Event{Type: EventStatus, Phase: StatusWriting})
	for _, tok := range chunkTokens(NotCoveredAnswer) {
		_ = emit(Event{Type: EventToken, Text: tok})
	}
	return emit(Event{Type: EventDone, Usage: model.Usage{}})
}
