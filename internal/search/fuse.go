package search

import (
	"fmt"
	"sort"
)

// Candidate is one BM25 or vector hit in rank order.
type Candidate struct {
	ChunkID     int64
	DocumentID  int64
	Score       float64
	Ordinal     int
	Provider    string
	Source      string
	SectionPath []string
	StartChar   *int
	EndChar     *int
	StartMS     *int64
	EndMS       *int64
}

// Rank is one list's rank and raw score for a chunk.
type Rank struct {
	Rank  int
	Score float64
}

// RankSources records which lists produced a chunk.
type RankSources struct {
	BM25   *Rank
	Vector *Rank
	Rerank *Rank
}

// Fused is one chunk after reciprocal rank fusion.
type Fused struct {
	ChunkID     int64
	DocumentID  int64
	Score       float64
	Ordinal     int
	Provider    string
	Source      string
	SectionPath []string
	StartChar   *int
	EndChar     *int
	StartMS     *int64
	EndMS       *int64
	RankSources RankSources
}

// Fuse scores chunks by reciprocal rank. Input order is rank order.
// k < 1 is an error. The result is sorted by score descending, chunk id ascending.
func Fuse(k int, bm25, vector []Candidate) ([]Fused, error) {
	if k < 1 {
		return nil, fmt.Errorf("search: rrf k must be positive")
	}
	byID := make(map[int64]*Fused, len(bm25)+len(vector))
	order := make([]int64, 0, len(bm25)+len(vector))
	add := func(list []Candidate, bm25List bool) {
		for i, c := range list {
			rank := i + 1
			f, ok := byID[c.ChunkID]
			if !ok {
				copied := fusedFrom(c)
				f = &copied
				byID[c.ChunkID] = f
				order = append(order, c.ChunkID)
			}
			f.Score += 1 / float64(k+rank)
			src := &Rank{Rank: rank, Score: c.Score}
			if bm25List {
				f.RankSources.BM25 = src
			} else {
				f.RankSources.Vector = src
			}
		}
	}
	add(bm25, true)
	add(vector, false)
	out := make([]Fused, 0, len(order))
	for _, id := range order {
		out = append(out, *byID[id])
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].ChunkID < out[j].ChunkID
	})
	return out, nil
}

func fusedFrom(c Candidate) Fused {
	return Fused{
		ChunkID: c.ChunkID, DocumentID: c.DocumentID, Ordinal: c.Ordinal,
		Provider: c.Provider, Source: c.Source,
		SectionPath: append([]string(nil), c.SectionPath...),
		StartChar:   cloneInt(c.StartChar),
		EndChar:     cloneInt(c.EndChar),
		StartMS:     cloneInt64(c.StartMS),
		EndMS:       cloneInt64(c.EndMS),
	}
}

func cloneInt(p *int) *int {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneInt64(p *int64) *int64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
