package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/commoddity/tributary/internal/model"
	"github.com/commoddity/tributary/internal/search"
)

const defaultMaxToolCalls = 4

type mergedHit struct {
	hit search.Hit
}

// InitialRetrieve searches the question and rewrites, expands, and assembles passages.
func InitialRetrieve(ctx context.Context, r search.Retriever, question string, rewrites []string, filters search.SearchRequest, keep int) ([]Passage, error) {
	queries := append([]string{question}, rewrites...)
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
	expanded := make([]ExpandedHit, 0, len(order))
	for _, mh := range order {
		id := primaryChunk(mh.hit)
		u, err := r.Expand(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("expand %d: %w", id, err)
		}
		expanded = append(expanded, ExpandedHit{Hit: mh.hit, Unit: u})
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
