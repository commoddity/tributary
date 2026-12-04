package corpus

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// RetryPolicy bounds in-run retries for transient failures.
//
// Retrying in-process keeps a single blip from costing a whole sync window. It
// is safe because every write is an idempotent upsert keyed by
// (provider, external_id), so a repeated batch cannot duplicate a document.
//
// A retry never turns a permanent failure into a success: 401, 403, 400 and
// other client errors stop immediately, because retrying them only burns the
// budget and delays the real error.
type RetryPolicy struct {
	// MaxAttempts includes the first try, so 5 means four retries.
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
	// Sleep is injectable so tests do not wait. Nil means a real timer that
	// also honours context cancellation.
	Sleep func(ctx context.Context, d time.Duration) error
}

const (
	defaultMaxAttempts  = 5
	defaultBaseDelay    = 500 * time.Millisecond
	defaultMaxDelay     = 30 * time.Second
	defaultRetryTimeout = 60 * time.Second
)

func (p RetryPolicy) normalized() RetryPolicy {
	if p.MaxAttempts <= 0 {
		p.MaxAttempts = defaultMaxAttempts
	}
	if p.BaseDelay <= 0 {
		p.BaseDelay = defaultBaseDelay
	}
	if p.MaxDelay <= 0 {
		p.MaxDelay = defaultMaxDelay
	}
	if p.Sleep == nil {
		p.Sleep = sleepContext
	}
	return p
}

// delay is how long to wait before attempt n+1. A Retry-After header wins when
// the server sent one, because guessing shorter than the server asked makes the
// retry pointless; it is still capped so a hostile value cannot stall a run.
func (p RetryPolicy) delay(attempt int, resp *http.Response) time.Duration {
	if d, ok := retryAfter(resp); ok {
		if d > p.MaxDelay {
			return p.MaxDelay
		}
		return d
	}
	d := p.BaseDelay
	for i := 1; i < attempt; i++ {
		d *= 2
		if d >= p.MaxDelay {
			return p.MaxDelay
		}
	}
	return d
}

// retryAfter reads Retry-After as either delta-seconds or an HTTP date.
func retryAfter(resp *http.Response) (time.Duration, bool) {
	if resp == nil {
		return 0, false
	}
	raw := strings.TrimSpace(resp.Header.Get("Retry-After"))
	if raw == "" {
		return 0, false
	}
	if secs, err := strconv.Atoi(raw); err == nil {
		if secs < 0 {
			return 0, false
		}
		return time.Duration(secs) * time.Second, true
	}
	if t, err := http.ParseTime(raw); err == nil {
		if d := time.Until(t); d > 0 {
			return d, true
		}
		return 0, true
	}
	return 0, false
}

// transient reports whether a status is worth retrying.
func transient(status int) bool {
	return status == http.StatusTooManyRequests || status >= 500
}

// sleepContext waits for d, or returns early when ctx is cancelled.
func sleepContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// retryingDo sends a request built by build until it returns a status accept
// approves, the policy runs out of attempts, or a non-transient status arrives.
//
// The response is returned with its body unread, so the caller parses it. A
// retried response is drained and closed here, never leaked.
func retryingDo(ctx context.Context, client *http.Client, policy RetryPolicy, build func() (*http.Request, error), accept func(int) bool) (*http.Response, error) {
	policy = policy.normalized()
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}

	var lastErr error
	for attempt := 1; attempt <= policy.MaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		req, err := build()
		if err != nil {
			// A malformed request will not become valid on a retry.
			return nil, err
		}
		resp, err := client.Do(req)
		if err != nil {
			// Transport error: retryable unless the caller cancelled.
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			lastErr = err
			if attempt == policy.MaxAttempts {
				break
			}
			if werr := policy.Sleep(ctx, policy.delay(attempt, nil)); werr != nil {
				return nil, werr
			}
			continue
		}
		if accept(resp.StatusCode) {
			return resp, nil
		}
		if !transient(resp.StatusCode) {
			return resp, nil
		}
		wait := policy.delay(attempt, resp)
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		_ = resp.Body.Close()
		lastErr = fmt.Errorf("status %d", resp.StatusCode)
		if attempt == policy.MaxAttempts {
			break
		}
		if werr := policy.Sleep(ctx, wait); werr != nil {
			return nil, werr
		}
	}
	return nil, fmt.Errorf("%w (after %d attempts)", lastErr, policy.MaxAttempts)
}
