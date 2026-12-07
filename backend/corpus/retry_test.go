package corpus

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// noSleep records requested delays instead of waiting, so retry tests are fast
// and can assert the backoff the policy chose.
func noSleep() (RetryPolicy, *[]time.Duration) {
	var waits []time.Duration
	return RetryPolicy{
		MaxAttempts: 4,
		BaseDelay:   10 * time.Millisecond,
		MaxDelay:    time.Second,
		Sleep: func(_ context.Context, d time.Duration) error {
			waits = append(waits, d)
			return nil
		},
	}, &waits
}

func TestRetryAfterSeconds(t *testing.T) {
	resp := &http.Response{Header: http.Header{"Retry-After": []string{"7"}}}
	got, ok := retryAfter(resp)
	if !ok || got != 7*time.Second {
		t.Fatalf("retryAfter = %v %v, want 7s", got, ok)
	}
}

func TestRetryAfterRejectsGarbage(t *testing.T) {
	for _, raw := range []string{"", "soon", "-3"} {
		resp := &http.Response{Header: http.Header{"Retry-After": []string{raw}}}
		if _, ok := retryAfter(resp); ok {
			t.Fatalf("retryAfter(%q) should be unusable", raw)
		}
	}
}

// A Retry-After header wins over the exponential default, but is capped so a
// hostile value cannot stall a run.
func TestRetryDelayHonoursHeaderAndCap(t *testing.T) {
	p := RetryPolicy{BaseDelay: time.Second, MaxDelay: 20 * time.Second}.normalized()
	resp := &http.Response{Header: http.Header{"Retry-After": []string{"5"}}}
	if got := p.delay(1, resp); got != 5*time.Second {
		t.Fatalf("delay = %v, want 5s", got)
	}
	huge := &http.Response{Header: http.Header{"Retry-After": []string{"86400"}}}
	if got := p.delay(1, huge); got != p.MaxDelay {
		t.Fatalf("delay = %v, want the cap %v", got, p.MaxDelay)
	}
}

func TestRetryDelayBacksOffExponentially(t *testing.T) {
	p := RetryPolicy{BaseDelay: 100 * time.Millisecond, MaxDelay: time.Second}.normalized()
	want := []time.Duration{100 * time.Millisecond, 200 * time.Millisecond, 400 * time.Millisecond, 800 * time.Millisecond, time.Second}
	for i, w := range want {
		if got := p.delay(i+1, nil); got != w {
			t.Fatalf("delay after attempt %d = %v, want %v", i+1, got, w)
		}
	}
}

// The point of retrying: one transient blip must not fail the run.
func TestRetryingDoRecoversFromTransient(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = fmt.Fprint(w, `ok`)
	}))
	defer srv.Close()

	policy, waits := noSleep()
	resp, err := retryingDo(context.Background(), srv.Client(), policy,
		func() (*http.Request, error) {
			return http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL, nil)
		},
		func(status int) bool { return status == http.StatusOK })
	if err != nil {
		t.Fatalf("retryingDo: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if calls.Load() != 3 {
		t.Fatalf("calls = %d, want 3", calls.Load())
	}
	if len(*waits) != 2 {
		t.Fatalf("waits = %v, want two", *waits)
	}
}

// A permanent failure must stop immediately: retrying a 401 only burns budget.
func TestRetryingDoDoesNotRetryClientErrors(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	policy, waits := noSleep()
	resp, err := retryingDo(context.Background(), srv.Client(), policy,
		func() (*http.Request, error) {
			return http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL, nil)
		},
		func(status int) bool { return status == http.StatusOK })
	if err != nil {
		t.Fatalf("retryingDo: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if calls.Load() != 1 {
		t.Fatalf("calls = %d, want 1", calls.Load())
	}
	if len(*waits) != 0 {
		t.Fatalf("waits = %v, want none", *waits)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 returned to the caller", resp.StatusCode)
	}
}

func TestRetryingDoGivesUpAfterMaxAttempts(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	policy, _ := noSleep()
	_, err := retryingDo(context.Background(), srv.Client(), policy,
		func() (*http.Request, error) {
			return http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL, nil)
		},
		func(status int) bool { return status == http.StatusOK })
	if err == nil {
		t.Fatal("want an error after the attempt budget")
	}
	if calls.Load() != 4 {
		t.Fatalf("calls = %d, want 4", calls.Load())
	}
}

func TestRetryingDoStopsOnCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	policy := RetryPolicy{
		MaxAttempts: 5,
		BaseDelay:   time.Millisecond,
		Sleep: func(context.Context, time.Duration) error {
			cancel()
			return context.Canceled
		},
	}
	if _, err := retryingDo(ctx, srv.Client(), policy,
		func() (*http.Request, error) {
			return http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)
		},
		func(status int) bool { return status == http.StatusOK }); err == nil {
		t.Fatal("want a cancellation error")
	}
}
