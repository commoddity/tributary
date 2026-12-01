// Package auth authenticates requests to protected routes.
package auth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"
)

// Identity is the authenticated caller.
type Identity struct {
	Subject string
	Name    string
}

// Middleware protects a handler. Every non-health route is wrapped by one.
type Middleware interface {
	Wrap(next http.Handler) http.Handler
}

type identityKey struct{}

// IdentityFromContext returns the identity a Middleware stored in ctx.
func IdentityFromContext(ctx context.Context) (Identity, bool) {
	id, ok := ctx.Value(identityKey{}).(Identity)
	return id, ok
}

var devIdentity = Identity{Subject: "dev", Name: "Development"}

type devToken struct {
	token string
}

// NewDevToken returns a Middleware that accepts `Authorization: Bearer <token>`
// and stores the fixed development identity. An empty token rejects every request.
func NewDevToken(token string) Middleware {
	return devToken{token: token}
}

func (d devToken) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !d.valid(r.Header.Get("Authorization")) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("WWW-Authenticate", "Bearer")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized","message":"missing or invalid token"}` + "\n"))
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), identityKey{}, devIdentity)))
	})
}

func (d devToken) valid(header string) bool {
	const scheme = "bearer "
	if len(header) < len(scheme) || !strings.EqualFold(header[:len(scheme)], scheme) {
		return false
	}
	presented := header[len(scheme):]
	if d.token == "" || presented == "" || strings.Contains(presented, " ") {
		return false
	}
	want := sha256.Sum256([]byte(d.token))
	got := sha256.Sum256([]byte(presented))
	return subtle.ConstantTimeCompare(want[:], got[:]) == 1
}
