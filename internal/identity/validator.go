package identity

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/commoddity/tributary/internal/auth"
)

// maxTokenBytes caps the token the validator will parse.
const maxTokenBytes = 8192

// clientCredentials is the grant type a machine-to-machine token reports.
const clientCredentials = "client-credentials"

// Settings configure a Validator.
type Settings struct {
	Issuer     string
	Audience   string
	CacheTTL   time.Duration
	Leeway     time.Duration
	Client     *http.Client
	Now        func() time.Time
	Log        *slog.Logger
	MinRefresh time.Duration
}

// Validator checks access tokens against a discovered JWKS.
type Validator struct {
	issuer   string
	audience string
	leeway   time.Duration
	keys     *keySet
	now      func() time.Time
	parser   *jwt.Parser
}

// New returns a Validator. It errors on an empty issuer or audience, or a nil
// client.
func New(s Settings) (*Validator, error) {
	if s.Issuer == "" {
		return nil, errors.New("identity: issuer is required")
	}
	if s.Audience == "" {
		return nil, errors.New("identity: audience is required")
	}
	if s.Client == nil {
		return nil, errors.New("identity: client is required")
	}
	if s.Now == nil {
		s.Now = time.Now
	}
	if s.Log == nil {
		s.Log = discardLogger()
	}
	return &Validator{
		issuer:   s.Issuer,
		audience: s.Audience,
		leeway:   s.Leeway,
		now:      s.Now,
		keys: newKeySetFromSettings(keySettings{
			Issuer: s.Issuer, CacheTTL: s.CacheTTL, MinRefresh: s.MinRefresh,
			Client: s.Client, Now: s.Now, Log: s.Log,
		}),
		parser: jwt.NewParser(
			jwt.WithValidMethods([]string{"RS256"}),
			jwt.WithIssuer(s.Issuer),
			jwt.WithAudience(s.Audience),
			jwt.WithLeeway(s.Leeway),
			jwt.WithExpirationRequired(),
			jwt.WithTimeFunc(s.Now),
		),
	}, nil
}

// Refresh loads discovery and the key set. A failure is logged but not fatal:
// the validator fails closed per request until the issuer is reachable.
func (v *Validator) Refresh(ctx context.Context) error {
	return v.keys.refresh(ctx)
}

// Authenticate validates token and returns the caller it describes.
func (v *Validator) Authenticate(ctx context.Context, token string) (auth.Identity, error) {
	if len(token) > maxTokenBytes {
		return auth.Identity{}, &auth.TokenError{Reason: "malformed"}
	}
	var (
		claims tokenClaims
		keyErr error
	)
	_, err := v.parser.ParseWithClaims(token, &claims, func(t *jwt.Token) (any, error) {
		kid, ok := t.Header["kid"].(string)
		if !ok || kid == "" {
			keyErr = &auth.TokenError{Reason: "unknown_key"}
			return nil, keyErr
		}
		key, err := v.keys.key(ctx, kid)
		if err != nil {
			keyErr = err
			return nil, err
		}
		return key, nil
	})
	// A key error arrives wrapped in ErrTokenUnverifiable, so check it directly.
	if keyErr != nil {
		return auth.Identity{}, keyErr
	}
	if err != nil {
		return auth.Identity{}, &auth.TokenError{Reason: reasonFor(err)}
	}
	if claims.Subject == "" {
		return auth.Identity{}, &auth.TokenError{Reason: "missing_subject"}
	}
	return auth.Identity{
		Subject:     claims.Subject,
		Permissions: claims.permissions(),
	}, nil
}

// tokenClaims is the subset of an access token this service reads.
type tokenClaims struct {
	jwt.RegisteredClaims
	Permissions []string `json:"permissions"`
	Scope       string   `json:"scope"`
	GrantType   string   `json:"gty"`
}

// permissions applies the claim rule: a client-credentials token reads its
// space-separated scope, every other token reads the permissions array.
// Anything outside the closed set is dropped, and a missing claim yields no
// permissions, which the route helper answers with 403.
func (c tokenClaims) permissions() []auth.Permission {
	var raw []string
	if c.GrantType == clientCredentials {
		raw = strings.Fields(c.Scope)
	} else {
		raw = c.Permissions
	}
	perms := make([]auth.Permission, 0, len(raw))
	for _, r := range raw {
		p := auth.Permission(r)
		if p.Valid() && !slices.Contains(perms, p) {
			perms = append(perms, p)
		}
	}
	slices.Sort(perms)
	return perms
}

// reasonFor maps a jwt error to a fixed, loggable reason. Algorithm failures
// arrive as ErrTokenSignatureInvalid (an invalid alg at parser.go:76) or
// ErrTokenUnverifiable ('none' at none.go:16), so the message decides when the
// sentinel alone is ambiguous.
func reasonFor(err error) string {
	msg := err.Error()
	switch {
	case errors.Is(err, jwt.ErrTokenUnverifiable):
		if strings.Contains(msg, "signing method") || strings.Contains(msg, "signature type") {
			return "bad_alg"
		}
		return "malformed"
	case errors.Is(err, jwt.ErrTokenSignatureInvalid):
		if strings.Contains(msg, "signing method") {
			return "bad_alg"
		}
		return "bad_signature"
	case errors.Is(err, jwt.ErrTokenExpired):
		return "expired"
	case strings.Contains(msg, "exp"):
		// WithExpirationRequired reports a missing exp here.
		return "expired"
	case errors.Is(err, jwt.ErrTokenNotValidYet):
		return "not_yet_valid"
	case errors.Is(err, jwt.ErrTokenInvalidIssuer):
		return "bad_issuer"
	case errors.Is(err, jwt.ErrTokenInvalidAudience):
		return "bad_audience"
	case strings.Contains(msg, "aud"):
		return "bad_audience"
	case errors.Is(err, jwt.ErrTokenMalformed):
		return "malformed"
	}
	return "invalid"
}

// ensure Validator is an auth.Authenticator.
var _ auth.Authenticator = (*Validator)(nil)
