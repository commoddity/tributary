package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// TraceEvent is one recorded step of a research run.
type TraceEvent struct {
	ID            int64
	At            time.Time
	Stage         string
	SubQuestionID string
	Turn          int
	Kind          string
	Payload       json.RawMessage
}

// SaveTrace appends one trace row.
func (s *Store) SaveTrace(
	ctx context.Context, jobID uuid.UUID, stage, subQuestion string, turn int, kind string, payload json.RawMessage,
) error {
	if len(payload) == 0 {
		payload = json.RawMessage(`{}`)
	}
	if err := db.New(s.pool).InsertResearchTrace(ctx, db.InsertResearchTraceParams{
		JobID: pgUUID(jobID), Stage: stage, SubQuestionID: subQuestion,
		Turn: int32(turn), Kind: kind, Payload: payload,
	}); err != nil {
		return fmt.Errorf("store: save trace: %w", err)
	}
	return nil
}

// ListTrace returns a job's trace in arrival order.
func (s *Store) ListTrace(ctx context.Context, jobID uuid.UUID) ([]TraceEvent, error) {
	rows, err := db.New(s.pool).ListResearchTrace(ctx, pgUUID(jobID))
	if err != nil {
		return nil, fmt.Errorf("store: list trace: %w", err)
	}
	out := make([]TraceEvent, len(rows))
	for i, row := range rows {
		out[i] = TraceEvent{
			ID: row.ID, At: row.At.Time, Stage: row.Stage, SubQuestionID: row.SubQuestionID,
			Turn: int(row.Turn), Kind: row.Kind, Payload: row.Payload,
		}
	}
	return out, nil
}
