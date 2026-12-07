package embed

import (
	"errors"
	"net/url"
	"strings"
)

var errInvalidBaseURL = errors.New("embed: invalid base URL")

// ParseBaseURL validates an embedding base URL that stops at the version
// prefix (for example http://127.0.0.1:11434/v1). The client appends only
// /embeddings. An empty string is unset and returns "". Errors never include
// the URL.
func ParseBaseURL(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	if strings.ContainsAny(raw, "?#") {
		return "", errInvalidBaseURL
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.Opaque != "" {
		return "", errInvalidBaseURL
	}
	base := strings.TrimSuffix(raw, "/")
	if strings.HasSuffix(strings.TrimSuffix(u.Path, "/"), "/embeddings") {
		return "", errInvalidBaseURL
	}
	return base, nil
}
