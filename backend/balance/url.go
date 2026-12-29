// Package balance reads what a provider says is left on an account.
package balance

import "strings"

// Endpoint maps a provider kind and base URL to its balance endpoint. A provider
// with no balance endpoint is reported as unsupported rather than as zero.
func Endpoint(providerKind, baseURL string) (string, bool) {
	base := strings.TrimSuffix(strings.TrimSpace(baseURL), "/")
	switch strings.ToLower(strings.TrimSpace(providerKind)) {
	case "deepseek":
		return "https://api.deepseek.com/user/balance", true
	case "openuncensored", "openai_compatible":
		if base == "" {
			return "", false
		}
		return base + "/credits", true
	}
	return "", false
}
