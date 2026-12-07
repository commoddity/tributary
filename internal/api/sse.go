package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const defaultHeartbeat = 15 * time.Second

// statePollInterval is how often the research events stream re-reads the job so
// a state change reaches the client even when no step-level event fires.
const statePollInterval = 2 * time.Second

type sseWriter struct {
	w         http.ResponseWriter
	rc        *http.ResponseController
	interval  time.Duration
	stop      chan struct{}
	heartbeat chan struct{}
}

func newSSEWriter(w http.ResponseWriter, interval time.Duration) (*sseWriter, error) {
	if interval <= 0 {
		interval = defaultHeartbeat
	}
	// A ResponseController, not a Flusher type assertion. The access-log
	// middleware wraps the writer, and a wrapper that embeds ResponseWriter
	// does not carry Flush, so the assertion failed and the stream silently
	// buffered until the handler returned — which looked like a job with no
	// progress at all. The controller unwraps to the real writer.
	rc := http.NewResponseController(w)
	sw := &sseWriter{w: w, rc: rc, interval: interval, stop: make(chan struct{}), heartbeat: make(chan struct{}, 1)}
	go sw.runHeartbeat()
	return sw, nil
}

func (s *sseWriter) runHeartbeat() {
	t := time.NewTicker(s.interval)
	defer t.Stop()
	for {
		select {
		case <-s.stop:
			return
		case <-t.C:
			if _, err := io.WriteString(s.w, ": heartbeat\n\n"); err != nil {
				return
			}
			_ = s.rc.Flush()
			select {
			case s.heartbeat <- struct{}{}:
			default:
			}
		}
	}
}

func (s *sseWriter) close() { close(s.stop) }

func (s *sseWriter) WriteEvent(name string, data any) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(s.w, "event: %s\ndata: %s\n\n", name, raw); err != nil {
		return err
	}
	return s.rc.Flush()
}

func startSSE(w http.ResponseWriter, _ *http.Request) error {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{})
	return nil
}
