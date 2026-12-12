package embed

import (
	"errors"
	"net/url"
	"strings"
)

var errInvalidBaseURL = errors.New("embed: invalid base URL")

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
