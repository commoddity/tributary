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

// The bug this guards: an export reports an item as changed because its
// updated_at moved, but the locator did not. If the fingerprint ignored the
// version, the importer would skip it and serve a stale document forever.
func TestFingerprintChangesWithSourceVersion(t *testing.T) {
	item := Item{
		Provider: "p", ExternalID: "e", Kind: "article", Locator: LocatorURL,
		URL: "https://example.org/a", UpdatedAt: "2026-12-01T00:00:00Z",
	}
	base := fingerprintOf(item)

	// Same version is still a skip: a re-run over an unchanged corpus is free.
	if fingerprintOf(item) != base {
		t.Fatal("fingerprint is not deterministic")
	}

	newer := item
	newer.UpdatedAt = "2026-12-02T00:00:00Z"
	if fingerprintOf(newer) == base {
		t.Fatal("a newer updated_at must force a re-extract")
	}

	revisioned := item
	revisioned.Revision = "7"
	if fingerprintOf(revisioned) == base {
		t.Fatal("a changed revision must force a re-extract")
	}

	// The state map key already covers provider and external_id, so the hash
	// covers only what changes the extracted output.
	for _, mut := range []func(*Item){
		func(i *Item) { i.Kind = "book" },
		func(i *Item) { i.URL = "https://example.org/b" },
	} {
		changed := item
		mut(&changed)
		if fingerprintOf(changed) == base {
			t.Fatalf("fingerprint ignored a change: %+v", changed)
		}
	}
}
