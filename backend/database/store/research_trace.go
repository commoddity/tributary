package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// TraceEvent is one recorded step of a research run, with the wall-clock span
// it occupied so slow stages can be profiled without replaying the run.
type TraceEvent struct {
	ID            int64
	At            time.Time
	StartedAt     time.Time
	FinishedAt    time.Time
	DurationMS    int64
	Stage         string
	SubQuestionID string
	Turn          int
	Kind          string
	Payload       json.RawMessage
}

// SaveTrace appends one trace row. startedAt and finishedAt bound the call;
// durationMS defaults to their difference when not supplied.
func (s *Store) SaveTrace(
	ctx context.Context, jobID uuid.UUID, stage, subQuestion string, turn int, kind string, payload json.RawMessage,
) error {
	now := time.Now().UTC()
	return s.SaveTraceSpan(ctx, jobID, stage, subQuestion, turn, kind, payload, now, now, 0)
}

// SaveTraceSpan appends one trace row with an explicit start and finish.
func (s *Store) SaveTraceSpan(
	ctx context.Context, jobID uuid.UUID, stage, subQuestion string, turn int, kind string, payload json.RawMessage,
	startedAt, finishedAt time.Time, durationMS int64,
) error {
	if len(payload) == 0 {
		payload = json.RawMessage(`{}`)
	}
	if startedAt.IsZero() {
		startedAt = time.Now().UTC()
	}
	if finishedAt.IsZero() {
		finishedAt = startedAt
	}
	if durationMS < 0 {
		durationMS = finishedAt.Sub(startedAt).Milliseconds()
	}
	if err := db.New(s.pool).InsertResearchTrace(ctx, db.InsertResearchTraceParams{
		JobID:      pgUUID(jobID),
		StartedAt:  pgtype.Timestamptz{Time: startedAt.UTC(), Valid: true},
		FinishedAt: pgtype.Timestamptz{Time: finishedAt.UTC(), Valid: true},
		DurationMs: durationMS, Stage: stage, SubQuestionID: subQuestion,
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
		started := time.Time{}
		if row.StartedAt.Valid {
			started = row.StartedAt.Time
		} else if row.At.Valid {
			started = row.At.Time
		}
		finished := started
		if row.FinishedAt.Valid {
			finished = row.FinishedAt.Time
		}
		out[i] = TraceEvent{
			ID: row.ID, At: row.At.Time, StartedAt: started, FinishedAt: finished,
			DurationMS: row.DurationMs, Stage: row.Stage, SubQuestionID: row.SubQuestionID,
			Turn: int(row.Turn), Kind: row.Kind, Payload: row.Payload,
		}
	}
	return out, nil
}
