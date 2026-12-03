package authtest_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/commoddity/tributary/internal/auth"
	"github.com/commoddity/tributary/internal/auth/authtest"
)

func TestToken(t *testing.T) {
	tests := []struct {
		name      string
		authn     auth.Authenticator
		presented string
		wantErr   bool
		wantPerms []auth.Permission
	}{
		{name: "match", authn: authtest.Token("t", auth.MCPRead, auth.ChatUse), presented: "t", wantPerms: []auth.Permission{auth.ChatUse, auth.MCPRead}},
		{name: "match without permissions", authn: authtest.Token("t"), presented: "t"},
		{name: "wrong", authn: authtest.Token("t", auth.ChatUse), presented: "u", wantErr: true},
		{name: "empty configured", authn: authtest.Token("", auth.ChatUse), presented: "", wantErr: true},
		{name: "dev token grants all", authn: authtest.DevToken("t"), presented: "t", wantPerms: auth.All},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := tt.authn.Authenticate(t.Context(), tt.presented)
			if tt.wantErr {
				if !errors.Is(err, auth.ErrInvalidToken) {
					t.Fatalf("err = %v, want ErrInvalidToken", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if id.Subject != "dev" || !slices.Equal(id.Permissions, tt.wantPerms) {
				t.Fatalf("identity = %+v, want permissions %v", id, tt.wantPerms)
			}
		})
	}
}
