package main

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/config"
)

func validEncodedKey() string {
	raw := make([]byte, 32)
	for i := range raw {
		raw[i] = byte(i + 7)
	}
	return base64.StdEncoding.EncodeToString(raw)
}

func TestCheckStartupKeys(t *testing.T) {
	const dbURL = "postgres://user:pass@127.0.0.1:5432/db?sslmode=disable"
	tests := []struct {
		name    string
		cfg     config.Config
		wantErr string
		notIn   string
		wantNil bool
	}{
		{
			name:    "database without key refuses",
			cfg:     config.Config{DatabaseURL: dbURL},
			wantErr: "TRIBUTARY_KEYS__ENCRYPTION_KEY",
			wantNil: true,
		},
		{
			name:    "database with malformed key refuses without echoing it",
			cfg:     config.Config{DatabaseURL: dbURL, KeysEncryptionKey: "canary-not-really-a-key"},
			wantErr: "TRIBUTARY_KEYS__ENCRYPTION_KEY",
			notIn:   "canary-not-really-a-key",
			wantNil: true,
		},
		{
			name: "database with valid key passes",
			cfg:  config.Config{DatabaseURL: dbURL, KeysEncryptionKey: validEncodedKey()},
		},
		{
			name:    "no database without key passes",
			cfg:     config.Config{},
			wantNil: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kr, err := checkStartupKeys(tt.cfg)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("err = %v, want nil", err)
				}
			} else {
				if err == nil {
					t.Fatalf("err = nil, want an error naming %q", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %q, want it to contain %q", err, tt.wantErr)
				}
				if tt.notIn != "" && strings.Contains(err.Error(), tt.notIn) {
					t.Fatalf("err = %q echoes the secret", err)
				}
			}
			if tt.wantNil && kr != nil {
				t.Fatal("keyring = non-nil, want nil")
			}
			if !tt.wantNil && tt.wantErr == "" && kr == nil {
				t.Fatal("keyring = nil, want a parsed keyring")
			}
		})
	}
}
