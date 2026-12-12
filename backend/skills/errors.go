package skills

import "errors"

// ErrNotFound is returned when Get is asked for a name that was not loaded.
var ErrNotFound = errors.New("skills: method not found")
