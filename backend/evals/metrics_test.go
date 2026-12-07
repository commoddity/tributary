package evals_test

import (
	"math"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// closeTo compares a metric with a hand-computed expectation. Retrieval metrics
// are ratios, so an exact float comparison would fail on rounding alone.
func closeTo(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("%s = %v, want %v", name, got, want)
	}
}

// TestRecallAt covers the cases that make recall a trap: a perfect list, an empty
// list, a k larger than what was retrieved, and a duplicate id that must not be
// counted twice.
func TestRecallAt(t *testing.T) {
	tests := []struct {
		name   string
		ranked []int64
		gold   []int64
		k      int
		want   float64
	}{
		{
			name:   "perfect",
			ranked: []int64{1, 2, 3},
			gold:   []int64{1, 2, 3},
			k:      5,
			want:   1,
		},
		{
			name:   "nothing retrieved",
			ranked: nil,
			gold:   []int64{1, 2},
			k:      5,
			want:   0,
		},
		{
			name:   "half the gold inside k",
			ranked: []int64{9, 1, 8, 2},
			gold:   []int64{1, 2, 3, 4},
			k:      5,
			want:   0.5,
		},
		{
			name:   "gold beyond k is not counted",
			ranked: []int64{9, 8, 7, 6, 5, 1},
			gold:   []int64{1},
			k:      5,
			want:   0,
		},
		{
			name:   "k larger than the result list",
			ranked: []int64{1},
			gold:   []int64{1, 2},
			k:      20,
			want:   0.5,
		},
		{
			name:   "duplicate ranked id counts once",
			ranked: []int64{1, 1, 1},
			gold:   []int64{1, 2},
			k:      20,
			want:   0.5,
		},
		{
			name:   "no gold is not a score",
			ranked: []int64{1, 2},
			gold:   nil,
			k:      10,
			want:   0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			closeTo(t, "recall", evals.RecallAt(tt.ranked, tt.gold, tt.k), tt.want)
		})
	}
}

// TestReciprocalRank covers the convention that matters: the first relevant item
// decides the score, and nothing relevant means zero rather than undefined.
func TestReciprocalRank(t *testing.T) {
	tests := []struct {
		name   string
		ranked []int64
		gold   []int64
		want   float64
	}{
		{name: "first", ranked: []int64{7, 8}, gold: []int64{7}, want: 1},
		{name: "second", ranked: []int64{8, 7}, gold: []int64{7}, want: 0.5},
		{name: "third", ranked: []int64{8, 9, 7}, gold: []int64{7}, want: 1.0 / 3.0},
		{name: "never", ranked: []int64{8, 9}, gold: []int64{7}, want: 0},
		{name: "empty", ranked: nil, gold: []int64{7}, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			closeTo(t, "mrr", evals.ReciprocalRank(tt.ranked, tt.gold), tt.want)
		})
	}
}

// TestNDCGAt10 checks graded gain with the standard log2 discount.
//
// Hand-computed case: gold {1,2}. Ranked {1,9,2}. DCG = 1/log2(2) + 1/log2(4)
// = 1 + 0.5 = 1.5. Ideal order is {1,2}: IDCG = 1/log2(2) + 1/log2(3).
// 1/log2(3) = 0.6309297535714574, so IDCG = 1.6309297535714574 and
// nDCG = 1.5 / 1.6309297535714574 = 0.9197207891481876.
func TestNDCGAt10(t *testing.T) {
	tests := []struct {
		name   string
		ranked []int64
		gold   []int64
		want   float64
	}{
		{
			name:   "ideal order",
			ranked: []int64{1, 2, 3},
			gold:   []int64{1, 2},
			want:   1,
		},
		{
			name:   "one relevant item displaced",
			ranked: []int64{1, 9, 2},
			gold:   []int64{1, 2},
			want:   1.5 / (1 + 1/math.Log2(3)),
		},
		{
			name:   "nothing relevant",
			ranked: []int64{8, 9},
			gold:   []int64{1, 2},
			want:   0,
		},
		{
			name:   "empty ranked list",
			ranked: nil,
			gold:   []int64{1},
			want:   0,
		},
		{
			name:   "no gold",
			ranked: []int64{1},
			gold:   nil,
			want:   0,
		},
		{
			name:   "only the first ten positions count",
			ranked: []int64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
			gold:   []int64{1},
			want:   0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			closeTo(t, "ndcg", evals.NDCGAt10(tt.ranked, tt.gold), tt.want)
		})
	}
}

// TestScoreQuestions checks the aggregation: only answerable questions enter
// recall, and the breakdowns partition the same set so their counts add up.
func TestScoreQuestions(t *testing.T) {
	questions := []evals.Question{
		{
			ID: "a", Kind: evals.KindTheory, Class: evals.ClassWorkInCorpus,
			ContentTypes: []string{"book"}, Gold: []evals.GoldItem{{Provider: "p", ExternalID: "d1"}},
		},
		{
			ID: "b", Kind: evals.KindLookup, Class: evals.ClassGeneral,
			ContentTypes: []string{"article"}, Gold: []evals.GoldItem{{Provider: "p", ExternalID: "d2"}},
		},
		{
			// Excluded from recall: absent work and unanswerable have no gold to find.
			ID: "c", Kind: evals.KindLookup, Class: evals.ClassWorkAbsent,
			ExpectedBehaviour: evals.BehaviourRefuse,
		},
		{
			ID: "d", Kind: evals.KindUnanswerable, Class: evals.ClassGeneral,
			Gold: []evals.GoldItem{{Provider: "p", ExternalID: "d3"}},
		},
	}
	// a is found at rank 1, b at rank 2, d is irrelevant because it is unanswerable.
	ranked := map[string][]evals.Retrieved{
		"a": {{Provider: "p", ExternalID: "d1"}},
		"b": {{Provider: "p", ExternalID: "d9"}, {Provider: "p", ExternalID: "d2"}},
		"c": {{Provider: "p", ExternalID: "d1"}},
		"d": {{Provider: "p", ExternalID: "d3"}},
	}
	score := evals.ScoreQuestions(questions, ranked)

	if score.Scored() != 2 {
		t.Fatalf("scored = %d, want 2 (the two answerable questions)", score.Scored())
	}
	closeTo(t, "recall@5", score.Recall[5], 1)
	closeTo(t, "mrr", score.MRR, (1+0.5)/2)
	if got := score.ByClass[evals.ClassWorkAbsent]; got != nil {
		t.Fatalf("a work_absent question must not appear in recall: %+v", got)
	}
	if got := score.ByClass[evals.ClassWorkInCorpus]; got == nil || got.ScoredCount != 1 {
		t.Fatalf("class breakdown = %+v", got)
	}
	if got := score.ByKind[evals.KindUnanswerable]; got != nil {
		t.Fatalf("an unanswerable question must not appear in recall: %+v", got)
	}
	if got := score.ByContentType["book"]; got == nil || got.ScoredCount != 1 {
		t.Fatalf("content-type breakdown = %+v", got)
	}
	if score.NotScored != 2 {
		t.Fatalf("not scored = %d, want 2", score.NotScored)
	}
}

// TestScoreQuestions_documentAndChunkLevel checks that chunk gold scores at chunk
// level and that document-level recall still counts a document once.
func TestScoreQuestions_documentAndChunkLevel(t *testing.T) {
	questions := []evals.Question{{
		ID: "a", Kind: evals.KindTheory, Class: evals.ClassWorkInCorpus,
		Gold: []evals.GoldItem{{Provider: "p", ExternalID: "d1", ChunkOrdinals: []int{2}}},
	}}
	// The right document, the wrong chunk: document recall is perfect, chunk
	// recall is not, which is the difference that makes a single long book fail
	// while document metrics look healthy.
	ranked := map[string][]evals.Retrieved{
		"a": {{Provider: "p", ExternalID: "d1", ChunkOrdinal: ptr(7)}},
	}
	score := evals.ScoreQuestions(questions, ranked)

	closeTo(t, "document recall@5", score.Recall[5], 1)
	if score.ChunkRecall == nil {
		t.Fatal("chunk recall was not computed although gold names a chunk")
	}
	closeTo(t, "chunk recall@5", score.ChunkRecall[5], 0)
}

func ptr[T any](v T) *T { return &v }
