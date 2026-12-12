// Retrieval metrics. Everything in this file is pure: it takes ranked ids and
// gold ids and returns numbers. That is deliberate, because a metric that reads
// from a live system cannot be table-tested against a hand-computed value, and a
// metric nobody can check by hand is a number with no authority.
package evals

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

// Cutoffs are the recall depths the report shows. Recall@20 needs a retrieval
// request wider than the default keep, or it measures the diversity cap instead
// of retrieval.
var Cutoffs = []int{5, 10, 20}

// Retrieved is one item a search returned, in rank order.
//
// A document can be identified without a chunk ordinal; a chunk always belongs to
// a document, so chunk-level scoring needs both.
type Retrieved struct {
	// DocumentID is the retriever's identifier. It is kept because a hit outside
	// the gold set has no external id to name it by, and dropping such a hit from
	// the ranked list would move every relevant item up a rank.
	DocumentID int64  `json:"document_id,omitempty"`
	Provider   string `json:"provider"`
	ExternalID string `json:"external_id,omitempty"`
	// Title and Kind name the document a rank picked, which is what makes a failing
	// run diagnosable rather than merely disappointing.
	Title        string `json:"title,omitempty"`
	Kind         string `json:"kind,omitempty"`
	ChunkOrdinal *int   `json:"chunk_ordinal,omitempty"`
}

// RecallAt is the share of gold documents that appear in the first k results.
//
// Duplicate ids are counted once: a search that returns the same document twice
// has found it once, and counting the repeat would inflate the score. A question
// with no gold has nothing to recall, so it scores zero rather than dividing by
// zero.
func RecallAt(ranked, gold []int64, k int) float64 {
	if len(gold) == 0 || k <= 0 {
		return 0
	}
	want := make(map[int64]struct{}, len(gold))
	for _, g := range gold {
		want[g] = struct{}{}
	}
	found := make(map[int64]struct{}, len(want))
	limit := k
	if limit > len(ranked) {
		limit = len(ranked)
	}
	for _, id := range ranked[:limit] {
		if _, ok := want[id]; ok {
			found[id] = struct{}{}
		}
	}
	return float64(len(found)) / float64(len(want))
}

// ReciprocalRank is 1 divided by the rank of the first relevant item, or zero if
// none is relevant. It rewards finding one right answer early, which is what a
// reader experiences when the first citation is the right one.
func ReciprocalRank(ranked, gold []int64) float64 {
	if len(gold) == 0 {
		return 0
	}
	want := make(map[int64]struct{}, len(gold))
	for _, g := range gold {
		want[g] = struct{}{}
	}
	for i, id := range ranked {
		if _, ok := want[id]; ok {
			return 1 / float64(i+1)
		}
	}
	return 0
}

// NDCGAt10 is normalised discounted cumulative gain over the first ten results.
//
// Gain is binary (an item is gold or it is not) and the discount is 1/log2(rank+1),
// the standard form. The ideal order puts every gold item first, so a run that
// retrieves everything but ranks it badly scores below one.
func NDCGAt10(ranked, gold []int64) float64 {
	const k = 10
	if len(gold) == 0 {
		return 0
	}
	want := make(map[int64]struct{}, len(gold))
	for _, g := range gold {
		want[g] = struct{}{}
	}
	dcg := 0.0
	seen := make(map[int64]struct{}, len(want))
	limit := k
	if limit > len(ranked) {
		limit = len(ranked)
	}
	for i, id := range ranked[:limit] {
		if _, ok := want[id]; !ok {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		dcg += 1 / math.Log2(float64(i)+2)
	}
	idcg := 0.0
	ideal := k
	if ideal > len(want) {
		ideal = len(want)
	}
	for i := 0; i < ideal; i++ {
		idcg += 1 / math.Log2(float64(i)+2)
	}
	if idcg == 0 {
		return 0
	}
	return dcg / idcg
}

// Scores is one aggregation's result. The breakdowns hold the same questions,
// partitioned three ways, so a reader can see which slice a change helped.
type Scores struct {
	// ScoredCount is how many answerable questions contributed to the metrics.
	ScoredCount int `json:"scored"`
	// NotScored is how many were excluded because they have nothing to find.
	NotScored int `json:"not_scored"`
	// Recall is keyed by cutoff depth.
	Recall        map[int]float64    `json:"recall"`
	NDCG          float64            `json:"ndcg_at_10"`
	MRR           float64            `json:"mrr"`
	ChunkRecall   map[int]float64    `json:"chunk_recall,omitempty"`
	ByClass       map[Class]*Scores  `json:"by_class,omitempty"`
	ByKind        map[Kind]*Scores   `json:"by_kind,omitempty"`
	ByContentType map[string]*Scores `json:"by_content_type,omitempty"`
}

// Scored returns how many questions the metrics were computed over.
func (s *Scores) Scored() int {
	if s == nil {
		return 0
	}
	return s.ScoredCount
}

// acc accumulates one partition of the question set so the final Scores averages
// rather than taking the last question's value.
type acc struct {
	recall map[int]float64
	ndcg   float64
	mrr    float64
	n      int
}

// ScoreQuestions computes document-level metrics for every answerable question
// and the breakdowns a change can be read against.
//
// ranked is keyed by question id. A question missing from it scored nothing,
// which is how a run reports a question the cap prevented.
func ScoreQuestions(questions []Question, ranked map[string][]Retrieved) *Scores {
	out := &Scores{
		Recall:        make(map[int]float64, len(Cutoffs)),
		ByClass:       make(map[Class]*Scores),
		ByKind:        make(map[Kind]*Scores),
		ByContentType: make(map[string]*Scores),
	}
	// Accumulators, so each breakdown averages rather than replacing.
	total := acc{recall: make(map[int]float64, len(Cutoffs))}
	byClass := make(map[Class]*acc)
	byKind := make(map[Kind]*acc)
	byType := make(map[string]*acc)
	chunkTotal := acc{recall: make(map[int]float64, len(Cutoffs))}
	chunkCount := 0

	for _, q := range questions {
		if !q.Answerable() || len(q.Gold) == 0 {
			out.NotScored++
			continue
		}
		items, ok := ranked[q.ID]
		if !ok {
			out.NotScored++
			continue
		}
		goldIDs, goldChunks := goldIDsOf(q.Gold)
		rankedIDs := documentIDs(items)
		out.ScoredCount++
		recall := make(map[int]float64, len(Cutoffs))
		for _, k := range Cutoffs {
			recall[k] = RecallAt(rankedIDs, goldIDs, k)
			total.recall[k] += recall[k]
			accumulate(byClass, q.Class, func(a *acc) { a.recall[k] += recall[k] })
			accumulate(byKind, q.Kind, func(a *acc) { a.recall[k] += recall[k] })
			for _, ct := range q.ContentTypes {
				accumulate(byType, ct, func(a *acc) { a.recall[k] += recall[k] })
			}
		}
		ndcg := NDCGAt10(rankedIDs, goldIDs)
		rr := ReciprocalRank(rankedIDs, goldIDs)
		total.ndcg += ndcg
		total.mrr += rr
		total.n++
		for _, t := range []Class{q.Class} {
			accumulate(byClass, t, func(a *acc) { a.ndcg += ndcg; a.mrr += rr; a.n++ })
		}
		accumulate(byKind, q.Kind, func(a *acc) { a.ndcg += ndcg; a.mrr += rr; a.n++ })
		for _, ct := range q.ContentTypes {
			accumulate(byType, ct, func(a *acc) { a.ndcg += ndcg; a.mrr += rr; a.n++ })
		}
		if len(goldChunks) > 0 {
			chunkIDs := chunkKeys(items)
			chunkCount++
			for _, k := range Cutoffs {
				chunkTotal.recall[k] += RecallAt(chunkIDs, goldChunks, k)
			}
		}
	}

	finish := func(a *acc) *Scores {
		if a.n == 0 && countsAsEmpty(a) {
			return nil
		}
		s := &Scores{
			ScoredCount: a.n,
			Recall:      make(map[int]float64, len(Cutoffs)),
			NDCG:        a.ndcg / float64(max(a.n, 1)),
			MRR:         a.mrr / float64(max(a.n, 1)),
		}
		for _, k := range Cutoffs {
			s.Recall[k] = a.recall[k] / float64(max(a.n, 1))
		}
		return s
	}

	for _, k := range Cutoffs {
		out.Recall[k] = total.recall[k] / float64(max(total.n, 1))
	}
	out.NDCG = total.ndcg / float64(max(total.n, 1))
	out.MRR = total.mrr / float64(max(total.n, 1))
	if chunkCount > 0 {
		out.ChunkRecall = make(map[int]float64, len(Cutoffs))
		for _, k := range Cutoffs {
			out.ChunkRecall[k] = chunkTotal.recall[k] / float64(chunkCount)
		}
	}
	for c, a := range byClass {
		if s := finish(a); s != nil {
			out.ByClass[c] = s
		}
	}
	for kind, a := range byKind {
		if s := finish(a); s != nil {
			out.ByKind[kind] = s
		}
	}
	for ct, a := range byType {
		if s := finish(a); s != nil {
			out.ByContentType[ct] = s
		}
	}
	return out
}

// countsAsEmpty reports whether an accumulator never saw a question, so the
// breakdown map omits it rather than showing a zero nobody measured.
func countsAsEmpty(a *acc) bool {
	for _, v := range a.recall {
		if v != 0 {
			return false
		}
	}
	return a.ndcg == 0 && a.mrr == 0
}

func accumulate[T comparable](m map[T]*acc, key T, fn func(*acc)) {
	a, ok := m[key]
	if !ok {
		a = &acc{recall: make(map[int]float64, len(Cutoffs))}
		m[key] = a
	}
	fn(a)
}

// goldIDsOf splits gold items into document ids and chunk keys. A chunk key is
// stable across a database reset because it is built from the provider, the
// external id and the chunk's ordinal inside the document, never a database id.
func goldIDsOf(gold []GoldItem) (docs []int64, chunks []int64) {
	// The pure metrics work in integers so they stay hashable; the caller maps
	// (provider, external_id) and (provider, external_id, ordinal) into these
	// keys before scoring. See KeyDocument and KeyChunk.
	for _, g := range gold {
		docs = append(docs, KeyDocument(g.Provider, g.ExternalID))
		for _, ord := range g.ChunkOrdinals {
			chunks = append(chunks, KeyChunk(g.Provider, g.ExternalID, ord))
		}
	}
	return docs, chunks
}

func documentIDs(items []Retrieved) []int64 {
	seen := make(map[int64]struct{}, len(items))
	out := make([]int64, 0, len(items))
	for _, it := range items {
		k := it.documentKey()
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, k)
	}
	return out
}

func chunkKeys(items []Retrieved) []int64 {
	seen := make(map[int64]struct{}, len(items))
	out := make([]int64, 0, len(items))
	for _, it := range items {
		if it.ChunkOrdinal == nil {
			continue
		}
		k := it.documentKey() ^ hash64(itoa(*it.ChunkOrdinal))
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, k)
	}
	return out
}

// documentKey is the comparable key for a retrieved item.
//
// Gold always names a provider and external id, so a named item is keyed that
// way. A hit outside the gold set has no external id, and keying it by the empty
// string would make every such hit the same item: the ranked list would collapse
// and every relevant item would appear to rank higher than it did.
func (it Retrieved) documentKey() int64 {
	if strings.TrimSpace(it.ExternalID) != "" {
		return KeyDocument(it.Provider, it.ExternalID)
	}
	return hash64("document-id\x00" + itoa64(it.DocumentID))
}

// KeyDocument is a stable integer for one document.
//
// Metrics need a hashable comparable key, and building it from the provider and
// external id keeps a report reproducible after a database reset, which a
// generated id would not.
func KeyDocument(provider, externalID string) int64 {
	return hash64(provider + "\x00" + externalID)
}

// KeyChunk is a stable integer for one chunk inside a document, keyed by its
// ordinal so it survives a re-ingest that reassigns database ids.
func KeyChunk(provider, externalID string, ordinal int) int64 {
	return hash64(provider + "\x00" + externalID + "\x00" + itoa(ordinal))
}

func hash64(s string) int64 {
	// FNV-1a, 64 bit. Not cryptographic: this only has to be stable and spread
	// across a few thousand ids.
	const (
		offset = 14_695_981_039_346_656_037
		prime  = 1_099_511_628_211
	)
	h := uint64(offset)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= prime
	}
	return int64(h)
}

func itoa(v int) string { return strconv.Itoa(v) }

func itoa64(v int64) string { return strconv.FormatInt(v, 10) }

// SortedClassKeys returns the classes present in a breakdown in report order, so
// a rendered report never depends on map iteration.
func SortedClassKeys(m map[Class]*Scores) []Class {
	out := make([]Class, 0, len(m))
	for c := range m {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// SortedKindKeys returns the kinds present in a breakdown in report order.
func SortedKindKeys(m map[Kind]*Scores) []Kind {
	out := make([]Kind, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// SortedTypeKeys returns the content types present in a breakdown, sorted.
func SortedTypeKeys(m map[string]*Scores) []string {
	out := make([]string, 0, len(m))
	for t := range m {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}
