package ingest

import (
	"errors"
	"fmt"
)

// ErrNotConfigured means the store or embedder is not configured.
var ErrNotConfigured = errors.New("ingest: not configured")

// ErrUnavailable means the database could not be reached.
var ErrUnavailable = errors.New("ingest: unavailable")

// ErrEmptyReconcile refuses an empty reconcile id list without allow_empty.
var ErrEmptyReconcile = errors.New("ingest: empty reconcile")

// ErrSetMismatch means the active embedding set does not match the configured model.
type ErrSetMismatch struct {
	ActiveModel     string
	EnsuredModel    string
	ActiveEndpoint  string
	EnsuredEndpoint string
}

func (e *ErrSetMismatch) Error() string {
	return fmt.Sprintf("ingest: embedding set mismatch (active %s/%s, ensured %s/%s)",
		e.ActiveModel, e.ActiveEndpoint, e.EnsuredModel, e.EnsuredEndpoint)
}
