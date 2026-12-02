package api_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestF03GettingStartedMentionsReader(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "src", "content", "docs", "getting-started.md"))
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	for _, sub := range []string{"/read/", "Access token", "Conversations"} {
		if !strings.Contains(body, sub) {
			t.Fatalf("missing %q", sub)
		}
	}
}
