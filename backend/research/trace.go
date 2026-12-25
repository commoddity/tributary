package research

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

// TraceEvent is one recorded step of a research run, for the debug bundle. Kind
// names the call; Payload is marshalled as JSON and carries prompts and passages
// verbatim. SubQuestionID is empty for an event that is not about one.
type TraceEvent struct {
	Stage         string
	SubQuestionID string
	Turn          int
	Kind          string
	Payload       any
	StartedAt     time.Time
	FinishedAt    time.Time
}

// TraceRecord is a TraceEvent as a sink receives it, with its payload encoded
// and its span measured.
type TraceRecord struct {
	Stage         string
	SubQuestionID string
	Turn          int
	Kind          string
	Payload       json.RawMessage
	StartedAt     time.Time
	FinishedAt    time.Time
	DurationMS    int64
}

// TraceFunc records one event. A nil TraceFunc records nothing.
type TraceFunc func(ctx context.Context, jobID uuid.UUID, r TraceRecord) error

func (f TraceFunc) record(ctx context.Context, log *slog.Logger, jobID uuid.UUID, e TraceEvent) {
	if f == nil {
		return
	}
	started, finished := e.StartedAt, e.FinishedAt
	if started.IsZero() && finished.IsZero() {
		now := time.Now().UTC()
		started, finished = now, now
	} else {
		if started.IsZero() {
			started = finished
		}
		if finished.IsZero() {
			finished = time.Now().UTC()
		}
	}
	if finished.Before(started) {
		finished = started
	}
	duration := finished.Sub(started).Milliseconds()
	if duration < 0 {
		duration = 0
	}
	payload, err := json.Marshal(e.Payload)
	if err != nil {
		if log != nil {
			log.Warn("research_trace", "outcome", "failed", "job_id", jobID.String(),
				"kind", e.Kind, "error", err.Error())
		}
		return
	}
	if err := f(context.WithoutCancel(ctx), jobID, TraceRecord{
		Stage: e.Stage, SubQuestionID: e.SubQuestionID, Turn: e.Turn, Kind: e.Kind,
		Payload: payload, StartedAt: started, FinishedAt: finished, DurationMS: duration,
	}); err != nil && log != nil {
		log.Warn("research_trace", "outcome", "failed", "job_id", jobID.String(),
			"kind", e.Kind, "error", err.Error())
	}
}

func (f TraceFunc) recordSpan(ctx context.Context, log *slog.Logger, jobID uuid.UUID, e TraceEvent, started time.Time) {
	if e.StartedAt.IsZero() {
		e.StartedAt = started
	}
	if e.FinishedAt.IsZero() {
		e.FinishedAt = time.Now().UTC()
	}
	f.record(ctx, log, jobID, e)
}
