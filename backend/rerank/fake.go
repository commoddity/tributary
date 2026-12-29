package rerank

import (
	"context"
	"time"
)

var _ Reranker = (*Fake)(nil)

// Fake is an in-memory reranker for tests.
type Fake struct {
	Scores    map[int64]float64
	Err       error
	Wait      time.Duration
	Calls     int
	LastQuery string
	LastIDs   []int64
}

// Rerank records the call, waits, and returns scores in candidate order.
func (f *Fake) Rerank(ctx context.Context, query string, candidates []Candidate) ([]Scored, error) {
	f.Calls++
	f.LastQuery = query
	f.LastIDs = make([]int64, len(candidates))
	for i, c := range candidates {
		f.LastIDs[i] = c.ChunkID
	}
	if f.Wait > 0 {
		timer := time.NewTimer(f.Wait)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
	if f.Err != nil {
		return nil, f.Err
	}
	out := make([]Scored, len(candidates))
	for i, c := range candidates {
		out[i] = Scored{ChunkID: c.ChunkID, Score: f.Scores[c.ChunkID]}
	}
	return out, nil
}
