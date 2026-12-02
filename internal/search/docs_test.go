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
	if !strings.Contains(raw, "p50_ms=") {
		t.Fatal("missing sample-corpus p50_ms in retrieval concept page")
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
