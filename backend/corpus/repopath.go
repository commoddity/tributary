package corpus

import (
	"runtime"
	"strings"
)

// repoRoot is the module root, resolved from this source file's location at
// build time. It is the directory the package itself lives under, so a state
// path is judged against this repository regardless of where the binary runs.
var repoRoot = resolveRepoRoot()

func resolveRepoRoot() string {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	// backend/corpus/repopath.go -> module root is three cuts up
	// (this file, corpus, backend).
	dir := thisFile
	for i := 0; i < 3; i++ {
		if idx := strings.LastIndexByte(dir, '/'); idx > 0 {
			dir = dir[:idx]
		}
	}
	return dir
}
