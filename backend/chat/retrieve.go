package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strings"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
)

const defaultMaxToolCalls = 4

type mergedHit struct {
	hit search.Hit
}

// InitialRetrieve searches the question and rewrites, expands, and assembles passages.
//
// Expansion is budgeted. Hits are handled in rank order and each one's whole
// parent section is taken when it fits the remaining allowance, so the number of
// passages follows from their length rather than from a fixed count. The
// per-passage cap applies only to a section too large for the entire budget.
func InitialRetrieve(ctx context.Context, r search.Retriever, question string, rewrites []string, filters search.SearchRequest, keep int, budget reading.Budget, log *slog.Logger) ([]Passage, error) {
	// Rewrites lead and the original question follows, so fusion prefers a document
	// matching the content over one matching the phrasing. Measured: the question's
	// connective vocabulary ranked a gold document at 21 while its keywords ranked it
	// at 1.
	queries := rewriteSearchQueries(question, rewrites)
	best := map[int64]mergedHit{}
	for _, q := range queries {
		q = searchQuery(q)
		if q == "" {
			continue
		}
		req := filters
		req.Query = q
		if keep > 0 {
			req.Limit = keep
		}
		resp, err := r.Search(ctx, req)
		if err != nil {
			return nil, err
		}
		for _, h := range resp.Hits {
			id := primaryChunk(h)
			if id == 0 {
				continue
			}
			if cur, ok := best[id]; !ok || h.Score > cur.hit.Score {
				best[id] = mergedHit{hit: h}
			}
		}
	}
	order := make([]mergedHit, 0, len(best))
	for _, v := range best {
		order = append(order, v)
	}
	sort.Slice(order, func(i, j int) bool {
		if order[i].hit.Score != order[j].hit.Score {
			return order[i].hit.Score > order[j].hit.Score
		}
		return primaryChunk(order[i].hit) < primaryChunk(order[j].hit)
	})
	if keep > 0 && len(order) > keep {
		order = order[:keep]
	}
	// Without a budget every hit is expanded through the capped path, which is
	// the old behaviour and what a test without a budget expects.
	var used reading.Used
	used.Budget = budget
	// A section supplied once is the whole of that section. Two hits inside one
	// section would otherwise expand to identical text: the model then reads one
	// work twice, cites it as two sources ("[2], duplicated as [3]"), and the
	// second copy costs the budget twice over. Adjacent ordinals already merge in
	// search; a wide budget exposes the rest.
	seenSection := make(map[string]struct{}, len(order))
	expanded := make([]ExpandedHit, 0, len(order))
	for _, mh := range order {
		id := primaryChunk(mh.hit)
		if budget.Tokens <= 0 {
			u, err := r.Expand(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("expand %d: %w", id, err)
			}
			expanded = append(expanded, ExpandedHit{Hit: mh.hit, Unit: u})
			continue
		}
		u, tokens, err := r.ExpandWhole(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("expand %d: %w", id, err)
		}
		// A section larger than the entire allowance can never be included
		// whole, whatever else is dropped. Only then is a window used, and it is
		// marked truncated so the reader knows the section was clipped.
		windowed := false
		if allowance := budget.Allowance(); allowance > 0 && tokens > allowance {
			capped, cerr := r.Expand(ctx, id)
			if cerr != nil {
				return nil, fmt.Errorf("expand %d: %w", id, cerr)
			}
			capped.Truncated = true
			if tokens, cerr = reading.CountTokens(capped.Text); cerr != nil {
				return nil, fmt.Errorf("count %d: %w", id, cerr)
			}
			u = capped
			windowed = true
		}
		// A window is specific to its chunk, so only a whole section is
		// deduplicated: two windows of one section show different text.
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
		expanded = append(expanded, ExpandedHit{Hit: mh.hit, Unit: u})
	}
	if log != nil {
		log.Info("context_budget",
			slog.Int("budget_tokens", budget.Tokens),
			slog.Int("used_tokens", used.Tokens),
			slog.Int("passages", used.Count),
			slog.Int("omitted", used.Omitted()),
			slog.Int("candidates", len(order)))
	}
	return Assemble(expanded), nil
}

// ToolBudget limits answer-phase tool calls.
type ToolBudget struct {
	Max  int
	Used int
}

// Allowed reports whether another tool call may run.
func (b *ToolBudget) Allowed() bool {
	return b.Used < b.Max
}

// Mark records one tool call.
func (b *ToolBudget) Mark() { b.Used++ }

// RunTool executes search or expand for the answer-phase tool loop.
func RunTool(ctx context.Context, r search.Retriever, name, args string, filters search.SearchRequest, keep int) (string, error) {
	switch name {
	case model.ToolSearch:
		var in struct {
			Query string `json:"query"`
		}
		if err := json.Unmarshal([]byte(args), &in); err != nil {
			return "", err
		}
		req := filters
		req.Query = in.Query
		if keep > 0 {
			req.Limit = keep
		}
		resp, err := r.Search(ctx, req)
		if err != nil {
			return "", err
		}
		out, err := json.Marshal(resp.Hits)
		return string(out), err
	case model.ToolExpand:
		var in struct {
			ChunkID int64 `json:"chunk_id"`
		}
		if err := json.Unmarshal([]byte(args), &in); err != nil {
			return "", err
		}
		u, err := r.Expand(ctx, in.ChunkID)
		if err != nil {
			return "", err
		}
		out, err := json.Marshal(u)
		return string(out), err
	default:
		return "", fmt.Errorf("unknown tool %q", name)
	}
}

func searchQuery(q string) string {
	return strings.TrimSpace(q)
}

// sectionKey identifies the section a unit covers, so two hits in one section
// become one passage. Ok is false when the unit carries no section path, because
// then there is no way to tell whether two hits belong to one section and
// collapsing them would drop a distinct source.
func sectionKey(u reading.Unit) (string, bool) {
	if len(u.Locator.SectionPath) == 0 {
		return "", false
	}
	return fmt.Sprintf("%d:%s", u.Locator.DocumentID,
		strings.Join(u.Locator.SectionPath, "\x00")), true
}
