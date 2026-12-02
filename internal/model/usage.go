package model

// Usage is token accounting for one model call.
type Usage struct {
	InputTokens       int
	OutputTokens      int
	ReasoningTokens   int
	CachedInputTokens int
}

// UsageRecord is one persisted usage event for the F04 ledger.
type UsageRecord struct {
	Usage
	Provider      string
	Model         string
	Role          Role
	PromptVersion string
}
