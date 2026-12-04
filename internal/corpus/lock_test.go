package corpus

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLockPreventsSecondRun(t *testing.T) {
	dir := t.TempDir()

	first, err := acquireLock(dir)
	if err != nil {
		t.Fatalf("first acquire: %v", err)
	}
	defer first.Release()

	if _, err := acquireLock(dir); !errors.Is(err, ErrStateLocked) {
		t.Fatalf("second acquire err = %v, want ErrStateLocked", err)
	}
}

func TestLockReleasedAllowsNextRun(t *testing.T) {
	dir := t.TempDir()

	first, err := acquireLock(dir)
	if err != nil {
		t.Fatalf("first acquire: %v", err)
	}
	first.Release()

	second, err := acquireLock(dir)
	if err != nil {
		t.Fatalf("acquire after release: %v", err)
	}
	second.Release()
}

func TestLockErrorNamesThePath(t *testing.T) {
	dir := t.TempDir()
	held, err := acquireLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Release()

	_, err = acquireLock(dir)
	if err == nil {
		t.Fatal("want an error")
	}
	if !errors.Is(err, ErrStateLocked) {
		t.Fatalf("err = %v", err)
	}
	if !contains(err.Error(), "state.lock") {
		t.Fatalf("error should name the lock path: %v", err)
	}
}

func testTime() time.Time {
	return time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
}

func TestWatermarkRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if got := loadWatermark(dir); !got.IsZero() {
		t.Fatalf("a fresh directory has no watermark, got %v", got)
	}
	if err := saveWatermark(dir, testTime()); err != nil {
		t.Fatalf("saveWatermark: %v", err)
	}
	if got := loadWatermark(dir); !got.Equal(testTime()) {
		t.Fatalf("watermark = %v, want %v", got, testTime())
	}
}

func TestWatermarkWriteIsAtomic(t *testing.T) {
	dir := t.TempDir()
	if err := saveWatermark(dir, testTime()); err != nil {
		t.Fatal(err)
	}
	// No temp files may survive a successful write.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".tmp" {
			t.Fatalf("temp file left behind: %s", e.Name())
		}
	}
}

func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && findSub(s, sub))
}

func findSub(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
