package stack

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/usage"
)

// suggestionSubject is the ledger subject background generation bills against.
const suggestionSubject = "system:suggestions"

type meteredModel struct {
	inner   model.Model
	limiter *usage.Limiter
	log     func(msg string, args ...any)
}

// Generate reserves, calls, and settles. A refused reservation is the caller's error: the
// pool is left for the next pass rather than written from a call nobody paid for.
func (m meteredModel) Generate(ctx context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	promptBytes := 0
	for _, msg := range req.Messages {
		promptBytes += len(msg.Content)
	}
	handle, err := m.limiter.Reserve(ctx, usage.ReserveInput{
		Subject: suggestionSubject, Kind: usage.KindUtility,
		RequestID: uuid.New(), PromptBytes: promptBytes,
	})
	if err != nil {
		var limited *usage.LimitReachedError
		if errors.As(err, &limited) {
			m.note("suggestions_generation", "outcome", "cap_reached", "limit", limited.Limit)
		}
		return model.GenerateResponse{}, err
	}

	resp, err := m.inner.Generate(ctx, req)
	if err != nil {
		if relErr := handle.Release(context.WithoutCancel(ctx)); relErr != nil {
			m.note("suggestions_generation", "outcome", "release_failed", "error", relErr.Error())
		}
		return resp, err
	}
	if settleErr := handle.Settle(context.WithoutCancel(ctx), []model.UsageRecord{{
		Usage: resp.Usage, Provider: resp.Provider, Model: resp.Model,
		Role: model.RoleUtility, At: time.Now().UTC(),
	}}); settleErr != nil {
		m.note("suggestions_generation", "outcome", "settle_failed", "error", settleErr.Error())
	}
	return resp, nil
}

// Stream is refused: the example prompts are generated in one call, so this path has no
// streaming contract and metering a stream would leave the reservation open.
func (m meteredModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, errors.New("stack: example generation does not stream")
}

func (m meteredModel) note(msg string, args ...any) {
	if m.log != nil {
		m.log(msg, args...)
	}
}
