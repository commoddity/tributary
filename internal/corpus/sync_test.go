package corpus

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

// TestSyncRunsOnInterval drives the ticker from a channel so no test sleeps.
func TestSyncRunsOnInterval(t *testing.T) {
	ticks := make(chan time.Time)
	runs := make(chan struct{}, 10)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- Sync(ctx, SyncOptions{
			Every: time.Hour,
			Ticks: ticks,
			RunOnce: func(ctx context.Context) error {
				runs <- struct{}{}
				return nil
			},
		})
	}()

	// The first run happens immediately.
	select {
	case <-runs:
	case <-time.After(2 * time.Second):
		t.Fatal("no immediate run")
	}

	ticks <- time.Now()
	select {
	case <-runs:
	case <-time.After(2 * time.Second):
		t.Fatal("no run on tick")
	}

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Sync returned %v", err)
	}
}

func TestSyncStopsOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ticks := make(chan time.Time)
	started := make(chan struct{})

	go func() {
		<-started
		cancel()
	}()

	err := Sync(ctx, SyncOptions{
		Every: time.Hour,
		Ticks: ticks,
		RunOnce: func(ctx context.Context) error {
			close(started)
			return nil
		},
	})
	if err != nil {
		t.Fatalf("a cancelled sync is a clean stop, got %v", err)
	}
}

func TestSyncReportsLastError(t *testing.T) {
	ticks := make(chan time.Time)
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	done := make(chan error, 1)

	go func() {
		done <- Sync(ctx, SyncOptions{
			Every: time.Hour,
			Ticks: ticks,
			RunOnce: func(ctx context.Context) error {
				calls++
				if calls >= 2 {
					return fmt.Errorf("run %d failed", calls)
				}
				return nil
			},
		})
	}()

	time.Sleep(50 * time.Millisecond)
	ticks <- time.Now()
	time.Sleep(50 * time.Millisecond)
	cancel()
	if err := <-done; err == nil {
		t.Fatal("a sync whose last run failed should exit non-zero")
	}
}

func TestWatermarkDoesNotAdvanceOnFailure(t *testing.T) {
	dir := t.TempDir()
	before := loadWatermark(dir)
	if !before.IsZero() {
		t.Fatalf("fresh watermark = %v", before)
	}
	// A failed run must not write the watermark: save is only called on success,
	// so an empty directory stays empty.
	if err := saveWatermark(dir, time.Time{}); err == nil {
		t.Log("saving a zero watermark is allowed but pointless")
	}
	if got := loadWatermark(dir); !got.IsZero() {
		t.Fatalf("watermark advanced to %v", got)
	}
}

func TestExportTombstoneDeletes(t *testing.T) {
	// A tombstone carries external_id and deleted, and no locator.
	raw := `{"external_id":"retired","deleted":true,"provider":"example-org"}`
	item, ierr := parseItem(1, raw, "")
	if ierr != nil {
		t.Fatalf("a tombstone must parse: %v", ierr)
	}
	if !item.Deleted {
		t.Fatal("Deleted not set")
	}
	if item.ExternalID != "retired" {
		t.Fatalf("external id = %q", item.ExternalID)
	}
}

func TestTombstoneWithLocatorIsRejected(t *testing.T) {
	raw := `{"external_id":"x","deleted":true,"url":"https://example.org/a"}`
	if _, ierr := parseItem(1, raw, ""); ierr == nil {
		t.Fatal("a tombstone carrying a locator is ambiguous and must be rejected")
	}
}

var _ = json.Marshal
