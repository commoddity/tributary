package corpus

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestMain resolves the repository root from this source file's location, the
// same way the built binary learns it at build time. Without that, a judgement
// made from the caller's working directory would make any scratch path look
// repository-owned.
func TestStatePathInsideRepoRefused(t *testing.T) {
	if repoRoot == "" {
		t.Skip("repository root not resolvable in this build")
	}
	if err := saveState(filepath.Join(repoRoot, "corpus-state.json"), map[string]string{"a": "b"}); err == nil {
		t.Fatal("want a refusal for a state path inside the repository")
	}
}

func TestStatePathOutsideRepoAllowed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := saveState(path, map[string]string{"k": "v"}); err != nil {
		t.Fatalf("saveState: %v", err)
	}
	if got := loadState(path); got["k"] != "v" {
		t.Fatalf("round trip lost the value: %v", got)
	}
}

func TestStateMissingFileIsEmpty(t *testing.T) {
	if got := loadState(filepath.Join(t.TempDir(), "absent.json")); len(got) != 0 {
		t.Fatalf("want an empty state, got %v", got)
	}
}

// TestInsideRepoIndependentOfWorkingDirectory is the regression a real run
// caught: judging a path against the caller's cwd made /tmp look like the repo.
func TestInsideRepoIndependentOfWorkingDirectory(t *testing.T) {
	if repoRoot == "" {
		t.Skip("repository root not resolvable in this build")
	}
	if insideRepo(t.TempDir()) {
		t.Fatal("a temp directory was judged inside the repository")
	}
	if !insideRepo(filepath.Join(repoRoot, "x")) {
		t.Fatal("a path under the repository was not recognised")
	}
}

func TestFingerprintChangesWithLocatorAndKind(t *testing.T) {
	item := Item{Provider: "p", ExternalID: "e", Kind: "article", Locator: LocatorURL, URL: "https://example.org/a"}
	a := fingerprintOf(item)
	if a != fingerprintOf(item) {
		t.Fatal("fingerprint is not deterministic")
	}
	changed := item
	changed.URL = "https://example.org/b"
	if fingerprintOf(changed) == a {
		t.Fatal("a changed locator must change the fingerprint")
	}
	otherKind := item
	otherKind.Kind = "book"
	if fingerprintOf(otherKind) == a {
		t.Fatal("a changed kind must change the fingerprint")
	}
	if strings.TrimSpace(extractorVersion) == "" {
		t.Fatal("extractorVersion must be part of the identity")
	}
}
