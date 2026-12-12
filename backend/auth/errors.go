package auth

import "errors"

var (
	// ErrInvalidToken means the token was presented but is not acceptable.
	ErrInvalidToken = errors.New("invalid token")
	// ErrUnavailable means the token cannot be checked right now.
	ErrUnavailable = errors.New("token validation is unavailable")
)
