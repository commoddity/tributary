package api_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestF04WebOrigin(t *testing.T) {
	root := filepath.Join("..", "..")
	started := readDoc(t, filepath.Join(root, "docs", "src", "content", "docs", "getting-started.md"))
	for _, sub := range []string{"http://127.0.0.1:5173/", "/read/", "Access token", "Conversations"} {
		if !strings.Contains(started, sub) {
			t.Fatalf("getting started missing %q", sub)
		}
	}
	if strings.Contains(started, "serve_web_ui") {
		t.Fatal("getting started still names serve_web_ui")
	}
	configPage := readDoc(t, filepath.Join(root, "docs", "src", "content", "docs", "reference", "configuration.md"))
	if strings.Contains(configPage, "serve_web_ui") {
		t.Fatal("configuration still names serve_web_ui")
	}
	readme := readDoc(t, filepath.Join(root, "README.md"))
	if strings.Contains(readme, "serve_web_ui") {
		t.Fatal("README still names serve_web_ui")
	}
}

func readDoc(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
