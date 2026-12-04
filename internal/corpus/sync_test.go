package corpus

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestScheduleValidate(t *testing.T) {
	tests := []struct {
		name    string
		sched   Schedule
		wantErr string
	}{
		{"neither", Schedule{}, "not neither"},
		{"both", Schedule{Cron: "0 3 * * *", Every: time.Hour}, "not both"},
		{"bad cron", Schedule{Cron: "not a cron"}, "invalid cron"},
		{"five fields", Schedule{Cron: "0 3 * * *"}, ""},
		{"six fields", Schedule{Cron: "0 0 3 * * *"}, ""},
		{"with timezone", Schedule{Cron: "CRON_TZ=Europe/London 0 3 * * *"}, ""},
		{"every", Schedule{Every: time.Hour}, ""},
		{"negative every", Schedule{Every: -time.Hour}, "positive"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.sched.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("want an error")
			}
			if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tt.wantErr)) {
				t.Fatalf("err = %q, want mention of %q", err, tt.wantErr)
			}
		})
	}
}

func TestSplitCrontab(t *testing.T) {
	tests := []struct {
		in      string
		seconds bool
	}{
		{"0 3 * * *", false},
		{"0 0 3 * * *", true},
		{"CRON_TZ=Europe/London 0 3 * * *", false},
		{"TZ=UTC 0 0 3 * * *", true},
	}
	for _, tt := range tests {
		_, withSeconds, err := splitCrontab(tt.in)
		if err != nil {
			t.Fatalf("splitCrontab(%q): %v", tt.in, err)
		}
		if withSeconds != tt.seconds {
			t.Fatalf("splitCrontab(%q) seconds = %v, want %v", tt.in, withSeconds, tt.seconds)
		}
	}
}

func TestSyncRunsImmediately(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ran := make(chan struct{}, 1)
	started := make(chan struct{})

	done := make(chan error, 1)
	go func() {
		done <- Sync(ctx, SyncOptions{
			Schedule:       Schedule{Every: time.Hour},
			RunImmediately: true,
			OnStarted:      func() { close(started) },
			RunOnce: func(ctx context.Context, _ bool) error {
				select {
				case ran <- struct{}{}:
				default:
				}
				return nil
			},
		})
	}()

	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("scheduler did not start")
	}
	select {
	case <-ran:
	case <-time.After(2 * time.Second):
		t.Fatal("no immediate run")
	}

	cancel()
	waitDone(t, done)
}

func TestSyncFiresOnCron(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ran := make(chan struct{}, 4)
	started := make(chan struct{})

	done := make(chan error, 1)
	go func() {
		done <- Sync(ctx, SyncOptions{
			Schedule:  Schedule{Cron: "*/1 * * * * *"},
			OnStarted: func() { close(started) },
			RunOnce: func(ctx context.Context, _ bool) error {
				select {
				case ran <- struct{}{}:
				default:
				}
				return nil
			},
		})
	}()

	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("scheduler did not start")
	}
	select {
	case <-ran:
	case <-time.After(5 * time.Second):
		t.Fatal("the cron schedule never fired")
	}

	cancel()
	waitDone(t, done)
}

func TestSyncFailureDoesNotStopTheSchedule(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var calls int
	runs := make(chan int, 8)
	started := make(chan struct{})

	done := make(chan error, 1)
	go func() {
		done <- Sync(ctx, SyncOptions{
			Schedule:  Schedule{Every: 300 * time.Millisecond},
			OnStarted: func() { close(started) },
			RunOnce: func(ctx context.Context, _ bool) error {
				calls++
				runs <- calls
				if calls == 1 {
					return fmt.Errorf("first run failed")
				}
				return nil
			},
		})
	}()

	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("scheduler did not start")
	}
	for i := 0; i < 3; i++ {
		select {
		case <-runs:
		case <-time.After(5 * time.Second):
			t.Fatalf("only %d runs; a failed run stopped the schedule", i)
		}
	}

	cancel()
	waitDone(t, done)
}

func TestSyncCleanStopIsNotAnError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})

	done := make(chan error, 1)
	go func() {
		done <- Sync(ctx, SyncOptions{
			Schedule:  Schedule{Every: time.Hour},
			OnStarted: func() { close(started) },
			RunOnce:   func(ctx context.Context, _ bool) error { return nil },
		})
	}()

	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("scheduler did not start")
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("a cancelled sync is a clean stop, got %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Sync did not return after cancel")
	}
}

func TestSyncRejectsBadSchedule(t *testing.T) {
	err := Sync(context.Background(), SyncOptions{
		Schedule: Schedule{Cron: "nonsense"},
		RunOnce:  func(ctx context.Context, _ bool) error { return nil },
	})
	if err == nil {
		t.Fatal("want a rejected schedule")
	}
}

// The full sweep is the safety net for an item the export never reported as
// changed, so it must be scheduled alongside the incremental job and must be
// distinguishable at the call site.
func TestSyncRunsFullSweepOnItsOwnInterval(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	full := make(chan struct{}, 4)
	started := make(chan struct{})

	done := make(chan error, 1)
	go func() {
		done <- Sync(ctx, SyncOptions{
			Schedule:  Schedule{Every: time.Hour},
			FullEvery: 200 * time.Millisecond,
			OnStarted: func() { close(started) },
			RunOnce: func(_ context.Context, isFull bool) error {
				if isFull {
					select {
					case full <- struct{}{}:
					default:
					}
				}
				return nil
			},
		})
	}()

	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("scheduler did not start")
	}
	select {
	case <-full:
	case <-time.After(5 * time.Second):
		t.Fatal("the full sweep never fired")
	}
	cancel()
	waitDone(t, done)
}

// --full with a schedule must make the startup run a full sweep, not silently
// degrade to a watermark run: that is the only way to bootstrap a sync in one
// command.
func TestSyncImmediateRunCanBeFull(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	got := make(chan bool, 2)
	done := make(chan error, 1)
	go func() {
		done <- Sync(ctx, SyncOptions{
			Schedule:       Schedule{Every: time.Hour},
			RunImmediately: true,
			ImmediateFull:  true,
			RunOnce: func(_ context.Context, full bool) error {
				select {
				case got <- full:
				default:
				}
				return nil
			},
		})
	}()

	select {
	case full := <-got:
		if !full {
			t.Fatal("the startup run was not a full sweep")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no immediate run")
	}
	cancel()
	waitDone(t, done)
}

func TestSyncRejectsNegativeFullInterval(t *testing.T) {
	err := Sync(context.Background(), SyncOptions{
		Schedule:  Schedule{Every: time.Hour},
		FullEvery: -time.Minute,
		RunOnce:   func(ctx context.Context, _ bool) error { return nil },
	})
	if err == nil {
		t.Fatal("want a rejected full interval")
	}
}

// waitDone blocks until Sync returns, so a test never leaks its goroutine.
func waitDone(t *testing.T, done <-chan error) {
	t.Helper()
	select {
	case err := <-done:
		_ = err
	case <-time.After(5 * time.Second):
		t.Fatal("Sync did not return")
	}
}
