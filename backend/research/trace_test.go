package research

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/model"
)

type failingModel struct{}

func (failingModel) Generate(context.Context, model.GenerateRequest) (model.GenerateResponse, error) {
	return model.GenerateResponse{}, errors.New("model is down")
}

func (failingModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, errors.New("model is down")
}

func TestTrace_recordsThePromptAndTheAnswer(t *testing.T) {
	var got []TraceRecord
	var jobID uuid.UUID
	rec := TraceFunc(func(_ context.Context, id uuid.UUID, r TraceRecord) error {
		jobID = id
		got = append(got, r)
		return nil
	})
	script := &scriptModel{texts: []string{`{"ok":true}`}}
	wrapped := rec.traced(context.Background(), nil, uuid.New(), TraceEvent{Stage: "planning", Kind: "plan"}, script)

	resp, err := wrapped.Generate(context.Background(), model.GenerateRequest{
		Messages: []model.Message{{Role: "user", Content: "the prompt"}},
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if resp.Text == "" {
		t.Fatal("the wrapper dropped the answer")
	}
	if len(got) != 1 || jobID == uuid.Nil {
		t.Fatalf("events = %d job = %v", len(got), jobID)
	}
	var payload tracePayload
	if err := json.Unmarshal(got[0].Payload, &payload); err != nil {
		t.Fatalf("payload: %v", err)
	}
	if payload.Prompt != "the prompt" || payload.Answer == "" {
		t.Fatalf("payload = %+v", payload)
	}
	if got[0].Stage != "planning" || got[0].Kind != "plan" {
		t.Fatalf("record = %+v", got[0])
	}
	if got[0].StartedAt.IsZero() || got[0].FinishedAt.IsZero() || got[0].DurationMS < 0 {
		t.Fatalf("span not recorded: %+v", got[0])
	}
}

func TestTrace_recordsAFailedCallAndStillReturnsTheError(t *testing.T) {
	var got []TraceRecord
	rec := TraceFunc(func(_ context.Context, _ uuid.UUID, r TraceRecord) error {
		got = append(got, r)
		return nil
	})
	wrapped := rec.traced(context.Background(), nil, uuid.New(), TraceEvent{Stage: "planning", Kind: "plan"}, failingModel{})

	if _, err := wrapped.Generate(context.Background(), model.GenerateRequest{}); err == nil {
		t.Fatal("the wrapper swallowed the model error")
	}
	if len(got) != 1 {
		t.Fatalf("events = %d", len(got))
	}
	var payload tracePayload
	if err := json.Unmarshal(got[0].Payload, &payload); err != nil {
		t.Fatalf("payload: %v", err)
	}
	if payload.Error == "" {
		t.Fatalf("the failure was not recorded: %+v", payload)
	}
}

func TestTrace_disabledPathReturnsTheSameModel(t *testing.T) {
	script := &scriptModel{texts: []string{"answer"}}
	if got := TraceFunc(nil).traced(context.Background(), nil, uuid.New(), TraceEvent{}, script); got != script {
		t.Fatal("a nil trace wrapped the model")
	}
}

func TestTrace_swallowsASinkFailure(t *testing.T) {
	rec := TraceFunc(func(context.Context, uuid.UUID, TraceRecord) error {
		return errors.New("database is down")
	})
	wrapped := rec.traced(context.Background(), nil, uuid.New(), TraceEvent{}, &scriptModel{texts: []string{"answer"}})

	if _, err := wrapped.Generate(context.Background(), model.GenerateRequest{}); err != nil {
		t.Fatalf("a trace failure broke the step: %v", err)
	}
}

func TestTrace_swallowsAPayloadThatCannotBeEncoded(t *testing.T) {
	rec := TraceFunc(func(context.Context, uuid.UUID, TraceRecord) error {
		t.Fatal("an unencodable payload reached the sink")
		return nil
	})
	rec.record(context.Background(), nil, uuid.New(), TraceEvent{Kind: "plan", Payload: make(chan int)})
}

func TestTrace_recordMeasuresAnExplicitSpan(t *testing.T) {
	var got []TraceRecord
	rec := TraceFunc(func(_ context.Context, _ uuid.UUID, r TraceRecord) error {
		got = append(got, r)
		return nil
	})
	start := time.Now().UTC().Add(-2 * time.Second)
	rec.record(context.Background(), nil, uuid.New(), TraceEvent{
		Stage: "harvesting", Kind: "query", Payload: map[string]any{"query": "q"},
		StartedAt: start, FinishedAt: start.Add(1500 * time.Millisecond),
	})
	if len(got) != 1 {
		t.Fatalf("records = %d", len(got))
	}
	if got[0].DurationMS != 1500 {
		t.Fatalf("duration = %d, want 1500", got[0].DurationMS)
	}
	if !got[0].StartedAt.Equal(start) {
		t.Fatalf("started = %v, want %v", got[0].StartedAt, start)
	}
}
