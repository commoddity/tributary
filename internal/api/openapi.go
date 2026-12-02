package api

import (
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// CheckRoutes reports when the OpenAPI paths and the registered patterns differ.
func CheckRoutes(spec []byte, patterns []string) error {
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

func openapiMethod(method string) bool {
	switch strings.ToLower(method) {
	case "get", "post", "put", "delete", "patch", "head":
		return true
	default:
		return false
	}
}
