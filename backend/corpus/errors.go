package corpus

import "errors"

// ErrHostSkipped reports that a host failed too often and its items are being
// skipped for the rest of the run.
var ErrHostSkipped = errors.New("host skipped after repeated failures")

// ErrStateLocked means another run holds the lock for this state directory.
var ErrStateLocked = errors.New("state directory is locked by another run")
