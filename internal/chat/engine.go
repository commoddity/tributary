package chat

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"unicode"

	"github.com/commoddity/tributary/internal/model"
	internprompts "github.com/commoddity/tributary/internal/prompts"
	"github.com/commoddity/tributary/internal/search"
)

// Engine runs the quick-chat pipeline.
type Engine struct {
	Retriever search.Retriever
	Chain     *model.Chain
	Prompts   internprompts.Loader
	Log       *slog.Logger
	Keep      int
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

	passages, err := InitialRetrieve(ctx, e.Retriever, question, under.Rewrites, req, e.Keep)
	if err != nil {
		return err
	}
	if len(passages) == 0 {
		return streamNotCovered(ctx, emit, e.Chain)
	}

	draft, finalProv, warnFallback, err := e.generateDraft(ctx, ansText, ansVer, question, passages, req, emit)
	if err != nil {
		return err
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

	ok, bad := Verify(draft, passages)
	for _, d := range bad {
		e.Log.Warn("citation_dropped", slog.String("reason", d.Reason), slog.Int("n", d.Ref.N))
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
		if seen[v.PassageN] {
			continue
		}
		seen[v.PassageN] = true
		p := byN[v.PassageN]
		when := p.PublishedAt
		_ = emit(Event{
			Type: EventCitation, N: v.PassageN, ChunkID: p.Unit.ChunkID, DocumentID: p.DocumentID,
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

func formatPassages(ps []Passage) string {
	var b strings.Builder
	for _, p := range ps {
		fmt.Fprintf(&b, "[%d] %s\n%s\n\n", p.Number, p.Title, p.Text)
	}
	return b.String()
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
	return strings.Contains(lower, "does not cover") || strings.Contains(lower, NotCoveredAnswer)
}

func streamNotCovered(_ context.Context, emit func(Event) error, _ *model.Chain) error {
	_ = emit(Event{Type: EventStatus, Phase: StatusWriting})
	for _, tok := range chunkTokens(NotCoveredAnswer) {
		_ = emit(Event{Type: EventToken, Text: tok})
	}
	return emit(Event{Type: EventDone, Usage: model.Usage{}})
}
