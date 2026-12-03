// Package authtest provides fixed-token authenticators for tests. Only _test.go files import it.
package authtest

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"slices"

	"github.com/commoddity/tributary/internal/auth"
)

type fixed struct {
	token string
	perms []auth.Permission
}

// Token accepts exactly token and grants perms to the fixed development
// identity. An empty token rejects every request.
func Token(token string, perms ...auth.Permission) auth.Authenticator {
	p := slices.Clone(perms)
	slices.Sort(p)
	return fixed{token: token, perms: p}
}

// DevToken accepts exactly token and grants every permission.
func DevToken(token string) auth.Authenticator {
	return Token(token, auth.All...)
}

func (f fixed) Authenticate(_ context.Context, token string) (auth.Identity, error) {
	want := sha256.Sum256([]byte(f.token))
	got := sha256.Sum256([]byte(token))
	if f.token == "" || subtle.ConstantTimeCompare(want[:], got[:]) != 1 {
		return auth.Identity{}, auth.ErrInvalidToken
	}
	return auth.Identity{Subject: "dev", Name: "Development", Permissions: slices.Clone(f.perms)}, nil
}
