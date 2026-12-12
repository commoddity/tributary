package search

import "errors"

// ErrNotConfigured means search has no embedder.
var ErrNotConfigured = errors.New("search: not configured")

// ErrDocumentNotFound means the document id is not stored.
var ErrDocumentNotFound = errors.New("search: document not found")

// ErrSectionNotFound means the section path is not on the document.
var ErrSectionNotFound = errors.New("search: section not found")
