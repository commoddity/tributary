package main

import (
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/config"
)

// identityConfig returns a config with valid identity settings.
func identityConfig() config.Config {
	return config.Config{
		IdentityIssuer:       "https://auth.example.test/",
		IdentityAudience:     "https://api.example.test",
		IdentityJWKSCacheTTL: 10 * time.Minute,
		IdentityLeeway:       30 * time.Second,
	}
}

func TestNewAuthenticator(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*config.Config)
		wantErr []string
	}{
		{
			name:    "no issuer",
			mutate:  func(c *config.Config) { c.IdentityIssuer = "" },
			wantErr: []string{"identity.issuer is not configured"},
		},
		{
			name:    "no audience",
			mutate:  func(c *config.Config) { c.IdentityAudience = "" },
			wantErr: []string{"identity.audience is not configured"},
		},
		{
			name:    "ca file is not a certificate",
			mutate:  func(c *config.Config) { c.IdentityCAFile = "" },
			wantErr: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := identityConfig()
			tt.mutate(&cfg)
			_, err := newAuthenticator(cfg, slog.New(slog.DiscardHandler))
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("err = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("err = nil, want %v", tt.wantErr)
			}
			for _, want := range tt.wantErr {
				if !strings.Contains(err.Error(), want) {
					t.Fatalf("err = %q, want it to contain %q", err, want)
				}
			}
		})
	}

	t.Run("a ca file with no certificate names ca_file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "bad.pem")
		if err := os.WriteFile(path, []byte("not a certificate\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg := identityConfig()
		cfg.IdentityCAFile = path
		_, err := newAuthenticator(cfg, slog.New(slog.DiscardHandler))
		if err == nil || !strings.Contains(err.Error(), "identity.ca_file") {
			t.Fatalf("err = %v, want it to name identity.ca_file", err)
		}
	})
}

// TestServeRequiresIdentity proves the process exits before listening when the
// identity settings are missing.
func TestServeRequiresIdentity(t *testing.T) {
	if os.Getenv("RUN_TRIBUTARY_MAIN") == "1" {
		main()
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=TestServeRequiresIdentity")
	cmd.Env = append(os.Environ(), "RUN_TRIBUTARY_MAIN=1", "TRIBUTARY_CONFIG="+writeConfig(t))
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("exit = %v, output = %s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if got := lines[len(lines)-1]; got != "tributary: identity.issuer is not configured" {
		t.Fatalf("stderr last line = %q, want the issuer refusal", got)
	}
}
