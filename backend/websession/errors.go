package websession

import "errors"

// ErrNoSession means the cookie names a session this server does not hold.
var ErrNoSession = errors.New("websession: no such session")

// ErrNoStoredSession reports an id the repository does not hold.
var ErrNoStoredSession = errors.New("websession: no stored session")
