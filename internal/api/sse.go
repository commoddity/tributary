package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const defaultHeartbeat = 15 * time.Second

type sseWriter struct {
	w         http.ResponseWriter
	fl        http.Flusher
	interval  time.Duration
	stop      chan struct{}
	heartbeat chan struct{}
}

type nopFlusher struct{}

func (nopFlusher) Flush() {}

func newSSEWriter(w http.ResponseWriter, interval time.Duration) (*sseWriter, error) {
	if interval <= 0 {
		interval = defaultHeartbeat
	}
	fl, ok := w.(http.Flusher)
	if !ok {
		fl = nopFlusher{}
	}
	sw := &sseWriter{w: w, fl: fl, interval: interval, stop: make(chan struct{}), heartbeat: make(chan struct{}, 1)}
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
			s.fl.Flush()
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
	s.fl.Flush()
	return nil
}

func startSSE(w http.ResponseWriter, _ *http.Request) error {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{})
	return nil
}
