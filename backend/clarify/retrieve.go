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
// Without it a bundle cannot tell four passages of fifty-seven from fifty-seven,
// and an absence in the answer reads as a finding.
type Selection struct {
	Supplied     int
	Omitted      int
	Candidates   int
	UsedTokens   int
	BudgetTokens int
}

// InitialRetrieve searches the question, expands, and assembles passages.
func InitialRetrieve(ctx context.Context, r search.Retriever, question string, filters search.SearchRequest, keep int, budget reading.Budget, log *slog.Logger) ([]Passage, error) {
	var order []search.Hit
	if q := strings.TrimSpace(question); q != "" {
		req := filters
		req.Query = q
		if keep > 0 {
			req.Limit = keep
		}
		resp, err := r.Search(ctx, req)
		if err != nil {
			return nil, err
		}
		order = resp.Hits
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
	passages, _ := AssembleBudgeted(ctx, r, unique, budget, log)
	return passages, nil
}

// Gather builds the reading set for one clarification.
func Gather(ctx context.Context, r search.Retriever, question string, cited []report.Source, documents []int64, keep int, budget reading.Budget, log *slog.Logger) (Context, error) {
	var out Context
	if r == nil {
		return out, fmt.Errorf("clarify: retriever not configured")
	}
	if len(documents) == 0 {
		return out, nil
	}
	var hits []search.Hit
	if q := strings.TrimSpace(question); q != "" {
		req := search.SearchRequest{
			Query: q, Limit: keep, ProseOnly: true, DocumentIDs: documents,
			MaxPerDocument: search.MaxPerDocumentUnlimited,
		}
		resp, err := r.Search(ctx, req)
		if err != nil {
			return out, err
		}
		hits = resp.Hits
		out.Warnings = append(out.Warnings, resp.Warnings...)
	}
	order := make([]search.Hit, 0, len(cited)+len(hits))
	for _, src := range cited {
		if src.ChunkID == 0 {
			continue
		}
		order = append(order, hitOf(src))
	}
	order = append(order, hits...)
	out.Passages, out.Selection = AssembleBudgeted(ctx, r, order, budget, log)
	return out, nil
}

// hitOf turns a report source into the hit shape assembly reads provenance from.
func hitOf(src report.Source) search.Hit {
	h := search.Hit{
		ChunkIDs: []int64{src.ChunkID}, DocumentID: src.DocumentID, Title: src.Title,
		Kind: contract.Kind(src.Kind), SourceName: src.SourceName, Authors: src.Authors,
		DeepLink: src.DeepLink, SourceLink: src.SourceLink, Locator: src.Locator,
	}
	if src.PublishedAt != nil {
		h.PublishedAt = *src.PublishedAt
	}
	return h
}

func AssembleBudgeted(ctx context.Context, r search.Retriever, order []search.Hit, budget reading.Budget, log *slog.Logger) ([]Passage, Selection) {
	var used reading.Used
	used.Budget = budget
	seenSection := make(map[string]struct{}, len(order))
	seenChunk := make(map[int64]struct{}, len(order))
	expanded := make([]ExpandedHit, 0, len(order))
	for _, hit := range order {
		id := primaryChunk(hit)
		if id == 0 {
			continue
		}
		if _, dup := seenChunk[id]; dup {
			continue
		}
		seenChunk[id] = struct{}{}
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

func sectionKey(u reading.Unit) (string, bool) {
	if len(u.Locator.SectionPath) == 0 {
		return "", false
	}
	return fmt.Sprintf("%d:%s", u.Locator.DocumentID,
		strings.Join(u.Locator.SectionPath, "\x00")), true
}
