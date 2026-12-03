package identity

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/commoddity/tributary/internal/auth"
)

// b64 is the JWKS base64url encoding without padding.
func b64(v []byte) string { return base64.RawURLEncoding.EncodeToString(v) }

// testKey caches one RSA key per package: generating them is slow.
var rsaOnce = sync.OnceValue(func() *rsa.PrivateKey {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	return key
})

// jwk renders a public key as a JWKS entry.
func jwk(t *testing.T, kid string, pub *rsa.PublicKey) map[string]any {
	t.Helper()
	return map[string]any{
		"kty": "RSA",
		"use": "sig",
		"alg": "RS256",
		"kid": kid,
		"n":   b64(pub.N.Bytes()),
		"e":   b64(big.NewInt(int64(pub.E)).Bytes()),
	}
}

// fakeIssuer is an HTTPS OIDC discovery and JWKS endpoint whose key set the
// test can swap. Every fetch is counted.
type fakeIssuer struct {
	ts      *httptest.Server
	mu      sync.Mutex
	entries []map[string]any
	fetches int64
	disc    int64
	jwksURI string
	// discover overrides the discovery document issuer when set.
	discoverIssuer string
	// status overrides the JWKS response status when non-zero.
	status int
}

func newFakeIssuer(t *testing.T, entries ...map[string]any) *fakeIssuer {
	t.Helper()
	f := &fakeIssuer{entries: entries}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&f.disc, 1)
		issuer := f.ts.URL + "/"
		if f.discoverIssuer != "" {
			issuer = f.discoverIssuer
		}
		_ = json.NewEncoder(w).Encode(map[string]string{
			"issuer":   issuer,
			"jwks_uri": f.jwks(),
		})
	})
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, _ *http.Request) {
		f.mu.Lock()
		entries, status := f.entries, f.status
		f.mu.Unlock()
		atomic.AddInt64(&f.fetches, 1)
		if status != 0 {
			w.WriteHeader(status)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": entries})
	})
	f.ts = httptest.NewTLSServer(mux)
	t.Cleanup(f.ts.Close)
	return f
}

// jwks is the URL discovery advertises. A test may point it at another host.
func (f *fakeIssuer) jwks() string {
	if f.jwksURI != "" {
		return f.jwksURI
	}
	return f.ts.URL + "/jwks"
}

// issuer is the value to configure: byte for byte what discovery reports.
func (f *fakeIssuer) issuer() string { return f.ts.URL + "/" }

// set replaces the served key set.
func (f *fakeIssuer) set(entries ...map[string]any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.entries = entries
}

// fetchCount is the number of JWKS fetches served.
func (f *fakeIssuer) fetchCount() int { return int(atomic.LoadInt64(&f.fetches)) }

// discoveryCount is the number of discovery fetches served.
func (f *fakeIssuer) discoveryCount() int { return int(atomic.LoadInt64(&f.disc)) }

// newKeySet returns a keySet pointing at the fake issuer.
func newKeySet(t *testing.T, f *fakeIssuer, mutate func(*keySettings)) *keySet {
	t.Helper()
	settings := keySettings{
		Issuer:     f.issuer(),
		CacheTTL:   10 * time.Minute,
		Client:     f.ts.Client(),
		Now:        func() time.Time { return time.Now() },
		Log:        discardLogger(),
		MinRefresh: 0,
	}
	if mutate != nil {
		mutate(&settings)
	}
	return newKeySetFromSettings(settings)
}

func TestKeySetDiscovery(t *testing.T) {
	key := rsaOnce()
	t.Run("issuer mismatch", func(t *testing.T) {
		// Discovery reports the issuer without the trailing slash.
		f := newFakeIssuer(t, jwk(t, "k1", &key.PublicKey))
		f.discoverIssuer = strings.TrimSuffix(f.issuer(), "/")
		ks := newKeySet(t, f, nil)
		if err := ks.refresh(t.Context()); err == nil {
			t.Fatal("refresh accepted a discovery issuer that differs from the configured one")
		}
		if _, err := ks.key(t.Context(), "k1"); err == nil {
			t.Fatal("key lookup succeeded after a failed discovery")
		}
		if f.fetchCount() != 0 {
			t.Fatalf("fetched %d key sets after a discovery failure", f.fetchCount())
		}
	})

	t.Run("jwks_uri must be https", func(t *testing.T) {
		f := newFakeIssuer(t, jwk(t, "k1", &key.PublicKey))
		f.jwksURI = "http://insecure.test/jwks"
		ks := newKeySet(t, f, nil)
		if err := ks.refresh(t.Context()); err == nil {
			t.Fatal("refresh accepted an http jwks_uri")
		}
	})

	t.Run("discovery is fetched once", func(t *testing.T) {
		f := newFakeIssuer(t, jwk(t, "k1", &key.PublicKey))
		ks := newKeySet(t, f, nil)
		for range 3 {
			if err := ks.refresh(t.Context()); err != nil {
				t.Fatal(err)
			}
		}
		if got := f.discoveryCount(); got != 1 {
			t.Fatalf("discovery fetches = %d, want 1", got)
		}
	})

	t.Run("non-200", func(t *testing.T) {
		f := newFakeIssuer(t, jwk(t, "k1", &key.PublicKey))
		f.status = http.StatusInternalServerError
		ks := newKeySet(t, f, nil)
		if err := ks.refresh(t.Context()); err == nil {
			t.Fatal("refresh accepted a 500")
		}
	})
}

func TestKeySetParsing(t *testing.T) {
	key := rsaOnce()
	weak, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("unusable entries are skipped", func(t *testing.T) {
		f := newFakeIssuer(t,
			map[string]any{"kty": "EC", "kid": "ec", "crv": "P-256", "x": "a", "y": "b"},
			map[string]any{"kty": "RSA", "use": "enc", "kid": "enc", "n": b64(key.N.Bytes()), "e": b64(big.NewInt(int64(key.E)).Bytes())},
			map[string]any{"kty": "RSA", "alg": "HS256", "kid": "hs", "n": b64(key.N.Bytes()), "e": b64(big.NewInt(int64(key.E)).Bytes())},
			map[string]any{"kty": "RSA", "kid": "weak", "n": b64(weak.N.Bytes()), "e": b64(big.NewInt(int64(weak.E)).Bytes())},
			map[string]any{"kty": "RSA", "n": b64(key.N.Bytes()), "e": b64(big.NewInt(int64(key.E)).Bytes())},
			jwk(t, "good", &key.PublicKey),
		)
		ks := newKeySet(t, f, nil)
		if err := ks.refresh(t.Context()); err != nil {
			t.Fatal(err)
		}
		if _, err := ks.key(t.Context(), "good"); err != nil {
			t.Fatalf("the good key was not loaded: %v", err)
		}
		for _, kid := range []string{"ec", "enc", "hs", "weak"} {
			if _, err := ks.key(t.Context(), kid); err == nil {
				t.Fatalf("the unusable key %q was loaded", kid)
			}
		}
		ks.mu.Lock()
		loaded := len(ks.keys)
		ks.mu.Unlock()
		if loaded != 1 {
			t.Fatalf("loaded %d keys, want 1", loaded)
		}
	})

	t.Run("no usable keys keeps the previous set", func(t *testing.T) {
		f := newFakeIssuer(t, jwk(t, "good", &key.PublicKey))
		ks := newKeySet(t, f, nil)
		if err := ks.refresh(t.Context()); err != nil {
			t.Fatal(err)
		}
		f.set(map[string]any{"kty": "EC", "kid": "ec"})
		if err := ks.refresh(t.Context()); err == nil {
			t.Fatal("refresh accepted a set with no usable keys")
		}
		if _, err := ks.key(t.Context(), "good"); err != nil {
			t.Fatalf("the previous key set was lost: %v", err)
		}
	})

	t.Run("oversized body", func(t *testing.T) {
		// The body is valid JSON, so only the size limit can reject it.
		f := newFakeIssuer(t)
		f.ts.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"keys":[],"pad":"` + strings.Repeat("a", maxBodyBytes) + `"}`))
		})
		ks := newKeySet(t, f, nil)
		ks.mu.Lock()
		ks.jwksURL = f.ts.URL + "/jwks"
		ks.mu.Unlock()
		err := ks.refresh(t.Context())
		if err == nil {
			t.Fatal("refresh accepted a body over 1 MiB")
		}
		if !strings.Contains(err.Error(), "too large") {
			t.Fatalf("err = %v, want the size limit", err)
		}
	})
}

func TestKeySetRefreshOnUnknownKid(t *testing.T) {
	key := rsaOnce()
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("unknown kid refreshes once then finds the key", func(t *testing.T) {
		f := newFakeIssuer(t, jwk(t, "k1", &key.PublicKey))
		ks := newKeySet(t, f, nil)
		if err := ks.refresh(t.Context()); err != nil {
			t.Fatal(err)
		}
		base := f.fetchCount()
		f.set(jwk(t, "k1", &key.PublicKey), jwk(t, "k2", &other.PublicKey))
		if _, err := ks.key(t.Context(), "k2"); err != nil {
			t.Fatalf("the key added to the set was not found: %v", err)
		}
		if got := f.fetchCount() - base; got != 1 {
			t.Fatalf("fetches for one unknown kid = %d, want 1", got)
		}
	})

	t.Run("refresh is rate limited", func(t *testing.T) {
		f := newFakeIssuer(t, jwk(t, "k1", &key.PublicKey))
		ks := newKeySet(t, f, func(s *keySettings) { s.MinRefresh = time.Hour })
		if err := ks.refresh(t.Context()); err != nil {
			t.Fatal(err)
		}
		base := f.fetchCount()
		for i := 0; i < 20; i++ {
			if _, err := ks.key(t.Context(), "missing"); err == nil {
				t.Fatal("an unknown kid was accepted")
			}
		}
		if got := f.fetchCount() - base; got > 1 {
			t.Fatalf("fetches for 20 unknown kids = %d, want at most 1", got)
		}
	})

	t.Run("rate limited and unknown is a token error", func(t *testing.T) {
		f := newFakeIssuer(t, jwk(t, "k1", &key.PublicKey))
		ks := newKeySet(t, f, func(s *keySettings) { s.MinRefresh = time.Hour })
		if err := ks.refresh(t.Context()); err != nil {
			t.Fatal(err)
		}
		_, err := ks.key(t.Context(), "missing")
		var te *auth.TokenError
		if !errors.As(err, &te) || te.Reason != "unknown_key" {
			t.Fatalf("err = %v, want a TokenError with reason unknown_key", err)
		}
	})

	t.Run("refresh failure keeps the cached key", func(t *testing.T) {
		f := newFakeIssuer(t, jwk(t, "k1", &key.PublicKey))
		ks := newKeySet(t, f, nil)
		if err := ks.refresh(t.Context()); err != nil {
			t.Fatal(err)
		}
		f.status = http.StatusInternalServerError
		if _, err := ks.key(t.Context(), "k1"); err != nil {
			t.Fatalf("the cached key was not served after a failed refresh: %v", err)
		}
	})

	t.Run("never loaded and unreachable fails closed", func(t *testing.T) {
		f := newFakeIssuer(t, jwk(t, "k1", &key.PublicKey))
		f.status = http.StatusInternalServerError
		ks := newKeySet(t, f, nil)
		_, err := ks.key(t.Context(), "k1")
		if !errors.Is(err, auth.ErrUnavailable) {
			t.Fatalf("err = %v, want ErrUnavailable", err)
		}
	})

	t.Run("ttl expiry refetches a rotated set", func(t *testing.T) {
		f := newFakeIssuer(t, jwk(t, "old", &key.PublicKey))
		now := time.Now()
		var mu sync.Mutex
		ks := newKeySet(t, f, func(s *keySettings) {
			s.CacheTTL = time.Minute
			s.Now = func() time.Time {
				mu.Lock()
				defer mu.Unlock()
				return now
			}
		})
		if err := ks.refresh(t.Context()); err != nil {
			t.Fatal(err)
		}
		f.set(jwk(t, "new", &other.PublicKey))
		mu.Lock()
		now = now.Add(2 * time.Minute)
		mu.Unlock()
		if _, err := ks.key(t.Context(), "new"); err != nil {
			t.Fatalf("the rotated key was not fetched after the TTL: %v", err)
		}
	})
}

func TestNewHTTPClient(t *testing.T) {
	f := newFakeIssuer(t)
	caPath := filepath.Join(t.TempDir(), "ca.pem")
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: f.ts.Certificate().Raw})
	if err := os.WriteFile(caPath, pemBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	t.Run("trusts the configured CA", func(t *testing.T) {
		c, err := NewHTTPClient(caPath)
		if err != nil {
			t.Fatal(err)
		}
		res, err := c.Get(f.ts.URL + "/.well-known/openid-configuration")
		if err != nil {
			t.Fatalf("GET with the configured CA: %v", err)
		}
		_ = res.Body.Close()
	})

	t.Run("a file with no certificate is an error", func(t *testing.T) {
		bad := filepath.Join(t.TempDir(), "bad.pem")
		if err := os.WriteFile(bad, []byte("not a certificate\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := NewHTTPClient(bad); err == nil {
			t.Fatal("NewHTTPClient accepted a file with no certificate")
		}
	})

	t.Run("a missing file is an error", func(t *testing.T) {
		if _, err := NewHTTPClient(filepath.Join(t.TempDir(), "absent.pem")); err == nil {
			t.Fatal("NewHTTPClient accepted a missing file")
		}
	})

	t.Run("empty uses the system pool", func(t *testing.T) {
		c, err := NewHTTPClient("")
		if err != nil {
			t.Fatal(err)
		}
		if c.Transport == nil {
			t.Fatal("NewHTTPClient returned no transport")
		}
	})
}
