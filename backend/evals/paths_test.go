package evals_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// TestOutputDir is the guard that keeps a private report out of tracked files.
//
// The dangerous default is the point: the old `--out` value was `evals/out`,
// which is untracked but NOT gitignored, so a private run with no explicit
// directory wrote into the working tree where a `git add` could pick it up.
func TestOutputDir(t *testing.T) {
	const (
		publicSet  = "backend/evals/sample/questions.yaml"
		privateSet = "/home/operator/sets/private.yaml"
		ignoredDir = "backend/evals/out"
	)
	tests := []struct {
		name    string
		setPath string
		out     string
		want    string
		wantErr string
	}{
		{
			name:    "a public set may write to the ignored directory",
			setPath: publicSet,
			out:     ignoredDir,
			want:    ignoredDir,
		},
		{
			name:    "a public set needs no explicit directory",
			setPath: publicSet,
			out:     "",
			want:    ignoredDir,
		},
		{
			name:    "a private set may write to the ignored directory",
			setPath: privateSet,
			out:     ignoredDir,
			want:    ignoredDir,
		},
		{
			name:    "a private set gets the ignored directory by default",
			setPath: privateSet,
			out:     "",
			want:    ignoredDir,
		},
		{
			name:    "a private set may not write into the docs tree",
			setPath: privateSet,
			out:     "docs/src/content/docs",
			wantErr: "private",
		},
		{
			name:    "a private set may not write to the repository root",
			setPath: privateSet,
			out:     ".",
			wantErr: "private",
		},
		{
			name:    "a private set may not use the old unignored default",
			setPath: privateSet,
			out:     "evals/out",
			wantErr: "private",
		},
		{
			name:    "a private set may not escape into a tracked sibling",
			setPath: privateSet,
			out:     "backend/evals/reports",
			wantErr: "private",
		},
		{
			name:    "a public set may write anywhere explicit",
			setPath: publicSet,
			out:     "tmp/eval-report",
			want:    "tmp/eval-report",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := evals.OutputDir(tt.setPath, tt.out)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected an error for out=%q", tt.out)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %q, want it to mention %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("OutputDir: %v", err)
			}
			if filepath.ToSlash(got) != tt.want {
				t.Fatalf("dir = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestIsPublicSet checks the classification the guard depends on, because a set
// wrongly treated as public is the failure that leaks.
func TestIsPublicSet(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"backend/evals/sample/questions.yaml", true},
		{"./backend/evals/sample/questions.yaml", true},
		{"/repo/backend/evals/sample/nested/set.yaml", true},
		{"backend/evals/sample", true},
		{"backend/evals/sampleset/questions.yaml", false},
		{"backend/evals/theory/questions.yaml", false},
		{"/home/operator/private.yaml", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			if got := evals.IsPublicSet(tt.path); got != tt.want {
				t.Fatalf("IsPublicSet(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}
