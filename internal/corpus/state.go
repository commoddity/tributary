package corpus

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// fingerprintOf hashes what decides whether an item must be re-extracted: the
// locator, the extractor identity and its version, and the item's identity.
//
// The extractor name and version are part of the hash on purpose: a parser
// upgrade that changes output, or a switch between a flat and a structured PDF
// path, must count as changed, or a re-run would silently keep the old
// extraction.
func fingerprintOf(item Item) string {
	h := sha256.New()
	locator := item.URL
	if item.Locator == LocatorFile {
		locator = item.File
	}
	_, _ = h.Write([]byte(locator))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(extractorVersion))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(string(item.Kind)))
	return hex.EncodeToString(h.Sum(nil)[:12])
}

// extractorVersion changes whenever an adapter's output changes shape. Bump it
// in the same commit as the adapter change so re-runs pick the new output up.
const extractorVersion = "t40-v1"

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

// insideRepo reports whether path sits inside this repository. It resolves the
// module root once and looks downward from it, rather than walking a candidate
// path up to the filesystem root: an unrelated go.mod anywhere above the temp
// directory (say /tmp/go.mod) would otherwise make every scratch path look like
// a repository.
func insideRepo(path string) bool {
	root, ok := moduleRoot()
	if !ok {
		return false
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// moduleRoot walks up from the working directory to the module root.
func moduleRoot() (string, bool) {
	dir, err := os.Getwd()
	if err != nil {
		return "", false
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}
