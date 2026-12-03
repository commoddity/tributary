package api_test

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestF04WebAppProof(t *testing.T) {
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
