package auth

import (
	"errors"
	"slices"
	"testing"
)

func TestPermissionSet(t *testing.T) {
	if len(All) != 5 || !slices.IsSorted(All) {
		t.Fatalf("All = %v, want five sorted permissions", All)
	}
	var none Identity
	for _, p := range All {
		if none.Has(p) {
			t.Fatalf("an identity with no permissions claims %q", p)
		}
	}
	id := Identity{Subject: "u", Permissions: []Permission{ChatUse}}
	if !id.Has(ChatUse) || id.Has(MCPRead) {
		t.Fatalf("Has is wrong for %v", id.Permissions)
	}
	var err error = &TokenError{Reason: "expired"}
	if !errors.Is(err, ErrInvalidToken) || errors.Is(err, ErrUnavailable) {
		t.Fatal("TokenError does not match ErrInvalidToken only")
	}
}
