// Output-path policy. A question set outside the repository is private material:
// its questions, and every answer and judgment derived from them, may identify a
// corpus the repository does not own. This file is the enforcement, and the
// private-term scan is only the backstop.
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
//
// The comparison is per path element, not per prefix string: a sibling directory
// named `sampleset` must not be read as `sample`, or a private set placed beside
// the public one would be treated as public and its report written anywhere.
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
//
// A public set may write anywhere the operator names, because publishing its
// results is the point. A private set may write only under PrivateOutDir, and an
// error is the right answer rather than a fallback: silently redirecting would
// hide that the operator expected output in one place and it appeared in another.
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
	return strings.HasPrefix(cleanPath, cleanDir+string(filepath.Separator))
}
