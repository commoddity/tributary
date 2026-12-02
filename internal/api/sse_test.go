package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSSE_framingAndHeartbeat(t *testing.T) {
	tests := []struct {
		name     string
		interval time.Duration
	}{
		{name: "event framing", interval: time.Hour},
		{name: "heartbeat", interval: 30 * time.Millisecond},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := startSSE(w, r); err != nil {
					t.Fatal(err)
				}
				w.WriteHeader(http.StatusOK)
				sw, err := newSSEWriter(w, tt.interval)
				if err != nil {
					t.Fatal(err)
				}
				defer sw.close()
				_ = sw.WriteEvent("status", map[string]string{"phase": "searching"})
				if tt.interval < time.Second {
					select {
					case <-sw.heartbeat:
					case <-time.After(2 * tt.interval):
						t.Fatal("heartbeat timeout")
					}
				}
			})
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
			body := rec.Body.String()
			if !strings.Contains(body, "event: status\n") || !strings.Contains(body, `"phase":"searching"`) {
				t.Fatalf("body=%q", body)
			}
			if tt.interval < time.Second && !strings.Contains(body, ": heartbeat\n\n") {
				t.Fatalf("missing heartbeat: %q", body)
			}
		})
	}
}
