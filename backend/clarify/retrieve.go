package clarify

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/search"
)

type Context struct {
	Passages  []Passage
	Warnings  []string
	Selection Selection
}

// Selection is how much of a clarification's candidate set reached the answer.
// ReportCited and ReportSupplied are the numbers a sentence about the report needs;
// Supplied and Candidates also count the search hits over the cited works.
type Selection struct {
	Scope          Scope
	Unit           SelectionUnit
	ReportCited    int
	ReportSupplied int
	Supplied       int
	Omitted        int
	Candidates     int
	UsedTokens     int
	BudgetTokens   int
}

// SelectionUnit is what one supplied passage was: a chunk's own body, or the
// parent section a search hit was expanded to.
type SelectionUnit string

const (
	// SelectionUnitChunk is a passage supplied as the chunk's own body.
	SelectionUnitChunk SelectionUnit = "chunk"
	// SelectionUnitSection is a passage supplied as an expanded parent section.
	SelectionUnitSection SelectionUnit = "section"
)

// Scope is where a clarification's passages came from.
type Scope string

const (
	// ScopeReport is a follow-up answered from a finished report's own evidence.
	ScopeReport Scope = "report"
	// ScopeCorpus is an answer from a search of the whole corpus.
	ScopeCorpus Scope = "corpus"
)

// InitialRetrieve searches the question, expands, and assembles passages.
func InitialRetrieve(ctx context.Context, r search.Retriever, question string, filters search.SearchRequest, keep int, budget reading.Budget, log *slog.Logger) (Context, error) {
	var out Context
	var order []search.Hit
	if q := strings.TrimSpace(question); q != "" {
		req := filters
		req.Query = q
		if keep > 0 {
			req.Limit = keep
		}
		resp, err := r.Search(ctx, req)
		if err != nil {
			return out, err
		}
		order = resp.Hits
		out.Warnings = append(out.Warnings, resp.Warnings...)
	}
	best := map[int64]search.Hit{}
	for _, h := range order {
		id := primaryChunk(h)
		if id == 0 {
			continue
		}
		if cur, ok := best[id]; !ok || h.Score > cur.Score {
			best[id] = h
		}
	}
	unique := make([]search.Hit, 0, len(best))
	for _, h := range best {
		unique = append(unique, h)
	}
	sort.Slice(unique, func(i, j int) bool {
		if unique[i].Score != unique[j].Score {
			return unique[i].Score > unique[j].Score
		}
		return primaryChunk(unique[i]) < primaryChunk(unique[j])
	})
	if keep > 0 && len(unique) > keep {
		unique = unique[:keep]
	}
	cands := make([]candidate, 0, len(unique))
	for _, hit := range unique {
		cands = append(cands, candidate{Hit: hit})
	}
	out.Passages, out.Selection = assembleBudgeted(ctx, r, cands, budget, log)
	out.Selection.Scope = ScopeCorpus
	return out, nil
}

// Gather builds the reading set for one clarification. A cited chunk is supplied as
// its own body, because expanding its parent section spends the whole budget on a few
// passages; a search over the cited works fills what the budget leaves.
func (e *Engine) Gather(ctx context.Context, question string, cited []report.Source, documents []int64) (Context, error) {
	var out Context
	if e.Retriever == nil {
		return out, fmt.Errorf("clarify: retriever not configured")
	}
	if len(documents) == 0 {
		return out, nil
	}
	var hits []search.Hit
	if q := strings.TrimSpace(question); q != "" {
		req := search.SearchRequest{
			Query: q, Limit: e.Keep, ProseOnly: true, DocumentIDs: documents,
			MaxPerDocument: search.MaxPerDocumentUnlimited,
		}
		resp, err := e.Retriever.Search(ctx, req)
		if err != nil {
			return out, err
		}
		hits = resp.Hits
		out.Warnings = append(out.Warnings, resp.Warnings...)
	}
	texts := e.chunkTexts(ctx, cited)
	ranked := rankCited(question, cited, texts)
	order := make([]candidate, 0, len(cited)+len(hits))
	for _, src := range ranked {
		if src.ChunkID == 0 {
			continue
		}
		order = append(order, candidate{Hit: hitOf(src), Body: texts[src.ChunkID]})
	}
	for _, hit := range hits {
		order = append(order, candidate{Hit: hit})
	}
	if e.ForceUnit == SelectionUnitSection {
		for i := range order {
			order[i].Body = ""
		}
	}
	out.Passages, out.Selection = assembleBudgeted(ctx, e.Retriever, order, e.Budget, e.Log)
	out.Selection.Scope = ScopeReport
	out.Selection.ReportCited = len(cited)
	out.Selection.ReportSupplied = citedSupplied(cited, out.Passages)
	return out, nil
}

func citedSupplied(cited []report.Source, passages []Passage) int {
	ids := make(map[int64]struct{}, len(cited))
	for _, src := range cited {
		if src.ChunkID != 0 {
			ids[src.ChunkID] = struct{}{}
		}
	}
	n := 0
	for _, p := range passages {
		if _, ok := ids[p.Unit.ChunkID]; ok {
			n++
		}
	}
	return n
}

func (e *Engine) chunkTexts(ctx context.Context, cited []report.Source) map[int64]string {
	if e.ChunkTexts == nil {
		return nil
	}
	ids := make([]int64, 0, len(cited))
	for _, src := range cited {
		if src.ChunkID != 0 {
			ids = append(ids, src.ChunkID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	texts, err := e.ChunkTexts(ctx, ids)
	if err != nil {
		e.Log.Warn("clarify_chunk_texts", slog.String("outcome", "failed"), slog.String("error", err.Error()))
		return nil
	}
	return texts
}

type candidate struct {
	Hit search.Hit
	// Body is the cited chunk's own text, empty for a hit that must be expanded.
	Body string
}

func hitOf(src report.Source) search.Hit {
	h := search.Hit{
		ChunkIDs: []int64{src.ChunkID}, DocumentID: src.DocumentID, Title: src.Title,
		Kind: contract.Kind(src.Kind), SourceName: src.SourceName, Authors: src.Authors,
		DeepLink: src.DeepLink, SourceLink: src.SourceLink, Locator: src.Locator,
		ReproducedWork: src.ReproducedWork, ReproducedAuthors: append([]string(nil), src.ReproducedAuthors...),
	}
	if src.PublishedAt != nil {
		t := *src.PublishedAt
		h.PublishedAt = &t
	}
	return h
}

func assembleBudgeted(ctx context.Context, r search.Retriever, order []candidate, budget reading.Budget, log *slog.Logger) ([]Passage, Selection) {
	var used reading.Used
	used.Budget = budget
	seenSection := make(map[string]struct{}, len(order))
	seenChunk := make(map[int64]struct{}, len(order))
	expanded := make([]ExpandedHit, 0, len(order))
	bodies := 0
	for _, cand := range order {
		hit := cand.Hit
		id := primaryChunk(hit)
		if id == 0 {
			continue
		}
		if _, dup := seenChunk[id]; dup {
			continue
		}
		seenChunk[id] = struct{}{}
		if cand.Body != "" {
			tokens, err := reading.CountTokens(cand.Body)
			if err != nil {
				continue
			}
			if !used.Take(tokens) {
				continue
			}
			expanded = append(expanded, ExpandedHit{Hit: hit, Unit: unitOf(hit, id, cand.Body, false)})
			bodies++
			continue
		}
		if budget.Tokens <= 0 {
			u, err := r.Expand(ctx, id)
			if err != nil {
				return nil, Selection{}
			}
			expanded = append(expanded, ExpandedHit{Hit: hit, Unit: u})
			continue
		}
		u, tokens, err := r.ExpandWhole(ctx, id)
		if err != nil {
			continue
		}
		windowed := false
		if allowance := budget.Allowance(); allowance > 0 && tokens > allowance {
			capped, cerr := r.Expand(ctx, id)
			if cerr != nil {
				continue
			}
			capped.Truncated = true
			if tokens, cerr = reading.CountTokens(capped.Text); cerr != nil {
				continue
			}
			u = capped
			windowed = true
		}
		if !windowed {
			if key, ok := sectionKey(u); ok {
				if _, dup := seenSection[key]; dup {
					continue
				}
				seenSection[key] = struct{}{}
			}
		}
		if !used.Take(tokens) {
			continue
		}
		expanded = append(expanded, ExpandedHit{Hit: hit, Unit: u})
	}
	sel := Selection{
		Supplied: used.Count, Omitted: used.Omitted(), Candidates: len(order),
		UsedTokens: used.Tokens, BudgetTokens: budget.Tokens,
	}
	if bodies > 0 {
		sel.Unit = SelectionUnitChunk
	} else if len(expanded) > 0 {
		sel.Unit = SelectionUnitSection
	}
	if log != nil {
		log.Info("context_budget",
			slog.Int("budget_tokens", budget.Tokens),
			slog.Int("used_tokens", used.Tokens),
			slog.Int("passages", used.Count),
			slog.Int("omitted", used.Omitted()),
			slog.Int("candidates", len(order)))
	}
	return Assemble(expanded), sel
}

func unitOf(hit search.Hit, chunkID int64, text string, truncated bool) reading.Unit {
	return reading.Unit{
		ChunkID: chunkID, Kind: hit.Kind, Title: hit.Title, Text: text,
		Locator: hit.Locator, DeepLink: hit.DeepLink, SourceLink: hit.SourceLink,
		Truncated: truncated,
	}
}

func sectionKey(u reading.Unit) (string, bool) {
	if len(u.Locator.SectionPath) == 0 {
		return "", false
	}
	return fmt.Sprintf("%d:%s", u.Locator.DocumentID,
		strings.Join(u.Locator.SectionPath, "\x00")), true
}
