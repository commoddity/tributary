package rerank

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestFake(t *testing.T) {
	tests := []struct {
		name     string
		fake     Fake
		query    string
		cands    []Candidate
		timeout  time.Duration
		want     []Scored
		wantIDs  []int64
		wantErr  error
		wantCall int
	}{
		{
			name:     "scores stay in candidate order",
			fake:     Fake{Scores: map[int64]float64{7: 0.2}},
			query:    "alpha",
			cands:    []Candidate{{ChunkID: 7, Text: "alpha"}, {ChunkID: 8, Text: "beta"}},
			want:     []Scored{{ChunkID: 7, Score: 0.2}, {ChunkID: 8, Score: 0}},
			wantIDs:  []int64{7, 8},
			wantCall: 1,
		},
		{
			name:     "later higher score stays in place",
			fake:     Fake{Scores: map[int64]float64{7: 0.2, 8: 0.9}},
			query:    "beta",
			cands:    []Candidate{{ChunkID: 7, Text: "alpha"}, {ChunkID: 8, Text: "beta"}},
			want:     []Scored{{ChunkID: 7, Score: 0.2}, {ChunkID: 8, Score: 0.9}},
			wantIDs:  []int64{7, 8},
			wantCall: 1,
		},
		{
			name:     "returns the configured error",
			fake:     Fake{Err: errors.New("rerank: status 429")},
			query:    "alpha",
			cands:    []Candidate{{ChunkID: 1, Text: "alpha"}},
			wantErr:  errors.New("rerank: status 429"),
			wantCall: 1,
		},
		{
			name:     "wait stops when the context ends",
			fake:     Fake{Wait: time.Second},
			query:    "alpha",
			cands:    []Candidate{{ChunkID: 1, Text: "alpha"}},
			timeout:  20 * time.Millisecond,
			wantErr:  context.DeadlineExceeded,
			wantCall: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := tt.fake
			ctx := t.Context()
			if tt.timeout > 0 {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, tt.timeout)
				defer cancel()
			}
			got, err := f.Rerank(ctx, tt.query, tt.cands)
			if tt.wantErr != nil {
				if err == nil || err.Error() != tt.wantErr.Error() {
					t.Fatalf("Rerank error %v, want %v", err, tt.wantErr)
				}
			} else if err != nil {
				t.Fatalf("Rerank: %v", err)
			} else if len(got) != len(tt.want) {
				t.Fatalf("len %d, want %d", len(got), len(tt.want))
			} else {
				for i := range got {
					if got[i] != tt.want[i] {
						t.Fatalf("got %+v, want %+v", got, tt.want)
					}
				}
			}
			if f.Calls != tt.wantCall {
				t.Fatalf("Calls %d, want %d", f.Calls, tt.wantCall)
			}
			if f.LastQuery != tt.query {
				t.Fatalf("LastQuery %q, want %q", f.LastQuery, tt.query)
			}
			if tt.wantIDs != nil {
				if len(f.LastIDs) != len(tt.wantIDs) {
					t.Fatalf("LastIDs %v, want %v", f.LastIDs, tt.wantIDs)
				}
				for i := range tt.wantIDs {
					if f.LastIDs[i] != tt.wantIDs[i] {
						t.Fatalf("LastIDs %v, want %v", f.LastIDs, tt.wantIDs)
					}
				}
			}
		})
	}
}
