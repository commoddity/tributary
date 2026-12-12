package websession

import "errors"

// ErrNoSession means the cookie names a session this server does not hold.
var ErrNoSession = errors.New("websession: no such session")
