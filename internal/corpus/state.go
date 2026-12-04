package corpus

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"strings"
)

// fingerprintOf hashes what decides whether an item must be re-extracted: the
// locator, the extractor identity and its version, the kind, the version the
// source reported, and the source it belongs to.
//
// The extractor name and version are part of the hash on purpose: a parser
// upgrade that changes output, or a switch between a flat and a structured PDF
// path, must count as changed, or a re-run would silently keep the old
// extraction.
//
// The item's own updated_at (or revision) is part too. Without it, an export
// that says "this changed" would be skipped, because the locator did not move,
// and the stored document would stay stale forever. That check is what makes
// `since` a bandwidth optimisation rather than the only thing keeping the
// corpus fresh.
//
// The source name is part for the same reason, and it was missing until a real
// corpus exposed it: exports send one provider-wide `source.id` and put the
// publication in `source.name`. When the importer learned to key on the name,
// every already-stored document kept its old fingerprint — so a corrected
// re-import skipped all of them as unchanged and the wrong publication stayed
// in every citation. A field that decides a stored value must be in the hash.
func fingerprintOf(item Item) string {
	h := sha256.New()
	locator := item.URL
	if item.Locator == LocatorFile {
		locator = item.File
	}
	writePart(h, locator)
	writePart(h, extractorVersion)
	writePart(h, string(item.Kind))
	writePart(h, item.Revision)
	writePart(h, item.UpdatedAt)
	writePart(h, strings.TrimSpace(item.Source.Name))
	return hex.EncodeToString(h.Sum(nil)[:12])
}

// writePart feeds one field with a separator, so two adjacent fields cannot
// concatenate into the same hash as a different pair.
func writePart(h hash.Hash, s string) {
	_, _ = h.Write([]byte(s))
	_, _ = h.Write([]byte{0})
}

// extractorVersion changes whenever an adapter's output changes shape. Bump it
// in the same commit as the adapter change so re-runs pick the new output up.
//
// t40-v2: the fetcher decodes a compressed body that arrived without a
// Content-Encoding header, and the gate refuses a binary body. Both change what
// an extraction produces for a page already in the state file, so a re-run must
// re-extract rather than trust the stored fingerprint.
const extractorVersion = "t40-v2"

// loadState reads the resume state. A missing or unreadable file is an empty
// state, not an error: the run then re-extracts, which is merely slower.
func loadState(path string) map[string]string {
	state := map[string]string{}
	if path == "" {
		return state
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return state
	}
	var onDisk struct {
		Items map[string]string `json:"items"`
	}
	if err := json.Unmarshal(raw, &onDisk); err != nil {
		return state
	}
	for k, v := range onDisk.Items {
		state[k] = v
	}
	return state
}

// saveState writes the state atomically. A half-written state file after a
// crash is worse than none, because it would claim work that never landed.
func saveState(path string, state map[string]string) error {
	if path == "" {
		return nil
	}
	if insideRepo(path) {
		return fmt.Errorf("state path %s is inside the repository; keep resume state outside tracked files", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create state directory: %w", err)
	}
	payload, err := json.MarshalIndent(struct {
		Version int               `json:"version"`
		Items   map[string]string `json:"items"`
	}{Version: 1, Items: state}, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".state-*.tmp")
	if err != nil {
		return fmt.Errorf("create state temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()

	if _, err := tmp.Write(payload); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write state: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync state: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close state: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("replace state: %w", err)
	}
	return nil
}

// insideRepo reports whether path sits inside the repository the binary was
// built from.
func insideRepo(path string) bool {
	if repoRoot == "" {
		return false
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(repoRoot, abs)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
