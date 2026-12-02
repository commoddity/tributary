package search_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRetrievalConceptPage(t *testing.T) {
	t.Helper()
	raw := retrievalConceptDoc(t)
	for _, needle := range []string{
		"p50_ms=",
		"/v1/search",
		"POST /mcp",
	} {
		if !strings.Contains(raw, needle) {
			t.Fatalf("missing %q in retrieval concept page", needle)
		}
	}
	if !strings.Contains(raw, "50,000") && !strings.Contains(raw, "50000") {
		t.Fatal("missing default scale chunk target mention")
	}
	if !strings.Contains(raw, "TRIBUTARY_SCALE_CHUNKS") {
		t.Fatal("missing TRIBUTARY_SCALE_CHUNKS scale override mention")
	}
	if strings.Contains(raw, "HTTP search API is still absent") {
		t.Fatal("stale HTTP absence sentence")
	}
	if !strings.Contains(raw, "scale_chunks=") {
		t.Fatal("missing scale_chunks latency line")
	}
}

func retrievalConceptDoc(t *testing.T) string {
	t.Helper()
	path := filepath.Join("..", "..", "docs", "src", "content", "docs", "concepts", "retrieval.md")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
