package search

import (
	"testing"

	"github.com/commoddity/tributary/internal/rerank"
)

func TestApplyRerank(t *testing.T) {
	bm25 := &Rank{Rank: 1, Score: 3}
	window := []Fused{
		{ChunkID: 2, Score: 0.5},
		{ChunkID: 1, Score: 0.9, RankSources: RankSources{BM25: bm25}},
		{ChunkID: 3, Score: 0.1},
	}
	tests := []struct {
		name       string
		window     []Fused
		scored     []rerank.Scored
		wantIDs    []int64
		wantScores []float64
		wantErr    string
	}{
		{
			name:       "tie breaks by chunk id",
			window:     window,
			scored:     []rerank.Scored{{ChunkID: 2, Score: 0.4}, {ChunkID: 1, Score: 0.4}, {ChunkID: 3, Score: 0.2}},
			wantIDs:    []int64{1, 2, 3},
			wantScores: []float64{0.4, 0.4, 0.2},
		},
		{
			name:       "higher score moves first",
			window:     window,
			scored:     []rerank.Scored{{ChunkID: 1, Score: 0.1}, {ChunkID: 2, Score: 0.2}, {ChunkID: 3, Score: 0.9}},
			wantIDs:    []int64{3, 2, 1},
			wantScores: []float64{0.9, 0.2, 0.1},
		},
		{
			name:    "missing id",
			window:  window,
			scored:  []rerank.Scored{{ChunkID: 1, Score: 0.4}, {ChunkID: 2, Score: 0.4}},
			wantErr: "search: rerank index",
		},
		{
			name:    "duplicate scored id",
			window:  window,
			scored:  []rerank.Scored{{ChunkID: 1, Score: 0.4}, {ChunkID: 2, Score: 0.3}, {ChunkID: 3, Score: 0.2}, {ChunkID: 1, Score: 0.1}},
			wantErr: "search: rerank index",
		},
		{
			name:    "scored id outside the window",
			window:  window,
			scored:  []rerank.Scored{{ChunkID: 1, Score: 0.4}, {ChunkID: 2, Score: 0.3}, {ChunkID: 3, Score: 0.2}, {ChunkID: 9, Score: 0.1}},
			wantErr: "search: rerank index",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := append([]Fused(nil), tt.window...)
			got, err := applyRerank(tt.window, tt.scored)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("applyRerank error %v, want %s", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("applyRerank: %v", err)
			}
			if len(got) != len(tt.wantIDs) {
				t.Fatalf("len %d, want %d", len(got), len(tt.wantIDs))
			}
			for i := range got {
				if got[i].ChunkID != tt.wantIDs[i] || got[i].Score != tt.wantScores[i] {
					t.Fatalf("got id %d score %v, want id %d score %v", got[i].ChunkID, got[i].Score, tt.wantIDs[i], tt.wantScores[i])
				}
				if got[i].RankSources.Rerank == nil || got[i].RankSources.Rerank.Rank != i+1 || got[i].RankSources.Rerank.Score != tt.wantScores[i] {
					t.Fatalf("rank %+v, want rank %d score %v", got[i].RankSources.Rerank, i+1, tt.wantScores[i])
				}
			}
			if tt.name == "tie breaks by chunk id" && got[0].RankSources.BM25 != bm25 {
				t.Fatal("BM25 pointer changed")
			}
			if before[0].ChunkID != tt.window[0].ChunkID || before[0].Score != tt.window[0].Score {
				t.Fatal("window was mutated")
			}
		})
	}
}
