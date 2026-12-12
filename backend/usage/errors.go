package usage

import "errors"

// ErrUnavailable reports that the limits could not be read right now.
var ErrUnavailable = errors.New("usage: limits unavailable")
