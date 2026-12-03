// Package identity validates access tokens from an Auth0-compatible issuer.
package identity

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/commoddity/tributary/internal/auth"
)

const (
	// maxBodyBytes caps a discovery or JWKS response.
	maxBodyBytes = 1 << 20
	// fetchTimeout bounds one discovery or JWKS request.
	fetchTimeout = 10 * time.Second
	// minModulusBits is the smallest RSA key the cache will load.
	minModulusBits = 2048
)

// keySettings configure a keySet.
type keySettings struct {
	Issuer     string
	CacheTTL   time.Duration
	MinRefresh time.Duration
	Client     *http.Client
	Now        func() time.Time
	Log        *slog.Logger
}

// keySet caches the issuer's signing keys and refreshes them on an unknown kid.
type keySet struct {
	mu       sync.Mutex
	settings keySettings
	jwksURL  string
	keys     map[string]*rsa.PublicKey
	loaded   bool
	fetched  time.Time
	limiter  *rate.Limiter
}

// newKeySetFromSettings returns an empty cache. A zero MinRefresh means no
// rate limit on refresh.
func newKeySetFromSettings(s keySettings) *keySet {
	limit := rate.Inf
	if s.MinRefresh > 0 {
		limit = rate.Every(s.MinRefresh)
	}
	return &keySet{
		settings: s,
		keys:     map[string]*rsa.PublicKey{},
		limiter:  rate.NewLimiter(limit, 1),
	}
}

// key returns the signing key for kid. It refetches when the cached set has
// passed its TTL or when kid is unknown, at most once per refresh interval. A
// successful refresh is authoritative: a kid it drops is gone. When the refresh
// fails, a key we already hold is still served, and with nothing cached the
// lookup fails closed with auth.ErrUnavailable so the caller answers 503.
func (k *keySet) key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	k.mu.Lock()
	defer k.mu.Unlock()

	cached, known := k.keys[kid]
	if known && k.fresh() {
		return cached, nil
	}
	// Unknown kid, or a stale set: refetch once, rate limited.
	refreshErr := error(nil)
	if k.limiter.Allow() {
		refreshErr = k.refreshLocked(ctx)
	}
	if key, ok := k.keys[kid]; ok {
		return key, nil
	}
	if !k.loaded {
		return nil, auth.ErrUnavailable
	}
	if refreshErr != nil {
		// The issuer was unreachable: keep serving a key we already hold.
		if known {
			return cached, nil
		}
		return nil, auth.ErrUnavailable
	}
	return nil, &auth.TokenError{Reason: "unknown_key"}
}

// refresh loads discovery and the key set, bypassing the rate limit. It runs
// once at startup.
func (k *keySet) refresh(ctx context.Context) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.refreshLocked(ctx)
}

// fresh reports whether the cached set is inside its TTL.
func (k *keySet) fresh() bool {
	if !k.loaded || k.settings.CacheTTL <= 0 {
		return k.loaded
	}
	return k.settings.Now().Sub(k.fetched) < k.settings.CacheTTL
}

// refreshLocked fetches discovery (once) and the key set. Any failure leaves
// the previous set in place. k.mu must be held.
func (k *keySet) refreshLocked(ctx context.Context) error {
	if k.jwksURL == "" {
		if err := k.discoverLocked(ctx); err != nil {
			return err
		}
	}
	keys, err := k.fetchLocked(ctx)
	if err != nil {
		return err
	}
	k.keys = keys
	k.loaded = true
	k.fetched = k.settings.Now()
	k.log(ctx, "success", len(keys), "")
	return nil
}

// discoverLocked reads the OIDC document and stores jwks_uri.
func (k *keySet) discoverLocked(ctx context.Context) error {
	url := strings.TrimSuffix(k.settings.Issuer, "/") + "/.well-known/openid-configuration"
	body, err := k.get(ctx, url)
	if err != nil {
		k.log(ctx, "error", 0, "discovery")
		return fmt.Errorf("identity: discovery: %w", err)
	}
	var doc struct {
		Issuer  string `json:"issuer"`
		JWKSURI string `json:"jwks_uri"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		k.log(ctx, "error", 0, "discovery")
		return fmt.Errorf("identity: discovery: %w", err)
	}
	if doc.Issuer != k.settings.Issuer {
		k.log(ctx, "error", 0, "issuer_mismatch")
		return fmt.Errorf("identity: discovery issuer mismatch: got %q, want %q", doc.Issuer, k.settings.Issuer)
	}
	if !strings.HasPrefix(doc.JWKSURI, "https://") {
		k.log(ctx, "error", 0, "discovery")
		return fmt.Errorf("identity: discovery jwks_uri is not https: %q", doc.JWKSURI)
	}
	k.jwksURL = doc.JWKSURI
	return nil
}

// fetchLocked downloads and parses the key set.
func (k *keySet) fetchLocked(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	body, err := k.get(ctx, k.jwksURL)
	if err != nil {
		k.log(ctx, "error", 0, "jwks_fetch")
		return nil, fmt.Errorf("identity: jwks: %w", err)
	}
	var doc struct {
		Keys []json.RawMessage `json:"keys"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		k.log(ctx, "error", 0, "jwks_parse")
		return nil, fmt.Errorf("identity: jwks: %w", err)
	}
	keys := make(map[string]*rsa.PublicKey, len(doc.Keys))
	for _, raw := range doc.Keys {
		kid, key := parseJWK(raw)
		if key != nil {
			keys[kid] = key
		}
	}
	if len(keys) == 0 {
		k.log(ctx, "error", 0, "jwks_parse")
		return nil, errors.New("identity: jwks: no usable keys")
	}
	return keys, nil
}

// get fetches url with the cache's client and a bounded timeout.
func (k *keySet) get(ctx context.Context, url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := k.settings.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBodyBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxBodyBytes {
		return nil, errors.New("body too large")
	}
	return body, nil
}

// parseJWK returns the key id and public key of one entry, or nil when the
// entry is not a usable RS256 signature key.
func parseJWK(raw json.RawMessage) (string, *rsa.PublicKey) {
	var jwk struct {
		Kty string `json:"kty"`
		Use string `json:"use"`
		Alg string `json:"alg"`
		Kid string `json:"kid"`
		N   string `json:"n"`
		E   string `json:"e"`
	}
	if err := json.Unmarshal(raw, &jwk); err != nil {
		return "", nil
	}
	if jwk.Kty != "RSA" || jwk.Kid == "" {
		return "", nil
	}
	if jwk.Use != "" && jwk.Use != "sig" {
		return "", nil
	}
	if jwk.Alg != "" && jwk.Alg != "RS256" {
		return "", nil
	}
	modulus, err := base64.RawURLEncoding.DecodeString(jwk.N)
	if err != nil {
		return "", nil
	}
	exponent, err := base64.RawURLEncoding.DecodeString(jwk.E)
	if err != nil {
		return "", nil
	}
	n := new(big.Int).SetBytes(modulus)
	if n.BitLen() < minModulusBits {
		return "", nil
	}
	e := new(big.Int).SetBytes(exponent)
	if !e.IsInt64() {
		return "", nil
	}
	exp := e.Int64()
	if exp < 3 || exp > 1<<31-1 {
		return "", nil
	}
	return jwk.Kid, &rsa.PublicKey{N: n, E: int(exp)}
}

// log writes one jwks_refresh line. It never logs response bodies.
func (k *keySet) log(ctx context.Context, outcome string, keys int, errorClass string) {
	if k.settings.Log == nil {
		return
	}
	if outcome == "success" {
		k.settings.Log.InfoContext(ctx, "jwks_refresh", "outcome", outcome, "keys", keys)
		return
	}
	k.settings.Log.ErrorContext(ctx, "jwks_refresh", "outcome", outcome,
		"operation", "jwks_refresh", "error_class", errorClass)
}

// discardLogger returns a logger that drops every record.
func discardLogger() *slog.Logger { return slog.New(slog.DiscardHandler) }
