package model_test

import (
	"context"
	"testing"

	"github.com/commoddity/tributary/backend/model"
)

// modelRecorder captures the request it was given. It implements Model, which takes no model
// id — the Caller interface used by chain tests is a different shape.
type modelRecorder struct {
	got model.GenerateRequest
}

func (r *modelRecorder) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	r.got = req
	return model.GenerateResponse{Text: "a recorded answer long enough to pass the guard"}, nil
}

func (r *modelRecorder) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

// TestWithSampling_setsEveryForwardedCall checks the wrapper applies its controls to a model it
// wraps, which is how a research setting reaches the research service without touching chat.
func TestWithSampling_setsEveryForwardedCall(t *testing.T) {
	zero := 0.0
	rec := &modelRecorder{}
	wrapped := model.WithSampling(rec, &zero, nil)
	if _, err := wrapped.Generate(context.Background(), model.GenerateRequest{}); err != nil {
		t.Fatal(err)
	}
	if rec.got.Temperature == nil || *rec.got.Temperature != 0 {
		t.Fatalf("temperature = %v, want 0", rec.got.Temperature)
	}
}

// TestWithSampling_leavesADeliberateChoice checks the wrapper fills a gap rather than
// overriding one. The replay harness freezes sampling itself and must keep it.
func TestWithSampling_leavesADeliberateChoice(t *testing.T) {
	chainZero, callerHalf := 0.0, 0.5
	rec := &modelRecorder{}
	wrapped := model.WithSampling(rec, &chainZero, nil)
	if _, err := wrapped.Generate(context.Background(), model.GenerateRequest{
		Temperature: &callerHalf,
	}); err != nil {
		t.Fatal(err)
	}
	if rec.got.Temperature == nil || *rec.got.Temperature != callerHalf {
		t.Fatalf("temperature = %v, want the caller's %v", rec.got.Temperature, callerHalf)
	}
}

// TestWithSampling_unconfiguredIsTheSameModel keeps an unset temperature from adding an
// indirection that would have to be trusted rather than tested.
func TestWithSampling_unconfiguredIsTheSameModel(t *testing.T) {
	rec := &modelRecorder{}
	if got := model.WithSampling(rec, nil, nil); got != rec {
		t.Fatal("WithSampling(nil, nil) returned a wrapper, want the model itself")
	}
	if got := model.WithSampling(nil, nil, nil); got != nil {
		t.Fatalf("WithSampling(nil model) = %v, want nil", got)
	}
}
