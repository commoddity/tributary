package research

import (
	"context"
	"encoding/json"
	"log/slog"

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
}

// TraceRecord is a TraceEvent as a sink receives it, with its payload encoded.
type TraceRecord struct {
	Stage         string
	SubQuestionID string
	Turn          int
	Kind          string
	Payload       json.RawMessage
}

// TraceFunc records one event. A nil TraceFunc records nothing.
type TraceFunc func(ctx context.Context, jobID uuid.UUID, r TraceRecord) error

func (f TraceFunc) record(ctx context.Context, log *slog.Logger, jobID uuid.UUID, e TraceEvent) {
	if f == nil {
		return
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
		Stage: e.Stage, SubQuestionID: e.SubQuestionID, Turn: e.Turn, Kind: e.Kind, Payload: payload,
	}); err != nil && log != nil {
		log.Warn("research_trace", "outcome", "failed", "job_id", jobID.String(),
			"kind", e.Kind, "error", err.Error())
	}
}
