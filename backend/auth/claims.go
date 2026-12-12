// Claim parsing for access tokens.
//
// The permission rule and the JWT payload shape live here because this package
// owns the closed permission set: the validator enforces it and the session
// endpoint reports it for rendering. Keeping one implementation is what stops the
// two from drifting, which they did while each decoded the payload itself.

package auth

import (
	"encoding/base64"
	"encoding/json"
	"slices"
	"strings"
)

// GrantClientCredentials is the grant type a machine-to-machine token reports.
const GrantClientCredentials = "client-credentials"

// Claims is the subset of an access token this service reads.
type Claims struct {
	Subject     string   `json:"sub"`
	Permissions []string `json:"permissions"`
	Scope       string   `json:"scope"`
	GrantType   string   `json:"gty"`
	Nonce       string   `json:"nonce"`
	ExpiresAt   int64    `json:"exp"`
}

// PermissionsFrom applies the claim rule: a client-credentials token reads its
// space-separated scope, every other token reads the permissions array. Anything
// outside the closed set is dropped, and a missing claim yields no permissions,
// which the route helper answers with 403.
func PermissionsFrom(permissions []string, scope, grantType string) []Permission {
	raw := permissions
	if grantType == GrantClientCredentials {
		raw = strings.Fields(scope)
	}
	out := make([]Permission, 0, len(raw))
	for _, r := range raw {
		p := Permission(r)
		if p.Valid() && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return out
}

// DecodeClaims reads a JWT payload WITHOUT verifying its signature.
//
// Only for rendering: `sub` on a session and the permission list the app shell
// shows. Never for an authorization decision — the API verifies every token it
// accepts through the validator, and a route's permission check runs on the
// verified identity, not on the result of this function.
func DecodeClaims(token string) (Claims, bool) {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return Claims{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		// Some encoders pad; RawURLEncoding rejects the padding.
		raw, err = base64.URLEncoding.DecodeString(parts[1])
		if err != nil {
			return Claims{}, false
		}
	}
	var c Claims
	if err := json.Unmarshal(raw, &c); err != nil {
		return Claims{}, false
	}
	return c, true
}
