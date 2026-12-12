package websession_test

import (
	"testing"

	"github.com/commoddity/tributary/backend/websession"
)

func TestIsLoopbackAcceptsOnlyRealLocalOrigins(t *testing.T) {
	t.Parallel()
	cases := []struct {
		uri  string
		want bool
	}{
		{"http://127.0.0.1:5173/v1/auth/callback", true},
		{"http://localhost:5173/v1/auth/callback", true},
		{"http://[::1]:5173/v1/auth/callback", true},
		{"http://127.0.0.1.evil.example/v1/auth/callback", false},
		{"http://localhost.evil.example/v1/auth/callback", false},
		{"https://app.example.test/v1/auth/callback", false},
		{"https://127.0.0.1/v1/auth/callback", false},
		{"", false},
		{"not a url", false},
	}
	for _, c := range cases {
		if got := websession.IsLoopback(c.uri); got != c.want {
			t.Errorf("IsLoopback(%q) = %v, want %v", c.uri, got, c.want)
		}
	}
}
