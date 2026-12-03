package identity

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/time/rate"

	"github.com/golang-jwt/jwt/v5"

	"github.com/commoddity/tributary/internal/auth"
)

const testAudience = "https://api.example.test"

// validatorFixture is a fake issuer plus a validator configured against it.
type validatorFixture struct {
	issuer *fakeIssuer
	key    *rsa.PrivateKey
	kid    string
	now    time.Time
	v      *Validator
}

func newValidatorFixture(t *testing.T) *validatorFixture {
	t.Helper()
	key := rsaOnce()
	f := &validatorFixture{issuer: newFakeIssuer(t), key: key, kid: "k1", now: time.Now()}
	f.issuer.set(jwk(t, f.kid, &key.PublicKey))

	var mu sync.Mutex
	v, err := New(Settings{
		Issuer:   f.issuer.issuer(),
		Audience: testAudience,
		CacheTTL: 10 * time.Minute,
		Leeway:   30 * time.Second,
		Client:   f.issuer.ts.Client(),
		Now: func() time.Time {
			mu.Lock()
			defer mu.Unlock()
			return f.now
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Refresh(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.v = v
	return f
}

// claims returns a valid claim set for the fixture issuer.
func (f *validatorFixture) claims() jwt.MapClaims {
	return jwt.MapClaims{
		"iss": f.issuer.issuer(),
		"aud": testAudience,
		"sub": "user-1",
		"exp": f.now.Add(time.Minute).Unix(),
		"iat": f.now.Unix(),
	}
}

// sign signs claims with the fixture key and kid.
func (f *validatorFixture) sign(t *testing.T, claims jwt.MapClaims, kid string) string {
	t.Helper()
	return signWith(t, claims, kid, f.key)
}

// signWith signs claims with a specific key.
func signWith(t *testing.T, claims jwt.MapClaims, kid string, key *rsa.PrivateKey) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tok.Header["kid"] = kid
	signed, err := tok.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

func TestValidator(t *testing.T) {
	foreign, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	key := rsaOnce()

	tests := []struct {
		name string
		// token builds a token from the fixture, or returns a literal one.
		token           func(t *testing.T, f *validatorFixture) string
		wantSub         string
		wantPerms       []auth.Permission
		wantReason      string
		wantUnavailable bool
	}{
		{
			name: "user token reads permissions and drops unknown ones",
			token: func(t *testing.T, f *validatorFixture) string {
				c := f.claims()
				c["permissions"] = []string{"chat:use", "bogus"}
				return f.sign(t, c, f.kid)
			},
			wantSub:   "user-1",
			wantPerms: []auth.Permission{auth.ChatUse},
		},
		{
			name: "bad signature",
			token: func(t *testing.T, f *validatorFixture) string {
				tok := jwt.NewWithClaims(jwt.SigningMethodRS256, f.claims())
				tok.Header["kid"] = f.kid
				signed, err := tok.SignedString(foreign)
				if err != nil {
					t.Fatal(err)
				}
				return signed
			},
			wantReason: "bad_signature",
		},
		{
			name: "alg none",
			token: func(t *testing.T, f *validatorFixture) string {
				tok := jwt.NewWithClaims(jwt.SigningMethodNone, f.claims())
				tok.Header["kid"] = f.kid
				signed, err := tok.SignedString(jwt.UnsafeAllowNoneSignatureType)
				if err != nil {
					t.Fatal(err)
				}
				return signed
			},
			wantReason: "bad_alg",
		},
		{
			name: "hs256 with the public key as secret",
			token: func(t *testing.T, f *validatorFixture) string {
				der, err := jwtPublicPEM(&key.PublicKey)
				if err != nil {
					t.Fatal(err)
				}
				tok := jwt.NewWithClaims(jwt.SigningMethodHS256, f.claims())
				tok.Header["kid"] = f.kid
				signed, err := tok.SignedString(der)
				if err != nil {
					t.Fatal(err)
				}
				return signed
			},
			wantReason: "bad_alg",
		},
		{
			name: "wrong issuer",
			token: func(t *testing.T, f *validatorFixture) string {
				c := f.claims()
				c["iss"] = "https://other.example.test/"
				return f.sign(t, c, f.kid)
			},
			wantReason: "bad_issuer",
		},
		{
			name: "wrong audience",
			token: func(t *testing.T, f *validatorFixture) string {
				c := f.claims()
				c["aud"] = "https://other.example.test"
				return f.sign(t, c, f.kid)
			},
			wantReason: "bad_audience",
		},
		{
			name: "audience array containing the audience",
			token: func(t *testing.T, f *validatorFixture) string {
				c := f.claims()
				c["aud"] = []string{"https://other.example.test", testAudience}
				return f.sign(t, c, f.kid)
			},
			wantSub: "user-1",
		},
		{
			name: "audience array without the audience",
			token: func(t *testing.T, f *validatorFixture) string {
				c := f.claims()
				c["aud"] = []string{"https://other.example.test"}
				return f.sign(t, c, f.kid)
			},
			wantReason: "bad_audience",
		},
		{
			name: "missing audience",
			token: func(t *testing.T, f *validatorFixture) string {
				c := f.claims()
				delete(c, "aud")
				return f.sign(t, c, f.kid)
			},
			wantReason: "bad_audience",
		},
		{
			name: "expired inside the leeway",
			token: func(t *testing.T, f *validatorFixture) string {
				c := f.claims()
				c["exp"] = f.now.Add(-10 * time.Second).Unix()
				return f.sign(t, c, f.kid)
			},
			wantSub: "user-1",
		},
		{
			name: "expired past the leeway",
			token: func(t *testing.T, f *validatorFixture) string {
				c := f.claims()
				c["exp"] = f.now.Add(-time.Minute).Unix()
				return f.sign(t, c, f.kid)
			},
			wantReason: "expired",
		},
		{
			name: "missing exp",
			token: func(t *testing.T, f *validatorFixture) string {
				c := f.claims()
				delete(c, "exp")
				return f.sign(t, c, f.kid)
			},
			wantReason: "expired",
		},
		{
			name: "not yet valid",
			token: func(t *testing.T, f *validatorFixture) string {
				c := f.claims()
				c["nbf"] = f.now.Add(time.Minute).Unix()
				return f.sign(t, c, f.kid)
			},
			wantReason: "not_yet_valid",
		},
		{
			name: "missing subject",
			token: func(t *testing.T, f *validatorFixture) string {
				c := f.claims()
				delete(c, "sub")
				return f.sign(t, c, f.kid)
			},
			wantReason: "missing_subject",
		},
		{
			name: "user scope grants nothing",
			token: func(t *testing.T, f *validatorFixture) string {
				c := f.claims()
				c["scope"] = "chat:use"
				return f.sign(t, c, f.kid)
			},
			wantSub: "user-1",
		},
		{
			name: "m2m token reads scope",
			token: func(t *testing.T, f *validatorFixture) string {
				c := f.claims()
				c["gty"] = "client-credentials"
				c["scope"] = "mcp:read ingest:write"
				return f.sign(t, c, f.kid)
			},
			wantSub:   "user-1",
			wantPerms: []auth.Permission{auth.IngestWrite, auth.MCPRead},
		},
		{
			name: "m2m token ignores permissions",
			token: func(t *testing.T, f *validatorFixture) string {
				c := f.claims()
				c["gty"] = "client-credentials"
				c["permissions"] = []string{"chat:use"}
				c["scope"] = "mcp:read"
				return f.sign(t, c, f.kid)
			},
			wantSub:   "user-1",
			wantPerms: []auth.Permission{auth.MCPRead},
		},
		{
			name: "token over the length cap",
			token: func(t *testing.T, _ *validatorFixture) string {
				return strings.Repeat("a", 8193)
			},
			wantReason: "malformed",
		},
		{
			name: "not a jwt",
			token: func(t *testing.T, _ *validatorFixture) string {
				return "not.a.jwt"
			},
			wantReason: "malformed",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newValidatorFixture(t)
			id, err := f.v.Authenticate(t.Context(), tt.token(t, f))
			if tt.wantReason != "" {
				if err == nil {
					t.Fatalf("err = nil, want reason %q", tt.wantReason)
				}
				if !errors.Is(err, auth.ErrInvalidToken) {
					t.Fatalf("err = %v, want ErrInvalidToken", err)
				}
				var te *auth.TokenError
				if !errors.As(err, &te) || te.Reason != tt.wantReason {
					t.Fatalf("err = %v, want reason %q", err, tt.wantReason)
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v, want success", err)
			}
			if id.Subject != tt.wantSub {
				t.Fatalf("subject = %q, want %q", id.Subject, tt.wantSub)
			}
			if len(id.Permissions) != len(tt.wantPerms) {
				t.Fatalf("permissions = %v, want %v", id.Permissions, tt.wantPerms)
			}
			for i := range tt.wantPerms {
				if id.Permissions[i] != tt.wantPerms[i] {
					t.Fatalf("permissions = %v, want %v", id.Permissions, tt.wantPerms)
				}
			}
		})
	}
}

func TestValidatorRotation(t *testing.T) {
	key := rsaOnce()
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("unknown kid then added to the set", func(t *testing.T) {
		f := newValidatorFixture(t)
		f.issuer.set(jwk(t, f.kid, &key.PublicKey), jwk(t, "k2", &other.PublicKey))
		f.v.keys.limiter = rate.NewLimiter(rate.Inf, 1)
		if _, err := f.v.Authenticate(t.Context(), signWith(t, f.claims(), "k2", other)); err != nil {
			t.Fatalf("the added key was not used: %v", err)
		}
	})

	t.Run("rotated set drops the old kid", func(t *testing.T) {
		f := newValidatorFixture(t)
		f.issuer.set(jwk(t, "new", &other.PublicKey))
		// Past the cache TTL, so the known kid is refetched and then gone.
		f.now = f.now.Add(11 * time.Minute)
		f.v.keys.limiter = rate.NewLimiter(rate.Inf, 1)
		old := f.sign(t, jwt.MapClaims{
			"iss": f.issuer.issuer(), "aud": testAudience, "sub": "user-1",
			"exp": f.now.Add(time.Minute).Unix(),
		}, f.kid)
		_, err := f.v.Authenticate(t.Context(), old)
		var te *auth.TokenError
		if !errors.As(err, &te) || te.Reason != "unknown_key" {
			t.Fatalf("err = %v, want unknown_key", err)
		}
	})

	t.Run("issuer down with no cache fails closed", func(t *testing.T) {
		key := rsaOnce()
		f := newFakeIssuer(t, jwk(t, "k1", &key.PublicKey))
		f.status = http.StatusInternalServerError
		v, err := New(Settings{
			Issuer: f.issuer(), Audience: testAudience, CacheTTL: 10 * time.Minute,
			Leeway: 30 * time.Second, Client: f.ts.Client(),
		})
		if err != nil {
			t.Fatal(err)
		}
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
			"iss": f.issuer(), "aud": testAudience, "sub": "u",
			"exp": time.Now().Add(time.Minute).Unix(),
		})
		tok.Header["kid"] = "k1"
		signed, err := tok.SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := v.Authenticate(t.Context(), signed); !errors.Is(err, auth.ErrUnavailable) {
			t.Fatalf("err = %v, want ErrUnavailable", err)
		}
	})

	t.Run("issuer down after a good load serves the cached key", func(t *testing.T) {
		f := newValidatorFixture(t)
		tok := f.sign(t, f.claims(), f.kid)
		f.issuer.status = http.StatusInternalServerError
		if _, err := f.v.Authenticate(t.Context(), tok); err != nil {
			t.Fatalf("the cached key was not used: %v", err)
		}
	})
}

func TestNewSettings(t *testing.T) {
	tests := []struct {
		name     string
		settings Settings
	}{
		{name: "no issuer", settings: Settings{Audience: testAudience, Client: http.DefaultClient}},
		{name: "no audience", settings: Settings{Issuer: "https://a.test/", Client: http.DefaultClient}},
		{name: "no client", settings: Settings{Issuer: "https://a.test/", Audience: testAudience}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := New(tt.settings); err == nil {
				t.Fatal("New accepted incomplete settings")
			}
		})
	}
	if _, err := New(Settings{Issuer: "https://a.test/", Audience: testAudience, Client: http.DefaultClient}); err != nil {
		t.Fatalf("New rejected complete settings: %v", err)
	}
}

// jwtPublicPEM renders a public key as PEM, the secret an HS256 confusion
// attack would use.
func jwtPublicPEM(pub *rsa.PublicKey) ([]byte, error) {
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), nil
}
