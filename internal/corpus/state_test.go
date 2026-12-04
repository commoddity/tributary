package corpus

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStatePathInsideRepoRefused(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	inRepo := filepath.Join(cwd, "corpus-state.json")
	if err := saveState(inRepo, map[string]string{"a": "b"}); err == nil {
		t.Fatal("want a refusal for a state path inside the repository")
	}
}

func TestStatePathOutsideRepoAllowed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := saveState(path, map[string]string{"k": "v"}); err != nil {
		t.Fatalf("saveState: %v", err)
	}
	got := loadState(path)
	if got["k"] != "v" {
		t.Fatalf("round trip lost the value: %v", got)
	}
}

func TestStateMissingFileIsEmpty(t *testing.T) {
	if got := loadState(filepath.Join(t.TempDir(), "absent.json")); len(got) != 0 {
		t.Fatalf("want an empty state, got %v", got)
	}
}

func TestFingerprintChangesWithVersion(t *testing.T) {
	item := Item{Provider: "p", ExternalID: "e", Kind: "article", Locator: LocatorURL, URL: "https://example.org/a"}
	a := fingerprintOf(item)
	b := fingerprintOf(item)
	if a != b {
		t.Fatal("fingerprint is not deterministic")
	}
	other := item
	other.URL = "https://example.org/b"
	if fingerprintOf(other) == a {
		t.Fatal("a changed locator must change the fingerprint")
	}
	other = item
	other.Kind = "book"
	if fingerprintOf(other) == a {
		t.Fatal("a changed kind must change the fingerprint")
	}
}
