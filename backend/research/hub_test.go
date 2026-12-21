package research

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/database/store"
)

type countingBackend struct {
	*memStore
	claims atomic.Int32
}

func (b *countingBackend) Claim(ctx context.Context, worker string, lease time.Duration) (store.ResearchJob, bool, error) {
	b.claims.Add(1)
	return b.memStore.Claim(ctx, worker, lease)
}

func TestWorkerBacksOffWhenIdle(t *testing.T) {
	backing := &countingBackend{memStore: newMem()}
	eng := &Engine{Backend: backing, BudgetUSD: 0.25, Lease: time.Second}
	w := &Worker{Engine: eng, Every: 10 * time.Millisecond}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	w.Run(ctx)
	if got := backing.claims.Load(); got >= 15 {
		t.Fatalf("claims = %d over 300ms at a 10ms tick, want idle backoff to reduce polls", got)
	}
}
