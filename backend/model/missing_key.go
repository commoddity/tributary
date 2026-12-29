package model

import (
	"errors"
	"fmt"
)

// MissingKeyError names the provider whose key a signed-in subject lacks, so a
// reader is told which provider to add rather than one hard-coded name.
type MissingKeyError struct {
	Provider string
}

func (e *MissingKeyError) Error() string {
	if e.Provider == "" {
		return ErrSubjectKeyMissing.Error()
	}
	return fmt.Sprintf("model: subject has no %s provider key", e.Provider)
}

// Unwrap keeps errors.Is(err, ErrSubjectKeyMissing) true for every caller that
// already branches on it.
func (e *MissingKeyError) Unwrap() error { return ErrSubjectKeyMissing }

// MissingSubjectKey builds the error for a provider.
func MissingSubjectKey(provider string) error {
	return &MissingKeyError{Provider: provider}
}

// MissingProvider reports the provider a missing-key error names, or empty when
// the error is not one or names none.
func MissingProvider(err error) string {
	var missing *MissingKeyError
	if errors.As(err, &missing) {
		return missing.Provider
	}
	return ""
}
