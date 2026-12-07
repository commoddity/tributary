package api_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDocsDescribeTheWebApp keeps the user-facing docs honest about how the app is
// served and what the reader offers. It used to be named for the feature that
// delivered the app; that name meant nothing to a reader of this file and made a
// docs assertion look like API coverage.
func TestDocsDescribeTheWebApp(t *testing.T) {
	root := filepath.Join("..", "..")
	tests := []struct {
		name   string
		rel    string
		want   []string
		forbid []string
	}{
		{
			name: "web app page",
			rel:  "docs/src/content/docs/concepts/web-app.md",
			want: []string{
				"http://127.0.0.1:5173/",
				"127.0.0.1:8080",
				"does not serve the UI",
				"display.full_text",
				"quotes_only",
				"tributary.dev.yaml",
				"/search",
				"Play from here",
				"youtube-nocookie",
				"This passage was shortened.",
				"no persistent mini-player",
				"no transcript that follows the playhead",
			},
			forbid: []string{"serve_web_ui", "F04", "T33", "planning/", "does not seek"},
		},
		{
			name: "sidebar",
			rel:  "docs/astro.config.mjs",
			want: []string{"concepts/web-app"},
		},
		{
			name:   "getting started",
			rel:    "docs/src/content/docs/getting-started.md",
			want:   []string{"/tributary/concepts/web-app/"},
			forbid: []string{"serve_web_ui"},
		},
		{
			name:   "readme",
			rel:    "README.md",
			want:   []string{"docs/src/content/docs/concepts/web-app.md"},
			forbid: []string{"serve_web_ui"},
		},
		{
			name: "future",
			rel:  "FUTURE.md",
			want: []string{
				"## F04 — Vue web app",
				"### Persistent mini-player",
				"### Synced read-along transcript",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := readDoc(t, filepath.Join(root, tt.rel))
			for _, sub := range tt.want {
				if !strings.Contains(body, sub) {
					t.Fatalf("missing %q", sub)
				}
			}
			for _, sub := range tt.forbid {
				if strings.Contains(body, sub) {
					t.Fatalf("forbidden %q", sub)
				}
			}
		})
	}
}

// TestDocsDoNotNameTheRetiredServeFlag guards one removed config key across every
// page that could mention it. The flag is gone, so any doc still naming it sends an
// operator looking for something that does not exist.
func TestDocsDoNotNameTheRetiredServeFlag(t *testing.T) {
	root := filepath.Join("..", "..")
	pages := []string{
		filepath.Join(root, "docs", "src", "content", "docs", "getting-started.md"),
		filepath.Join(root, "docs", "src", "content", "docs", "reference", "configuration.md"),
		filepath.Join(root, "README.md"),
	}
	for _, page := range pages {
		body := readDoc(t, page)
		if strings.Contains(body, "serve_web_ui") {
			t.Fatalf("%s still names serve_web_ui", page)
		}
	}
}

// readDoc reads a tracked page as text, for the assertions above.
func readDoc(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// TestGettingStartedNamesTheReader is the one assertion from the former origin
// test that the page sweep above did not cover: a reader arriving at the docs can
// find the reader pane by name.
func TestGettingStartedNamesTheReader(t *testing.T) {
	body := readDoc(t, filepath.Join("..", "..", "docs", "src", "content", "docs", "getting-started.md"))
	for _, sub := range []string{"http://127.0.0.1:5173/", "/read/", "Sign in", "Conversations"} {
		if !strings.Contains(body, sub) {
			t.Fatalf("getting started missing %q", sub)
		}
	}
}
