package api_test

import (
	"os"
	"strings"
	"testing"
)

func TestSearchPageNamesRoutes(t *testing.T) {
	raw, err := os.ReadFile("../../docs/src/content/docs/reference/search-api.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, needle := range []string{
		"/v1/search",
		"/v1/documents/{id}/content",
		"/v1/expand",
		"/v1/facets",
		"/v1/corpus/stats",
		"quotes_only",
		"/tributary/reference/configuration/",
	} {
		if !strings.Contains(text, needle) {
			t.Fatalf("missing %s", needle)
		}
	}
}

func TestSSEPageNamesRoutes(t *testing.T) {
	raw, err := os.ReadFile("../../docs/src/content/docs/reference/sse.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, needle := range []string{
		"POST /v1/research/{id}/clarify",
		"/v1/conversations",
		"`meta`",
		"`done`",
		": heartbeat",
	} {
		if !strings.Contains(text, needle) {
			t.Fatalf("missing %s", needle)
		}
	}
}
