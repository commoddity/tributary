package research

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/model"
)

type tracePayload struct {
	Prompt  string      `json:"prompt"`
	Answer  string      `json:"answer,omitempty"`
	Finish  string      `json:"finish,omitempty"`
	Usage   model.Usage `json:"usage"`
	Error   string      `json:"error,omitempty"`
	Attempt int         `json:"attempt,omitempty"`
}

func (f TraceFunc) traced(
	ctx context.Context, log *slog.Logger, jobID uuid.UUID, e TraceEvent, m model.Model,
) model.Model {
	if f == nil || m == nil {
		return m
	}
	attempt := 0
	return tracedModel(m, func(started time.Time, req model.GenerateRequest, resp model.GenerateResponse, err error) {
		attempt++
		event := e
		event.StartedAt = started
		event.FinishedAt = time.Now().UTC()
		payload := tracePayload{
			Prompt: promptOf(req), Answer: resp.Text, Finish: resp.FinishReason,
			Usage: resp.Usage, Attempt: attempt,
		}
		if err != nil {
			payload.Error = err.Error()
		}
		event.Payload = payload
		f.record(ctx, log, jobID, event)
	})
}

func tracedModel(m model.Model, rec func(time.Time, model.GenerateRequest, model.GenerateResponse, error)) model.Model {
	if m == nil {
		return nil
	}
	return &traceModel{inner: m, rec: rec}
}

type traceModel struct {
	inner model.Model
	rec   func(time.Time, model.GenerateRequest, model.GenerateResponse, error)
}

func (m *traceModel) Generate(ctx context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	started := time.Now().UTC()
	resp, err := m.inner.Generate(ctx, req)
	m.rec(started, req, resp, err)
	return resp, err
}

func (m *traceModel) Stream(ctx context.Context, req model.GenerateRequest) (model.Stream, error) {
	return m.inner.Stream(ctx, req)
}

func promptOf(req model.GenerateRequest) string {
	if len(req.Messages) == 0 {
		return ""
	}
	return req.Messages[0].Content
}
