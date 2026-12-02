package rerank

import (
	"errors"
	"net/url"
	"strings"
)

var errInvalidBaseURL = errors.New("rerank: invalid base URL")

// ParseBaseURL checks a Voyage base URL. The client appends /rerank.
// An empty string, a bad URL, or a path ending in /rerank returns
// errInvalidBaseURL. The error does not include the raw value.
func ParseBaseURL(raw string) (string, error) {
	if raw == "" {
		return "", errInvalidBaseURL
	}
	raw = strings.TrimSuffix(raw, "/")
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" {
		return "", errInvalidBaseURL
	}
	if strings.HasSuffix(u.Path, "/rerank") {
		return "", errInvalidBaseURL
	}
	return raw, nil
}
