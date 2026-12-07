//go:build unix

package corpus

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// The state directory is where the importer's whole idempotency story lives.
// Three files, each with one job:
//
//	state.json      provider\x00external_id -> extraction fingerprint
//	state.lock      an OS lock held for the whole run
//	watermark.json  when the last clean run started
//
// Every file here is derived from the corpus, so the directory lives outside the
// repository by construction: the default is the user cache directory, and a
// path inside the module root is refused.
const (
	stateFileName     = "state.json"
	lockFileName      = "state.lock"
	watermarkFileName = "watermark.json"
)

// ErrStateLocked means another run holds the lock for this state directory.
var ErrStateLocked = errors.New("state directory is locked by another run")

// StateLock is a held lock. Release is idempotent.
type StateLock struct {
	file *os.File
}

// Release drops the lock. The kernel also drops it if the process dies, which
// is why a crash cannot wedge the importer.
func (l *StateLock) Release() {
	if l == nil || l.file == nil {
		return
	}
	locked := l.file
	l.file = nil
	_ = syscall.Flock(int(locked.Fd()), syscall.LOCK_UN)
	_ = locked.Close()
}

// acquireLock takes an exclusive OS lock on <dir>/state.lock.
//
// The lock is an flock on an open descriptor rather than a marker file: a marker
// left behind by a killed process would block every later run forever, and that
// is the classic bug this avoids. The descriptor is kept open for the life of
// the run.
func acquireLock(dir string) (*StateLock, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create state directory: %w", err)
	}
	path := filepath.Join(dir, lockFileName)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open state lock: %w", err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		holder := readHolder(f)
		_ = f.Close()
		if holder != "" {
			return nil, fmt.Errorf("%w: %s held by %s", ErrStateLocked, path, holder)
		}
		return nil, fmt.Errorf("%w: %s", ErrStateLocked, path)
	}
	// Record who holds it, for an operator reading the error.
	if err := f.Truncate(0); err == nil {
		if _, err := f.WriteAt([]byte(fmt.Sprintf("%d\n", os.Getpid())), 0); err == nil {
			_ = f.Sync()
		}
	}
	return &StateLock{file: f}, nil
}

// readHolder returns the pid the lock file names, or empty.
func readHolder(f *os.File) string {
	if _, err := f.Seek(0, 0); err != nil {
		return ""
	}
	buf := make([]byte, 32)
	n, _ := f.Read(buf)
	if n <= 0 {
		return ""
	}
	pid := string(buf[:n])
	for len(pid) > 0 && (pid[len(pid)-1] == '\n' || pid[len(pid)-1] == ' ') {
		pid = pid[:len(pid)-1]
	}
	if pid == "" {
		return ""
	}
	return "pid " + pid
}

// loadWatermark reads the start time of the last clean run. A missing or
// unreadable watermark is the zero time, which makes the next run a full walk.
func loadWatermark(dir string) time.Time {
	raw, err := os.ReadFile(filepath.Join(dir, watermarkFileName))
	if err != nil {
		return time.Time{}
	}
	var onDisk struct {
		LastRunStart string `json:"last_run_start"`
	}
	if err := json.Unmarshal(raw, &onDisk); err != nil || onDisk.LastRunStart == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339Nano, onDisk.LastRunStart)
	if err != nil {
		return time.Time{}
	}
	return t.UTC()
}

// saveWatermark records a clean run's start time atomically.
func saveWatermark(dir string, start time.Time) error {
	payload, err := json.MarshalIndent(struct {
		LastRunStart string `json:"last_run_start"`
	}{LastRunStart: start.UTC().Format(time.RFC3339Nano)}, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(dir, watermarkFileName), payload)
}

// writeAtomic writes payload to path through a temp file in the same directory,
// so a crash leaves either the old file or the new one, never a partial one.
func writeAtomic(path string, payload []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()

	if _, err := tmp.Write(payload); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("replace %s: %w", filepath.Base(path), err)
	}
	return nil
}

// LoadWatermark exposes the watermark for a caller outside this package.
func LoadWatermark(dir string) time.Time { return loadWatermark(dir) }

// cursorFileName is where a batched export walk resumes from. It sits beside the
// resume state because it is the same kind of fact: what this importer has
// already consumed.
const cursorFileName = "cursor.json"

// saveCursor records the export position after a batch. An empty cursor means
// the walk reached the end, which is recorded as an empty value rather than
// deleted, so "finished" and "never started" stay distinguishable.
func saveCursor(dir, cursor string) error {
	payload, err := json.MarshalIndent(struct {
		Cursor string `json:"cursor"`
	}{Cursor: cursor}, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(dir, cursorFileName), payload)
}

// LoadCursor returns the export position to resume from, or empty.
func LoadCursor(dir string) string {
	raw, err := os.ReadFile(filepath.Join(dir, cursorFileName))
	if err != nil {
		return ""
	}
	var onDisk struct {
		Cursor string `json:"cursor"`
	}
	if err := json.Unmarshal(raw, &onDisk); err != nil {
		return ""
	}
	return onDisk.Cursor
}
