package api

import (
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// OpenAPIExcludedRoutes are registered in production but intentionally absent
// from openapi.yaml. The auth family is the browser's sign-in: it is public by
// necessity, it speaks redirects rather than JSON, and it is not part of the
// authenticated product API contract.
var OpenAPIExcludedRoutes = []string{
	"GET /v1/auth/config",
	"GET /v1/auth/login",
	"GET /v1/auth/callback",
	"GET /v1/auth/logout",
	"GET /v1/auth/session",
}

// CheckRoutes reports when the OpenAPI paths and the registered patterns differ.
// Patterns listed in OpenAPIExcludedRoutes are ignored.
func CheckRoutes(spec []byte, patterns []string) error {
	patterns = filterExcluded(patterns)
	var doc struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		return fmt.Errorf("openapi: %w", err)
	}
	specRoutes := make([]string, 0)
	for path, item := range doc.Paths {
		for method := range item {
			if !openapiMethod(method) {
				continue
			}
			specRoutes = append(specRoutes, strings.ToUpper(method)+" "+path)
		}
	}
	slices.Sort(specRoutes)
	got := append([]string{}, patterns...)
	slices.Sort(got)
	if slices.Equal(specRoutes, got) {
		return nil
	}
	return fmt.Errorf("openapi routes %v registered %v", specRoutes, got)
}

func filterExcluded(patterns []string) []string {
	if len(OpenAPIExcludedRoutes) == 0 {
		return patterns
	}
	out := make([]string, 0, len(patterns))
	for _, p := range patterns {
		if slices.Contains(OpenAPIExcludedRoutes, p) {
			continue
		}
		out = append(out, p)
	}
	return out
}

func openapiMethod(method string) bool {
	switch strings.ToLower(method) {
	case "get", "post", "put", "delete", "patch", "head":
		return true
	default:
		return false
	}
}
