package reading

import "errors"

// ErrNotFound is returned when the chunk id is not stored.
var ErrNotFound = errors.New("reading: chunk not found")
