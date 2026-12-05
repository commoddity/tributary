package search

import (
	"sort"
	"time"

	"github.com/commoddity/tributary/internal/contract"
	"github.com/commoddity/tributary/internal/reading"
)

// Hit is one diversified result. Adjacent chunks of one document are one hit.
type Hit struct {
	ChunkIDs   []int64
	DocumentID int64
	Score      float64
	Ordinal    int
	Provider   string
	Source     string
	// SourceName is the publication's display name ("Hood Communist"), never the
	// provider slug. A citation shows this; the slug identifies a filter value.
	SourceName string
	SourceURL  string
	// Summary is the document's own abstract, shown in a citation popover.
	Summary      string
	SectionPath  []string
	StartChar    *int
	EndChar      *int
	StartMS      *int64
	EndMS        *int64
	Title        string
	Kind         contract.Kind
	Authors      []string
	PublishedAt  time.Time
	CanonicalURL string
	Passage      string
	Locator      reading.Locator
	DeepLink     string
	Citation     string
	SourceLink   string
	RankSources  RankSources
	Warnings     []string
}

// Diversify caps chunks per document and source, then merges adjacent ordinals.
//
// A maxPerDocument of zero or less means no per-document cap. That exists for a
// question about one named work: the cap is what stops a broad query being
// filled by one article's near-duplicates, and it is the wrong tool when the
// reader asked about that article.
func Diversify(fused []Fused, keep, maxPerDocument, maxPerSource int) []Hit {
	kept := make([]Fused, 0, keep)
	docs := make(map[int64]int, keep)
	sources := make(map[string]int, keep)
	for _, f := range fused {
		if len(kept) >= keep {
			break
		}
		key := f.Provider + "\x00" + f.Source
		if maxPerDocument > 0 && docs[f.DocumentID] >= maxPerDocument {
			continue
		}
		if maxPerSource > 0 && sources[key] >= maxPerSource {
			continue
		}
		docs[f.DocumentID]++
		sources[key]++
		kept = append(kept, f)
	}
	slots := make([]*Hit, len(kept))
	byDoc := make(map[int64][]int)
	docOrder := make([]int64, 0)
	for i, f := range kept {
		if _, ok := byDoc[f.DocumentID]; !ok {
			docOrder = append(docOrder, f.DocumentID)
		}
		byDoc[f.DocumentID] = append(byDoc[f.DocumentID], i)
	}
	for _, docID := range docOrder {
		idxs := append([]int(nil), byDoc[docID]...)
		sort.Slice(idxs, func(a, b int) bool {
			return kept[idxs[a]].Ordinal < kept[idxs[b]].Ordinal
		})
		run := []int{idxs[0]}
		for _, i := range idxs[1:] {
			prev := kept[run[len(run)-1]].Ordinal
			if kept[i].Ordinal == prev+1 {
				run = append(run, i)
				continue
			}
			place(slots, kept, run)
			run = []int{i}
		}
		place(slots, kept, run)
	}
	out := make([]Hit, 0, len(kept))
	for _, slot := range slots {
		if slot != nil {
			out = append(out, *slot)
		}
	}
	return out
}

func place(slots []*Hit, kept []Fused, run []int) {
	best := run[0]
	for _, i := range run[1:] {
		if kept[i].Score > kept[best].Score || (kept[i].Score == kept[best].Score && kept[i].ChunkID < kept[best].ChunkID) {
			best = i
		}
	}
	hit := mergeRun(kept, run, best)
	slots[best] = &hit
}

func mergeRun(kept []Fused, run []int, best int) Hit {
	base := kept[best]
	ids := make([]int64, len(run))
	for i, idx := range run {
		ids[i] = kept[idx].ChunkID
	}
	low := kept[run[0]]
	return Hit{
		ChunkIDs:    ids,
		DocumentID:  base.DocumentID,
		Score:       base.Score,
		Ordinal:     base.Ordinal,
		Provider:    base.Provider,
		Source:      base.Source,
		SectionPath: append([]string(nil), low.SectionPath...),
		StartChar:   minInt(run, kept, func(f Fused) *int { return f.StartChar }),
		EndChar:     maxInt(run, kept, func(f Fused) *int { return f.EndChar }),
		StartMS:     minInt64(run, kept, func(f Fused) *int64 { return f.StartMS }),
		EndMS:       maxInt64(run, kept, func(f Fused) *int64 { return f.EndMS }),
		RankSources: RankSources{
			BM25: base.RankSources.BM25, Vector: base.RankSources.Vector, Rerank: base.RankSources.Rerank,
		},
		Warnings: []string{},
	}
}

func minInt(run []int, kept []Fused, pick func(Fused) *int) *int {
	var m *int
	for _, i := range run {
		v := pick(kept[i])
		if v == nil {
			continue
		}
		if m == nil || *v < *m {
			c := *v
			m = &c
		}
	}
	return m
}

func maxInt(run []int, kept []Fused, pick func(Fused) *int) *int {
	var m *int
	for _, i := range run {
		v := pick(kept[i])
		if v == nil {
			continue
		}
		if m == nil || *v > *m {
			c := *v
			m = &c
		}
	}
	return m
}

func minInt64(run []int, kept []Fused, pick func(Fused) *int64) *int64 {
	var m *int64
	for _, i := range run {
		v := pick(kept[i])
		if v == nil {
			continue
		}
		if m == nil || *v < *m {
			c := *v
			m = &c
		}
	}
	return m
}

func maxInt64(run []int, kept []Fused, pick func(Fused) *int64) *int64 {
	var m *int64
	for _, i := range run {
		v := pick(kept[i])
		if v == nil {
			continue
		}
		if m == nil || *v > *m {
			c := *v
			m = &c
		}
	}
	return m
}
