package model

import "errors"

// Typed errors for chain callers.
var (
	ErrNotConfigured      = errors.New("model: not configured")
	ErrAllProvidersFailed = errors.New("model: all providers failed")
	ErrRefused            = errors.New("model: refused")
	// ErrSubjectKeyMissing means a signed-in subject has no stored provider key.
	ErrSubjectKeyMissing = errors.New("model: subject has no provider key")
)

// ErrStreamAfterToken is returned when a stream fails after output started.
var ErrStreamAfterToken = errors.New("model: stream failed after first token")
