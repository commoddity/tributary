// Errors a caller branches on when reading a balance.
package balance

import "errors"

// ErrNotSupported reports a provider that publishes no balance endpoint.
var ErrNotSupported = errors.New("balance: this provider has no balance endpoint")

// ErrNoKey reports a read attempted with no key, before any request.
var ErrNoKey = errors.New("balance: a key is required to read a balance")
