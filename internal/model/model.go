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
	// AllowShort skips the near-empty check. It exists for a structured call
	// whose whole valid answer may be a few characters — a shortlist of ids, or
	// an empty JSON array meaning "nothing here". Without it the chain treats a
	// correct `[]` as a failed provider and fails over, so a research harvest
	// never got its answer.
	AllowShort bool
}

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
