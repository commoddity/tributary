// Claim parsing for access tokens.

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
	Email       string   `json:"email"`
	Permissions []string `json:"permissions"`
	Scope       string   `json:"scope"`
	GrantType   string   `json:"gty"`
	Nonce       string   `json:"nonce"`
	ExpiresAt   int64    `json:"exp"`
}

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
func DecodeClaims(token string) (Claims, bool) {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return Claims{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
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
