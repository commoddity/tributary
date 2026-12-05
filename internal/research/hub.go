package research

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// Hub carries live progress for running jobs to the SSE handler. It is
// process-local: an event that lands while nobody is listening is not
// replayed, and the handler seeds itself from the job row first.
type Hub struct {
	mu   sync.Mutex
	subs map[string]map[chan Event]struct{}
}

// Event is one progress line.
type Event struct {
	Name   string
	Detail map[string]any
}

// NewHub returns an empty hub.
func NewHub() *Hub {
	return &Hub{subs: map[string]map[chan Event]struct{}{}}
}

// Subscribe returns a channel of events for one job and a cancel function.
func (h *Hub) Subscribe(jobID string) (<-chan Event, func()) {
	ch := make(chan Event, 32)
	h.mu.Lock()
	if h.subs[jobID] == nil {
		h.subs[jobID] = map[chan Event]struct{}{}
	}
	h.subs[jobID][ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		if set := h.subs[jobID]; set != nil {
			delete(set, ch)
			if len(set) == 0 {
				delete(h.subs, jobID)
			}
		}
		h.mu.Unlock()
		close(ch)
	}
}

// Publish sends an event to every listener of one job. A listener that is not
// keeping up loses the event rather than blocking the harvest.
func (h *Hub) Publish(jobID string, ev Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs[jobID] {
		select {
		case ch <- ev:
		default:
		}
	}
}

// Worker claims runnable jobs and runs one step at a time.
type Worker struct {
	Engine *Engine
	Hub    *Hub
	Log    *slog.Logger
	Every  time.Duration
}

// Run polls until ctx is cancelled. A missing step for a state leaves the job
// for a later slice, without an error on every tick.
func (w *Worker) Run(ctx context.Context) {
	if w.Every <= 0 {
		w.Every = time.Second
	}
	t := time.NewTicker(w.Every)
	defer t.Stop()
	for {
		for {
			ok, err := w.Engine.RunOnce(ctx, "worker")
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				if w.Log != nil {
					w.Log.Error("research_worker", "outcome", "failed", "operation", "step", "error_class", "internal")
				}
			}
			if !ok {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
