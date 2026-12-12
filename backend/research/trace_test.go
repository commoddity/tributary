package research

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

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
