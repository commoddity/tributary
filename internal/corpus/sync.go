package corpus

import (
	"context"
	"fmt"
	"time"
)

// SyncOptions is a repeating import.
type SyncOptions struct {
	// Every is the interval between runs. It must be positive.
	Every time.Duration
	// Ticks replaces the real ticker so a test never sleeps. When nil a
	// time.Ticker of Every is used.
	Ticks <-chan time.Time
	// RunOnce performs one run. Called immediately, then once per tick.
	RunOnce func(ctx context.Context) error
}

// Sync runs once, then repeats on the interval until the context is cancelled.
//
// It returns nil on a clean cancellation and the last run's error otherwise, so
// a caller can exit non-zero when the final run failed. A failed run does not
// stop the loop: a transient source outage should not end a long-running sync.
func Sync(ctx context.Context, opts SyncOptions) error {
	if opts.RunOnce == nil {
		return fmt.Errorf("sync: no run function")
	}
	if opts.Every <= 0 && opts.Ticks == nil {
		return fmt.Errorf("sync: interval must be positive")
	}

	ticks := opts.Ticks
	if ticks == nil {
		ticker := time.NewTicker(opts.Every)
		defer ticker.Stop()
		ticks = ticker.C
	}

	var lastErr error
	if err := opts.RunOnce(ctx); err != nil {
		lastErr = err
	}

	for {
		select {
		case <-ctx.Done():
			// A cancelled sync is a clean stop; report only a real failure.
			return lastErr
		case <-ticks:
			if err := opts.RunOnce(ctx); err != nil {
				lastErr = err
				continue
			}
			lastErr = nil
		}
	}
}
