package model

import "errors"

// Typed errors for chain callers.
var (
	ErrNotConfigured      = errors.New("model: not configured")
	ErrAllProvidersFailed = errors.New("model: all providers failed")
	ErrRefused            = errors.New("model: refused")
)

// ErrStreamAfterToken is returned when a stream fails after output started.
var ErrStreamAfterToken = errors.New("model: stream failed after first token")
