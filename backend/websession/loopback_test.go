package websession_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/websession"
)

// A Secure cookie is the browser-side guarantee that the session id never travels
// in clear text. The flag is keyed on the redirect URI, so the test is: a hostname
// that merely STARTS with a loopback address must not be treated as loopback.
//
// This was a prefix comparison once, and "http://127.0.0.1.evil.example" passed
// it, which would have issued a real deployment's cookie without Secure.
func TestIsLoopbackAcceptsOnlyRealLocalOrigins(t *testing.T) {
	t.Parallel()
	cases := []struct {
		uri  string
		want bool
	}{
		{"http://127.0.0.1:5173/v1/auth/callback", true},
		{"http://localhost:5173/v1/auth/callback", true},
		{"http://[::1]:5173/v1/auth/callback", true},
		// Not loopback: the hostname only begins the same way.
		{"http://127.0.0.1.evil.example/v1/auth/callback", false},
		{"http://localhost.evil.example/v1/auth/callback", false},
		// https is not a plain local origin, so the Secure flag stays on.
		{"https://app.example.test/v1/auth/callback", false},
		{"https://127.0.0.1/v1/auth/callback", false},
		// Garbage is not loopback: fail closed.
		{"", false},
		{"not a url", false},
	}
	for _, c := range cases {
		if got := websession.IsLoopback(c.uri); got != c.want {
			t.Errorf("IsLoopback(%q) = %v, want %v", c.uri, got, c.want)
		}
	}
}
