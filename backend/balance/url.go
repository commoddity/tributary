// Package balance reads what a provider says is left on an account.
package balance

import "strings"

// Endpoint maps a provider kind and base URL to its balance endpoint. A provider
// with no balance endpoint is reported as unsupported rather than as zero. A
// configured base URL wins over the declared default, so a proxy or a test server
// is reachable without a code change.
func Endpoint(providerKind, baseURL string) (string, bool) {
	base := strings.TrimSuffix(strings.TrimSpace(baseURL), "/")
	switch strings.ToLower(strings.TrimSpace(providerKind)) {
	case "deepseek":
		base = strings.TrimSuffix(base, "/v1")
		if base == "" {
			base = "https://api.deepseek.com"
		}
		return base + "/user/balance", true
	case "openuncensored", "openai_compatible":
		if base == "" {
			return "", false
		}
		return base + "/credits", true
	}
	return "", false
}
