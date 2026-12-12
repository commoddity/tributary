// Package model is the provider-neutral generation interface for chat and utility steps.
package model

import (
	"context"
	"errors"
)

// Role names a configured provider chain.
type Role string

const (
	RoleChat    Role = "chat"
	RoleUtility Role = "utility"
)

// Model generates text with optional tools and structured output.
type Model interface {
	Generate(ctx context.Context, req GenerateRequest) (GenerateResponse, error)
	Stream(ctx context.Context, req GenerateRequest) (Stream, error)
}

// Message is one chat turn.
type Message struct {
	Role    string
	Content string
}

// GenerateRequest describes one completion call.
type GenerateRequest struct {
	Messages         []Message
	MaxTokens        int
	Role             Role
	StructuredSchema string
	Tools            []string
	Extra            map[string]any
	// Temperature and Seed are pointers because unset and zero are different requests:
	// nil sends neither parameter and leaves the provider's default in place, which is what
	// every existing caller relies on. Zero is a deliberate choice to send temperature 0.
	//
	// Neither is a determinism switch. Measured elsewhere and worth expecting here: logit
	// drift, batch and hardware variation persist at temperature 0, so a repeat still varies.
	Temperature *float64
	Seed        *int64
	// ReasoningEffort asks for more or less deliberation before the answer.
	//
	// Empty leaves the provider's default in place, which is what every caller that wants
	// the model's judgement relies on. ReasoningEffortLow is for calls whose answer is a
	// list of strings: measured on deepseek-flash, a fifty-question request at the default
	// spent its whole 6,000-token budget thinking and the JSON never opened, while the same
	// prompt at low spent a third of the reasoning tokens. Paying for deliberation on a
	// brainstorming call buys nothing and costs the budget.
	//
	// It is an effort level rather than an on/off switch because that is what the wire
	// takes: the OpenAI-compatible field is `reasoning_effort`, and DeepSeek keeps a floor
	// even at its lowest setting.
	ReasoningEffort ReasoningEffort
	// AllowShort skips the near-empty check. It exists for a structured call
	// whose whole valid answer may be a few characters — a shortlist of ids, or
	// an empty JSON array meaning "nothing here". Without it the chain treats a
	// correct `[]` as a failed provider and fails over, so a research harvest
	// never got its answer.
	AllowShort bool
}

// ReasoningEffort is how hard a model is asked to think before answering.
type ReasoningEffort string

const (
	// ReasoningEffortLow is the shallowest setting a provider offers.
	ReasoningEffortLow ReasoningEffort = "low"
	// ReasoningEffortHigh is deeper deliberation.
	ReasoningEffortHigh ReasoningEffort = "high"
)

// GenerateResponse is a non-streaming result.
type GenerateResponse struct {
	Text             string
	ToolCalls        []ToolCall
	Usage            Usage
	Provider         string
	Model            string
	FinishReason     string
	ProviderFallback bool
}

// Stream yields incremental tokens then a final summary.
type Stream interface {
	// Next returns the next token text. At end it returns ("", io.EOF) and Complete may be read once.
	Next(ctx context.Context) (string, error)
	Complete() GenerateResponse
}

// Typed errors for chain callers.
var (
	ErrNotConfigured      = errors.New("model: not configured")
	ErrAllProvidersFailed = errors.New("model: all providers failed")
	ErrRefused            = errors.New("model: refused")
)
