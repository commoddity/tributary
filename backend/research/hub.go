package research

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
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

const maxIdlePoll = 5 * time.Second

// Worker claims runnable jobs and runs one step at a time.
type Worker struct {
	Engine *Engine
	Hub    *Hub
	Log    *slog.Logger
	Every  time.Duration
}

// errorClass names the failure family so logs stay groupable, while the raw
// error text goes in its own field.
func errorClass(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, model.ErrNotConfigured):
		return "not_configured"
	case errors.Is(err, model.ErrAllProvidersFailed), errors.Is(err, model.ErrRefused):
		return "model"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	case errors.Is(err, store.ErrUnavailable):
		return "store"
	default:
		return "internal"
	}
}

// Run polls until ctx is cancelled. A missing step for a state leaves the job
// for a later slice, without an error on every tick.
func (w *Worker) Run(ctx context.Context) {
	if w.Every <= 0 {
		w.Every = time.Second
	}
	wait := w.Every
	for {
		worked := false
		for {
			ok, err := w.Engine.RunOnce(ctx, "worker")
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				w.Log.Error("research_worker", "outcome", "failed", "operation", "step",
					"error_class", errorClass(err), "error", err.Error())
			}
			if !ok {
				break
			}
			worked = true
		}
		if worked {
			wait = w.Every
		} else if next := wait * 2; next <= maxIdlePoll {
			wait = next
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
