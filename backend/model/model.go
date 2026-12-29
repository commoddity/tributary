// Package model is the provider-neutral generation interface for chat and utility steps.
package model

import (
	"context"
)

// Role names a configured provider chain.
type Role string

const (
	RoleChat    Role = "chat"
	RoleUtility Role = "utility"
	// RoleJudge names the chain that scores an eval answer. It is separate from
	// RoleUtility because utility also plans and harvests, so pinning the judge
	// through it would repin the research pipeline.
	RoleJudge Role = "judge"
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
	Temperature      *float64
	Seed             *int64
	// ReasoningEffort asks for more or less deliberation before the answer.
	ReasoningEffort ReasoningEffort
	AllowShort      bool
	NoThinking      bool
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
