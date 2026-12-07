package chat

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"unicode"

	"github.com/commoddity/tributary/backend/model"
	internprompts "github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
)

// Engine runs the quick-chat pipeline.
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
	return &Engine{Retriever: r, Chain: chain, Log: log.With(slog.String("component", "chat")), Keep: keep}
}

// Answer runs understand → retrieve → generate → verify → stream events.
func (e *Engine) Answer(ctx context.Context, question string, filters search.SearchRequest, sink Sink) error {
	underText, err := e.Prompts.Text("chat_understand.prompt")
	if err != nil {
		return err
	}
	ansText, err := e.Prompts.Text("chat_answer.prompt")
	if err != nil {
		return err
	}
	ansVer, err := e.Prompts.Version("chat_answer.prompt")
	if err != nil {
		return err
	}
	uVer, _ := e.Prompts.Version("chat_understand.prompt")
	e.Log.Info("answer_start", slog.String("prompt_version", ansVer))

	emit := func(ev Event) error { return sink(ev) }
	_ = emit(Event{Type: EventStatus, Phase: StatusSearching})

	under := Understand(ctx, e.Chain, underText, question, uVer, e.Log)
	req := MergeFilters(filters, under.Filters)

	passages, err := InitialRetrieve(ctx, e.Retriever, question, under.Rewrites, req, e.Keep, e.Budget, e.Log)
	if err != nil {
		return err
	}
	// A model-authored filter is an optimisation, and an over-selective one turns
	// a good question into "the corpus does not cover this". When a filtered
	// search finds nothing, retry once unfiltered: the corpus is then allowed to
	// answer, and the reader gets an answer instead of a false abstention.
	if len(passages) == 0 && hasModelFilters(filters, req) {
		e.Log.Info("filter_retry_unfiltered")
		passages, err = InitialRetrieve(ctx, e.Retriever, question, under.Rewrites, filters, e.Keep, e.Budget, e.Log)
		if err != nil {
			return err
		}
	}
	if len(passages) == 0 {
		return streamNotCovered(ctx, emit, e.Chain)
	}
	if e.OnPassages != nil {
		e.OnPassages(passages)
	}

	draft, finalProv, warnFallback, err := e.generateDraft(ctx, ansText, ansVer, question, passages, req, emit)
	if err != nil {
		return err
	}
	// Repair the mechanical citation-form faults before anything is streamed or
	// verified: a phrase substitution and a marker move cannot change what the
	// answer claims, and doing them here is cheaper and more reliable than asking
	// the model again. Provenance the model omitted is reported, never invented.
	if repaired, fixes := RepairCitationForm(draft, passages); fixes > 0 {
		e.Log.Info("citation_mechanics_repaired", slog.Int("fixes", fixes))
		draft = repaired
	}
	// Verify before streaming, then renumber, then stream.
	//
	// Verification used to run after the tokens had already gone out, which was
	// fine while the numbers were the passage slots the model was given. A dense
	// renumbering has to happen before the first token leaves, or the reader sees
	// one number and the citation list ends up with another.
	ok, bad := Verify(draft, passages)
	for _, d := range bad {
		e.Log.Warn("citation_dropped", slog.String("reason", d.Reason), slog.Int("n", d.Ref.N))
	}
	// Numbers are per answer and in reading order: [1] is the first passage the
	// answer cites, and nothing is skipped, so a reader following the markers
	// meets them in sequence. The passage slots the model was given are its
	// private vocabulary and frequently skip.
	draft, dense := denseCitations(draft, passages, ok)
	if e.OnRenumber != nil {
		e.OnRenumber(dense)
	}

	if warnFallback {
		_ = emit(Event{Type: EventWarning, Message: "provider_fallback"})
	}

	_ = emit(Event{Type: EventStatus, Phase: StatusWriting})
	for _, tok := range chunkTokens(draft) {
		if err := emit(Event{Type: EventToken, Text: tok}); err != nil {
			return err
		}
	}

	// The naming rule is prompt-only where it is a judgment about prose, but a
	// marker that opens a sentence is mechanical and worth counting: one answer
	// passed verification with every marker valid while opening sentences with
	// "[1]" throughout, which is the shape readers objected to.
	for _, issue := range AttributionIssues(draft) {
		e.Log.Info("attribution_issue", slog.String("reason", issue.Reason), slog.Int("n", issue.N))
	}
	if len(ok) == 0 && !isAbstention(draft) {
		for _, tok := range chunkTokens(NotCoveredAnswer) {
			_ = emit(Event{Type: EventToken, Text: tok})
		}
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
	return emit(Event{Type: EventDone, Model: finalProv.model, Provider: finalProv.provider, Usage: finalProv.usage})
}

type providerUsage struct {
	provider, model string
	usage           model.Usage
}

func (e *Engine) generateDraft(ctx context.Context, tmpl, version, question string, passages []Passage, filters search.SearchRequest, emit func(Event) error) (string, providerUsage, bool, error) {
	body := strings.ReplaceAll(tmpl, "{{passages}}", formatPassages(passages))
	body = strings.ReplaceAll(body, "{{question}}", question)
	msgs := []model.Message{{Role: "system", Content: body}}
	budget := ToolBudget{Max: defaultMaxToolCalls}
	var first providerUsage
	var firstHop string
	var chainFallback bool
	for step := 0; step < 1+budget.Max; step++ {
		resp, err := e.Chain.Generate(ctx, model.GenerateRequest{
			Role:     model.RoleChat,
			Messages: msgs,
			Tools:    []string{model.ToolSearch, model.ToolExpand},
			Extra:    map[string]any{"prompt_version": version},
		})
		if err != nil {
			return "", providerUsage{}, false, err
		}
		if resp.ProviderFallback {
			chainFallback = true
		}
		if step == 0 {
			firstHop = resp.Provider
			first = providerUsage{provider: resp.Provider, model: resp.Model, usage: resp.Usage}
		} else {
			first.usage.InputTokens += resp.Usage.InputTokens
			first.usage.OutputTokens += resp.Usage.OutputTokens
			first.provider = resp.Provider
			first.model = resp.Model
		}
		if len(resp.ToolCalls) == 0 {
			if strings.TrimSpace(resp.Text) == "" {
				return "", providerUsage{}, false, fmt.Errorf("empty draft")
			}
			warn := chainFallback || (firstHop != "" && resp.Provider != firstHop)
			return resp.Text, first, warn, nil
		}
		msgs = append(msgs, model.Message{Role: "assistant", Content: resp.Text})
		for _, tc := range resp.ToolCalls {
			if !budget.Allowed() {
				continue
			}
			phase := StatusSearching
			if tc.Name == model.ToolExpand {
				phase = StatusReading
			}
			_ = emit(Event{Type: EventStatus, Phase: phase})
			out, err := RunTool(ctx, e.Retriever, tc.Name, tc.Arguments, filters, e.Keep)
			if err != nil {
				return "", providerUsage{}, false, err
			}
			budget.Mark()
			msgs = append(msgs, model.Message{Role: "tool", Content: out})
		}
	}
	return "", providerUsage{}, false, fmt.Errorf("tool loop exceeded")
}

// formatPassages renders the numbered context the answer model reads.
//
// Each passage is labelled with what it is, not just where it sits. A retrieved
// corpus mixes primary texts with commentary, textbooks and journalism, and an
// unlabelled block makes them interchangeable: a summary of Marx and Marx read
// the same, and a work quoting Marx can be mistaken for Marx himself. The label
// gives the model the one fact it cannot recover from the text — who is
// speaking — so attribution is a reading of the block rather than a guess from
// prose style.
//
// A truncated passage says so, because Locator names the whole section while
// Text is a window inside it. Without the marker a model reasonably treats a
// partial chapter as the author's complete argument on the point.
//
// The label is for reading. The bibliographic form the reader sees — author,
// title, section, kind — is rendered from this same record by the chip and the
// footnote. The model cites the passage number and does not compose that line.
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

func isAbstention(s string) bool {
	lower := strings.ToLower(s)
	// Recognise both the code-side sentence and the phrasings a model uses when
	// it declines: the check guards the "replace an uncited factual answer"
	// branch, so recognising more forms is safer than fewer.
	for _, marker := range []string{
		"does not cover",
		"no passage in the indexed sources supports",
		"does not establish an answer",
		"the corpus does not answer",
	} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return strings.Contains(s, NotCoveredAnswer)
}

// hasModelFilters reports whether the model contributed a filter the caller did
// not ask for. Only then is an unfiltered retry a different query worth making.
func hasModelFilters(caller, merged search.SearchRequest) bool {
	return len(merged.Kinds) != len(caller.Kinds) ||
		len(merged.Topics) != len(caller.Topics) ||
		len(merged.Sources) != len(caller.Sources) ||
		len(merged.DocumentIDs) != len(caller.DocumentIDs) ||
		merged.Language != caller.Language ||
		merged.Provider != caller.Provider ||
		merged.PublishedAfter != caller.PublishedAfter ||
		merged.PublishedBefore != caller.PublishedBefore
}

func streamNotCovered(_ context.Context, emit func(Event) error, _ *model.Chain) error {
	_ = emit(Event{Type: EventStatus, Phase: StatusWriting})
	for _, tok := range chunkTokens(NotCoveredAnswer) {
		_ = emit(Event{Type: EventToken, Text: tok})
	}
	return emit(Event{Type: EventDone, Usage: model.Usage{}})
}
