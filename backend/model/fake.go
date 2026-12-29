package model

import (
	"context"
	"errors"
	"io"
	"sync"
)

var _ Model = (*Fake)(nil)
var _ Stream = (*fakeStream)(nil)

// FakeStep is one scripted response for the fake model.
type FakeStep struct {
	Text         string
	ToolCalls    []ToolCall
	StreamTokens []string
	Usage        Usage
	Provider     string
	Model        string
	FinishReason string
	Err          error
	Refuse       bool
	// Repeat keeps the step at the head of the queue, so one step answers any
	// number of calls. Used by the local dev fake, where a finite script would
	// make the second answer fail for no visible reason.
	Repeat bool
}

// Fake implements Model with a scripted queue of steps.
type Fake struct {
	mu    sync.Mutex
	steps []FakeStep
	rec   UsageRecorder
}

// NewFake returns a fake with the given script.
func NewFake(steps []FakeStep, rec UsageRecorder) *Fake {
	if rec == nil {
		rec = NopRecorder{}
	}
	return &Fake{steps: append([]FakeStep(nil), steps...), rec: rec}
}

func (f *Fake) next() FakeStep {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.steps) == 0 {
		return FakeStep{Err: errors.New("fake: script exhausted")}
	}
	step := f.steps[0]
	if !step.Repeat {
		f.steps = f.steps[1:]
	}
	return step
}

func (f *Fake) record(ctx context.Context, step FakeStep, role Role) {
	_ = f.rec.Record(ctx, UsageRecord{
		Usage:    step.Usage,
		Provider: step.Provider,
		Model:    step.Model,
		Role:     role,
	})
}

// Generate returns the next scripted response.
func (f *Fake) Generate(ctx context.Context, req GenerateRequest) (GenerateResponse, error) {
	step := f.next()
	if step.Err != nil {
		return GenerateResponse{}, step.Err
	}
	if step.Refuse {
		return GenerateResponse{}, ErrRefused
	}
	f.record(ctx, step, req.Role)
	return GenerateResponse{
		Text:         step.Text,
		ToolCalls:    append([]ToolCall(nil), step.ToolCalls...),
		Usage:        step.Usage,
		Provider:     step.Provider,
		Model:        step.Model,
		FinishReason: step.FinishReason,
	}, nil
}

// Stream yields scripted tokens.
func (f *Fake) Stream(ctx context.Context, req GenerateRequest) (Stream, error) {
	step := f.next()
	if step.Err != nil {
		return nil, step.Err
	}
	tokens := step.StreamTokens
	if len(tokens) == 0 && step.Text != "" {
		tokens = []string{step.Text}
	}
	return &fakeStream{
		ctx:    ctx,
		fake:   f,
		step:   step,
		role:   req.Role,
		tokens: tokens,
	}, nil
}

type fakeStream struct {
	ctx    context.Context
	fake   *Fake
	step   FakeStep
	role   Role
	tokens []string
	i      int
	done   bool
}

func (s *fakeStream) Next(_ context.Context) (string, error) {
	if s.done {
		return "", io.EOF
	}
	if s.i >= len(s.tokens) {
		return "", io.EOF
	}
	tok := s.tokens[s.i]
	s.i++
	if s.i >= len(s.tokens) {
		s.done = true
		if s.step.Refuse {
			return "", ErrRefused
		}
		s.fake.record(s.ctx, s.step, s.role)
	}
	return tok, nil
}

func (s *fakeStream) Complete() GenerateResponse {
	text := ""
	for _, t := range s.tokens {
		text += t
	}
	return GenerateResponse{
		Text:         text,
		Usage:        s.step.Usage,
		Provider:     s.step.Provider,
		Model:        s.step.Model,
		FinishReason: s.step.FinishReason,
	}
}
