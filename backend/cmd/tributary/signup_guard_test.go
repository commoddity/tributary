package main

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/identity"
)

type fakeConnector struct {
	conn identity.Connection
	err  error
}

func (f fakeConnector) Connection(context.Context, string) (identity.Connection, error) {
	return f.conn, f.err
}

func TestCheckSignUpDisabled(t *testing.T) {
	tests := []struct {
		name    string
		conn    fakeConnector
		wantErr string
	}{
		{
			name: "disabled sign-up passes",
			conn: fakeConnector{conn: identity.Connection{Name: "Username-Password-Authentication", DisableSignUp: true}},
		},
		{
			name:    "enabled sign-up refuses and names the connection",
			conn:    fakeConnector{conn: identity.Connection{Name: "Username-Password-Authentication", DisableSignUp: false}},
			wantErr: "Username-Password-Authentication",
		},
		{
			name:    "unreadable connection refuses",
			conn:    fakeConnector{err: errors.New("boom")},
			wantErr: "Username-Password-Authentication",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkSignUpDisabled(t.Context(), tt.conn, "Username-Password-Authentication")
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("err = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("err = nil, want an error naming %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %q, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestCheckStartupSignUpRequiresManagement(t *testing.T) {
	cfg := config.Config{IdentityIssuer: "https://auth.example.test/", IdentityAudience: "https://api.example.test"}
	if err := checkStartupSignUp(t.Context(), cfg, slog.New(slog.DiscardHandler).Handler()); err == nil {
		t.Fatal("err = nil, want a refusal when the Management API client is not configured")
	}
}
