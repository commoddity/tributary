package search

import (
	"errors"
	"sort"

	"github.com/commoddity/tributary/internal/rerank"
)

var errRerankIndex = errors.New("search: rerank index")

// applyRerank copies the window, writes relevance scores, and sorts score desc, chunk id asc.
func applyRerank(window []Fused, scored []rerank.Scored) ([]Fused, error) {
	byID := make(map[int64]float64, len(scored))
	for _, s := range scored {
		if _, ok := byID[s.ChunkID]; ok {
			return nil, errRerankIndex
		}
		byID[s.ChunkID] = s.Score
	}
	out := make([]Fused, len(window))
	copy(out, window)
	seen := make(map[int64]struct{}, len(window))
	for i := range out {
		score, ok := byID[out[i].ChunkID]
		if !ok {
			return nil, errRerankIndex
		}
		if _, dup := seen[out[i].ChunkID]; dup {
			return nil, errRerankIndex
		}
		seen[out[i].ChunkID] = struct{}{}
		out[i].Score = score
	}
	if len(seen) != len(byID) {
		return nil, errRerankIndex
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].ChunkID < out[j].ChunkID
	})
	for i := range out {
		out[i].RankSources.Rerank = &Rank{Rank: i + 1, Score: out[i].Score}
	}
	return out, nil
}
