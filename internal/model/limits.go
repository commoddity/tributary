package model

import (
	"context"

	"golang.org/x/sync/semaphore"
	"golang.org/x/time/rate"
)

// ProviderLimiter enforces concurrency and requests-per-minute caps.
type ProviderLimiter struct {
	sem *semaphore.Weighted
	rpm *rate.Limiter
}

// NewProviderLimiter returns nil when both limits are zero.
func NewProviderLimiter(concurrency, rpm int) *ProviderLimiter {
	if concurrency <= 0 && rpm <= 0 {
		return nil
	}
	var pl ProviderLimiter
	if concurrency > 0 {
		pl.sem = semaphore.NewWeighted(int64(concurrency))
	}
	if rpm > 0 {
		pl.rpm = rate.NewLimiter(rate.Limit(rpm)/60.0, rpm)
	}
	return &pl
}

// Acquire waits for capacity.
func (l *ProviderLimiter) Acquire(ctx context.Context) error {
	if l == nil {
		return nil
	}
	if l.rpm != nil {
		if err := l.rpm.Wait(ctx); err != nil {
			return err
		}
	}
	if l.sem != nil {
		return l.sem.Acquire(ctx, 1)
	}
	return nil
}

// Release frees one concurrency slot.
func (l *ProviderLimiter) Release() {
	if l != nil && l.sem != nil {
		l.sem.Release(1)
	}
}
