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

// promptFile is the system prompt for one clarification answer.
const promptFile = "clarify_answer.prompt"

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
	Budget reading.Budget
	// OnPassages, when set, receives the passages actually supplied to the
	// answer model. It exists for evaluation: a judge asked whether an answer
	// reads its sources faithfully has to see what those sources were, and
	// reconstructing them afterwards from citation events would miss every
	// passage the answer quoted without citing. It must not block.
	OnPassages func([]Passage)
	// OnRenumber, when set, receives the passage-slot to answer-marker map after
	// citations are renumbered.
	//
	// An answer's markers are dense and in reading order, while the passages were
	// supplied under the model's own slot numbers. A reader never sees the slots, so
	// the answer is right and the slots are an internal vocabulary — but an evaluator
	// reading the answer beside the slot-numbered passages will attribute every claim
	// to the wrong source. This map is how a judge is given the numbering the answer
	// actually used. It must not block.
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
//
// The draft is verified before the first token leaves, so a reader never sees a
// marker that is later renumbered or a citation that is later dropped. What streams is
// the answer that survived the check.
func (e *Engine) Answer(ctx context.Context, question string, filters search.SearchRequest, sink Sink) error {
	_ = sink(Event{Type: EventStatus, Phase: StatusSearching})
	passages, err := InitialRetrieve(ctx, e.Retriever, question, filters, e.Keep, e.Budget, e.Log)
	if err != nil {
		return err
	}
	return e.AnswerFrom(ctx, question, passages, 0, sink)
}

// AnswerFrom answers from a reading set the caller already built, numbering the
// citations from start.
//
// A clarification passes the report's cited passages plus a search inside the cited
// works and starts where the conversation's numbering left off; the grounded evaluation
// arm passes a corpus-wide retrieval and starts at one. Both get the same generation,
// verification and event stream, so a judged score describes the product.
func (e *Engine) AnswerFrom(ctx context.Context, question string, passages []Passage, start int, sink Sink) error {
	ansText, err := e.Prompts.Text(promptFile)
	if err != nil {
		return err
	}
	ansVer, err := e.Prompts.Version(promptFile)
	if err != nil {
		return err
	}
	e.Log.Info("answer_start", slog.String("prompt_version", ansVer))

	emit := func(ev Event) error { return sink(ev) }
	if len(passages) == 0 {
		return streamNotCovered(emit)
	}
	if e.OnPassages != nil {
		e.OnPassages(passages)
	}

	resp, err := e.Chain.Generate(ctx, model.GenerateRequest{
		Role:     model.RoleChat,
		Messages: []model.Message{{Role: "system", Content: answerPrompt(ansText, question, passages)}},
		Extra:    map[string]any{"prompt_version": ansVer},
	})
	if err != nil {
		return err
	}
	if strings.TrimSpace(resp.Text) == "" {
		return fmt.Errorf("clarify: empty draft")
	}
	draft := resp.Text
	// Repair the mechanical citation-form faults first: a phrase substitution and a
	// marker move cannot change what the answer claims, and doing them here is
	// cheaper and more reliable than asking the model again.
	if repaired, fixes := RepairCitationForm(draft, passages); fixes > 0 {
		e.Log.Info("citation_mechanics_repaired", slog.Int("fixes", fixes))
		draft = repaired
	}
	ok, bad := Verify(draft, passages)
	for _, d := range bad {
		e.Log.Warn("citation_dropped", slog.String("reason", d.Reason), slog.Int("n", d.Ref.N))
	}
	// Numbers are per answer and in reading order: [1] is the first passage the
	// answer cites, and nothing is skipped. The slots the model was given are its
	// private vocabulary and frequently skip.
	verified, dense := denseCitations(draft, passages, ok)
	if e.OnRenumber != nil {
		e.OnRenumber(dense)
	}
	if start > 0 {
		// The conversation already shows citations 1..start, so this answer continues
		// from there. The whole text is shifted before it is chunked, which is why a
		// marker split across two tokens cannot arrive with a stale number.
		verified = shiftNumbers(verified, start)
	}
	if resp.ProviderFallback {
		_ = emit(Event{Type: EventWarning, Message: "provider_fallback"})
	}

	if len(ok) == 0 {
		// A factual answer with no valid citation is not an answer from evidence.
		return streamNotCovered(emit)
	}

	_ = emit(Event{Type: EventStatus, Phase: StatusWriting})
	for _, tok := range chunkTokens(verified) {
		if err := emit(Event{Type: EventToken, Text: tok}); err != nil {
			return err
		}
	}

	// The naming rule is prompt-only where it is a judgment about prose, but a
	// marker that opens a sentence is mechanical and worth counting: one answer
	// passed verification with every marker valid while opening sentences with
	// "[1]" throughout, which is the shape readers objected to.
	for _, issue := range AttributionIssues(verified) {
		e.Log.Info("attribution_issue", slog.String("reason", issue.Reason), slog.Int("n", issue.N))
	}

	byN := map[int]Passage{}
	for _, p := range passages {
		byN[p.Number] = p
	}
	seen := map[int]bool{}
	for _, v := range ok {
		// The citation event carries the dense number, and the passage it came
		// from, so the chip and the marker agree after the rewrite.
		n := dense[v.PassageN]
		if n == 0 || seen[n] {
			continue
		}
		seen[n] = true
		if start > 0 {
			// The text was shifted above, so the chip must be shifted with it.
			n += start
		}
		p := byN[v.PassageN]
		when := p.PublishedAt
		_ = emit(Event{
			Type: EventCitation, N: n, ChunkID: p.Unit.ChunkID, DocumentID: p.DocumentID,
			Title: p.Title, Kind: string(p.Kind), Source: p.Source, SourceName: p.SourceName,
			SourceURL: p.SourceURL, Summary: p.Summary, Authors: append([]string(nil), p.Authors...),
			PublishedAt: &when,
			Quote:       v.Ref.Quote, Locator: p.Locator, DeepLink: p.DeepLink, SourceLink: p.SourceLink,
		})
	}
	return emit(Event{Type: EventDone, Model: resp.Model, Provider: resp.Provider, Usage: resp.Usage})
}

// answerPrompt fills the answer template with the numbered passages and the question.
func answerPrompt(tmpl, question string, passages []Passage) string {
	body := strings.ReplaceAll(tmpl, "{{passages}}", formatPassages(passages))
	return strings.ReplaceAll(body, "{{question}}", question)
}

// formatPassages renders the numbered context the answer model reads.
//
// Each passage is labelled with what it is, not just where it sits. A retrieved corpus mixes
// primary texts with commentary, textbooks and journalism, and an unlabelled block makes them
// interchangeable: a summary of Marx and Marx read the same. The label gives the model the one
// fact it cannot recover from the text — who is speaking.
//
// A truncated passage says so, because Locator names the whole section while Text is a window
// inside it; without the marker a partial chapter reads as the author's complete argument. The
// label is for the model only: the chip and the footnote render the reader's citation from the
// same record, and the model never composes that line.
func formatPassages(ps []Passage) string {
	var b strings.Builder
	for _, p := range ps {
		fmt.Fprintf(&b, "[%d] %s\n", p.Number, p.Title)
		if label := passageLabel(p); label != "" {
			b.WriteString(label)
			b.WriteString("\n")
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
	if !p.PublishedAt.IsZero() {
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
