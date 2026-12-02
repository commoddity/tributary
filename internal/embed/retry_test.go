package embed

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// statusServer answers attempt i with statuses[i] (and retryAfter[i] when set), then 200.
func statusServer(t *testing.T, statuses []int, retryAfter []string) (*httptest.Server, func() int) {
	t.Helper()
	var mu sync.Mutex
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req wireRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		mu.Lock()
		i := n
		n++
		mu.Unlock()
		if i < len(statuses) {
			if i < len(retryAfter) && retryAfter[i] != "" {
				w.Header().Set("Retry-After", retryAfter[i])
			}
			w.WriteHeader(statuses[i])
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": okItems(req.Input)})
	}))
	t.Cleanup(srv.Close)
	return srv, func() int {
		mu.Lock()
		defer mu.Unlock()
		return n
	}
}

// fakeSleep records each requested delay and returns at once.
type fakeSleep struct {
	mu     sync.Mutex
	delays []time.Duration
}

func (f *fakeSleep) sleep(ctx context.Context, d time.Duration) error {
	f.mu.Lock()
	f.delays = append(f.delays, d)
	f.mu.Unlock()
	return ctx.Err()
}

func TestClientRetry(t *testing.T) {
	tests := []struct {
		name         string
		statuses     []int
		retryAfter   []string
		rand         float64
		wantAttempts int
		wantErr      bool
		checkDelays  func(t *testing.T, delays []time.Duration)
	}{
		{
			name: "429 honours Retry-After without jitter", statuses: []int{429}, retryAfter: []string{"1"}, rand: 0,
			wantAttempts: 2,
			checkDelays: func(t *testing.T, d []time.Duration) {
				if !slices.Equal(d, []time.Duration{time.Second}) {
					t.Fatalf("delays = %v, want [1s]", d)
				}
			},
		},
		{
			name: "503 backs off with jitter", statuses: []int{503}, rand: 0.5,
			wantAttempts: 2,
			checkDelays: func(t *testing.T, d []time.Duration) {
				if len(d) != 1 || d[0] < 160*time.Millisecond || d[0] > 240*time.Millisecond {
					t.Fatalf("delays = %v, want one in [160ms, 240ms]", d)
				}
			},
		},
		{
			name: "non-positive Retry-After falls back to backoff", statuses: []int{429}, retryAfter: []string{"0"}, rand: 0.5,
			wantAttempts: 2,
			checkDelays: func(t *testing.T, d []time.Duration) {
				if len(d) != 1 || d[0] != 200*time.Millisecond {
					t.Fatalf("delays = %v, want [200ms]", d)
				}
			},
		},
		{
			name: "Retry-After is capped at 30s", statuses: []int{503}, retryAfter: []string{"3600"}, rand: 0.5,
			wantAttempts: 2,
			checkDelays: func(t *testing.T, d []time.Duration) {
				if !slices.Equal(d, []time.Duration{30 * time.Second}) {
					t.Fatalf("delays = %v, want [30s]", d)
				}
			},
		},
		{name: "400 is not retried", statuses: []int{400}, wantAttempts: 1, wantErr: true},
		{name: "408 is not retried", statuses: []int{408}, wantAttempts: 1, wantErr: true},
		{
			name: "500s exhaust the retries", statuses: []int{500, 500, 500, 500, 500}, rand: 0.5,
			wantAttempts: 4, wantErr: true,
			checkDelays: func(t *testing.T, d []time.Duration) {
				want := []time.Duration{200 * time.Millisecond, 400 * time.Millisecond, 800 * time.Millisecond}
				if !slices.Equal(d, want) {
					t.Fatalf("delays = %v, want %v", d, want)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, attempts := statusServer(t, tt.statuses, tt.retryAfter)
			c, logs := newTestClient(t, srv.URL+"/v1", nil)
			fs := &fakeSleep{}
			c.Sleep = fs.sleep
			c.Rand = func() float64 { return tt.rand }
			_, err := c.EmbedDocuments(t.Context(), []string{"canary input"})
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if got := attempts(); got != tt.wantAttempts {
				t.Fatalf("attempts = %d, want %d", got, tt.wantAttempts)
			}
			if tt.checkDelays != nil {
				tt.checkDelays(t, fs.delays)
			}
			line := logLine(t, logs)
			if line["retry_count"] != float64(tt.wantAttempts-1) {
				t.Fatalf("retry_count = %v, want %d", line["retry_count"], tt.wantAttempts-1)
			}
			if tt.wantErr {
				if line["outcome"] != "error" || line["error_class"] != "status" || line["status"] != float64(tt.statuses[0]) {
					t.Fatalf("failure log = %v", line)
				}
			}
			if strings.Contains(logs.String(), "canary") {
				t.Fatalf("logs leak input: %s", logs)
			}
		})
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		h    string
		want time.Duration
	}{
		{"", 0},
		{"2", 2 * time.Second},
		{"-1", -time.Second},
		{"999999999999999999", 30 * time.Second},
		{now.Add(5 * time.Second).Format(http.TimeFormat), 5 * time.Second},
		{now.Add(-5 * time.Second).Format(http.TimeFormat), -5 * time.Second},
		{"soon", 0},
	}
	for _, tt := range tests {
		if got := parseRetryAfter(tt.h, now); got != tt.want {
			t.Errorf("parseRetryAfter(%q) = %v, want %v", tt.h, got, tt.want)
		}
	}
}

func TestClientTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	t.Cleanup(srv.Close)
	c, logs := newTestClient(t, srv.URL+"/v1", func(s *Settings) { s.RequestTimeout, s.MaxRetries = 50*time.Millisecond, 0 })
	start := time.Now()
	_, err := c.EmbedDocuments(t.Context(), []string{"canary input"})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want deadline exceeded", err)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("timeout took too long")
	}
	if line := logLine(t, logs); line["error_class"] != "timeout" {
		t.Fatalf("log = %v", line)
	}
}

func TestClientCancel(t *testing.T) {
	srv, _ := statusServer(t, []int{503, 503, 503, 503}, []string{"10", "10", "10", "10"})
	c, logs := newTestClient(t, srv.URL+"/v1", nil)
	ctx, cancel := context.WithCancel(t.Context())
	time.AfterFunc(20*time.Millisecond, cancel)
	start := time.Now()
	_, err := c.EmbedDocuments(ctx, []string{"canary input"})
	if elapsed := time.Since(start); elapsed > 100*time.Millisecond {
		t.Fatalf("cancel took %v", elapsed)
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want canceled", err)
	}
	if line := logLine(t, logs); line["error_class"] != "canceled" || line["outcome"] != "error" {
		t.Fatalf("log = %v", line)
	}
}
