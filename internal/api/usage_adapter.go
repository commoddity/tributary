package api

import (
	"context"

	"github.com/commoddity/tributary/internal/usage"
)

// UsageAdapter adapts *usage.Limiter to ChatLimiter. It exists because Reserve
// returns a concrete handle, and Go interfaces are not covariant in results.
type UsageAdapter struct{ Limiter *usage.Limiter }

// Reserve admits a request or returns the refusal.
func (a UsageAdapter) Reserve(ctx context.Context, in usage.ReserveInput) (UsageHandle, error) {
	if a.Limiter == nil {
		return nil, usage.ErrUnavailable
	}
	h, err := a.Limiter.Reserve(ctx, in)
	if err != nil {
		return nil, err
	}
	return h, nil
}
