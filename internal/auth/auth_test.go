package auth

import (
	"context"
	"errors"
	"slices"
	"testing"
)

// TestDevToken covers the fixed-token Authenticator. Header parsing is
// bearerToken's job and is covered by the Require table.
func TestDevToken(t *testing.T) {
	const token = "dev-token-value"
	tests := []struct {
		name       string
		configured string
		presented  string
		wantOK     bool
	}{
		{name: "wrong token", configured: token, presented: "wrong"},
		{name: "unset token", configured: "", presented: token},
		{name: "unset token empty presented", configured: "", presented: ""},
		{name: "empty configured empty presented", configured: "", presented: ""},
		{name: "match", configured: token, presented: token, wantOK: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := NewDevToken(tt.configured).Authenticate(context.Background(), tt.presented)
			if !tt.wantOK {
				if !errors.Is(err, ErrInvalidToken) {
					t.Fatalf("err = %v, want ErrInvalidToken", err)
				}
				if id.Subject != "" || len(id.Permissions) != 0 {
					t.Fatalf("identity = %+v, want the zero identity", id)
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v, want nil", err)
			}
			if id.Subject != "dev" || id.Name != "Development" {
				t.Fatalf("identity = %+v, want the development identity", id)
			}
			if !slices.Equal(id.Permissions, All) {
				t.Fatalf("permissions = %v, want all five", id.Permissions)
			}
		})
	}
}
