// Package auth authenticates requests to protected routes.
package auth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
)

// Permission is one entry of the closed set a route may require.
type Permission string

const (
	AdminManage Permission = "admin:manage"
	ChatUse     Permission = "chat:use"
	IngestWrite Permission = "ingest:write"
	MCPRead     Permission = "mcp:read"
	ResearchRun Permission = "research:run"
)

// All lists every permission, sorted.
var All = []Permission{AdminManage, ChatUse, IngestWrite, MCPRead, ResearchRun}

// Valid reports whether p is in the closed set.
func (p Permission) Valid() bool {
	return slices.Contains(All, p)
}

// Identity is the authenticated caller.
type Identity struct {
	Subject     string
	Name        string
	Permissions []Permission
}

// Has reports whether the identity holds p.
func (id Identity) Has(p Permission) bool {
	return slices.Contains(id.Permissions, p)
}

// Authenticator turns a bearer token into an identity.
type Authenticator interface {
	Authenticate(ctx context.Context, token string) (Identity, error)
}

var (
	// ErrInvalidToken means the token was presented but is not acceptable.
	ErrInvalidToken = errors.New("invalid token")
	// ErrUnavailable means the token cannot be checked right now.
	ErrUnavailable = errors.New("token validation is unavailable")
)

// TokenError is an invalid token with a fixed, loggable reason.
type TokenError struct {
	Reason string
}

func (e *TokenError) Error() string { return "invalid token: " + e.Reason }

// Is makes a TokenError match ErrInvalidToken.
func (e *TokenError) Is(target error) bool { return target == ErrInvalidToken }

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

const maxTokenBytes = 8192

// Require serves next only for a bearer token whose identity holds perm.
// It panics when perm is not in the closed set.
func Require(a Authenticator, perm Permission, route string, log *slog.Logger, next http.Handler) http.Handler {
	if !perm.Valid() {
		panic("auth: invalid permission " + string(perm))
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, reason := bearerToken(r.Header.Get("Authorization"))
		if reason != "" {
			log.InfoContext(r.Context(), "auth", "outcome", "invalid_token", "route", route, "reason", reason)
			unauthorized(w)
			return
		}
		id, err := a.Authenticate(r.Context(), token)
		switch {
		case errors.Is(err, ErrUnavailable):
			log.WarnContext(r.Context(), "auth", "outcome", "unavailable", "route", route,
				"operation", "authenticate", "error_class", "unavailable")
			writeError(w, http.StatusServiceUnavailable, `{"error":"auth_unavailable","message":"token validation is unavailable"}`)
			return
		case err != nil:
			reason := "invalid"
			if te, ok := errors.AsType[*TokenError](err); ok {
				reason = te.Reason
			}
			log.InfoContext(r.Context(), "auth", "outcome", "invalid_token", "route", route, "reason", reason)
			unauthorized(w)
			return
		}
		if !id.Has(perm) {
			log.InfoContext(r.Context(), "auth", "outcome", "forbidden", "route", route,
				"subject", id.Subject, "permission", string(perm))
			writeError(w, http.StatusForbidden, `{"error":"forbidden","message":"token lacks the required permission"}`)
			return
		}
		log.InfoContext(r.Context(), "auth", "outcome", "ok", "route", route,
			"subject", id.Subject, "permission", string(perm))
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), identityKey{}, id)))
	})
}

// bearerToken returns the token, or a reason ("missing", "malformed") it is unusable.
func bearerToken(header string) (string, string) {
	if header == "" {
		return "", "missing"
	}
	const scheme = "bearer "
	if len(header) < len(scheme) || !strings.EqualFold(header[:len(scheme)], scheme) {
		return "", "malformed"
	}
	token := header[len(scheme):]
	if token == "" || strings.Contains(token, " ") || len(token) > maxTokenBytes {
		return "", "malformed"
	}
	return token, ""
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	writeError(w, http.StatusUnauthorized, `{"error":"unauthorized","message":"missing or invalid token"}`)
}

func writeError(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body + "\n"))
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
