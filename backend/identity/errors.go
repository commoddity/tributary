package identity

import "errors"

// Management API failures a caller branches on.
var (
	// ErrRateLimited reports a 429 from the Management API.
	ErrRateLimited = errors.New("identity: management api rate limited")
	// ErrManagementUnauthorized reports a 401 that survived a token refresh.
	ErrManagementUnauthorized = errors.New("identity: management api unauthorized")
	// ErrManagementConflict reports a 409, e.g. a duplicate email.
	ErrManagementConflict = errors.New("identity: management api conflict")
	// ErrManagementRejected reports a 400: the provider refused the request.
	ErrManagementRejected = errors.New("identity: management api rejected")
)
