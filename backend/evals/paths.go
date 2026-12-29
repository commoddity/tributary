package evals

import (
	"fmt"
	"path/filepath"
	"strings"
)

// PublicSetDir is the only directory whose sets are safe to report anywhere: it
// holds the neutral set over the public-domain sample corpus.
const PublicSetDir = "backend/evals/sample"

// PrivateOutDir is the only directory a report over a private set may be written
// to. It is gitignored, and `evals.mdc` requires that.
const PrivateOutDir = "backend/evals/out"

// IsPublicSet reports whether a set path belongs to the committed public set.
func IsPublicSet(setPath string) bool {
	if strings.TrimSpace(setPath) == "" {
		return false
	}
	clean := filepath.ToSlash(filepath.Clean(setPath))
	want := strings.Split(PublicSetDir, "/")
	elems := strings.Split(strings.TrimPrefix(clean, "./"), "/")
	for i := 0; i+len(want) <= len(elems); i++ {
		match := true
		for j, w := range want {
			if elems[i+j] != w {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// OutputDir decides where a run may write, and refuses the rest.
func OutputDir(setPath, out string) (string, error) {
	if IsPublicSet(setPath) {
		if strings.TrimSpace(out) == "" {
			return PrivateOutDir, nil
		}
		return out, nil
	}
	if strings.TrimSpace(out) == "" {
		return PrivateOutDir, nil
	}
	if !withinDir(out, PrivateOutDir) {
		return "", fmt.Errorf(
			"evals: a set outside %s is private, so its report may only be written under %s (asked for %q)",
			PublicSetDir, PrivateOutDir, out)
	}
	return out, nil
}

// withinDir reports whether path lies inside dir. Both are cleaned first so `..`
// and a trailing slash cannot climb out of the allowed directory.
func withinDir(path, dir string) bool {
	cleanPath := filepath.Clean(path)
	cleanDir := filepath.Clean(dir)
	if cleanPath == cleanDir {
		return true
	}
	if strings.HasPrefix(cleanPath, cleanDir+string(filepath.Separator)) {
		return true
	}
	return containsPathSequence(cleanPath, cleanDir)
}

func containsPathSequence(path, sequence string) bool {
	want := strings.Split(filepath.ToSlash(sequence), "/")
	got := strings.Split(filepath.ToSlash(path), "/")
	if len(want) == 0 || len(got) < len(want) {
		return false
	}
	for start := 0; start+len(want) <= len(got); start++ {
		match := true
		for i := range want {
			if got[start+i] != want[i] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
