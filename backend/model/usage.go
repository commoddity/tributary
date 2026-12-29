package model

import "time"

// Usage is token accounting for one model call.
type Usage struct {
	InputTokens       int
	OutputTokens      int
	ReasoningTokens   int
	CachedInputTokens int
}

// UsageRecord is one persisted usage event in the ledger.
type UsageRecord struct {
	Usage
	Provider      string
	Model         string
	Role          Role
	PromptVersion string
	RouteReason   string
	// At is when the call was made. It decides which price sheet applies, because a
	// provider bills the rate in force when the request arrives rather than when it
	// finishes. A record with no time is priced at the peak sheet.
	At time.Time
}
