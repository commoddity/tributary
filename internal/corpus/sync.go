package corpus

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-co-op/gocron/v2"
)

// Schedule is when a sync run happens. Exactly one of the two forms is set.
//
//	Cron   a crontab expression, five fields (minute hour dom month dow) or six
//	       with a leading seconds field. Timezone may be embedded, for example
//	       "CRON_TZ=Europe/London 0 3 * * *".
//	Every  a plain interval, for an operator who does not think in cron.
type Schedule struct {
	Cron  string
	Every time.Duration
}

// Validate checks the schedule without starting anything. A configuration
// mistake must fail at start-up, not silently never fire.
func (s Schedule) Validate() error {
	switch {
	case s.Cron == "" && s.Every == 0:
		return fmt.Errorf("sync: one of cron or every is required, not neither")
	case s.Cron != "" && s.Every != 0:
		return fmt.Errorf("sync: set either cron or every, not both")
	case s.Every < 0:
		return fmt.Errorf("sync: every must be positive")
	case s.Cron != "":
		if err := validateCrontab(s.Cron); err != nil {
			return fmt.Errorf("sync: invalid cron %q: %w", s.Cron, err)
		}
	}
	return nil
}

// validateCrontab uses gocron's own parser, so the importer and the scheduler
// cannot disagree about what a valid expression is.
func validateCrontab(expr string) error {
	_, withSeconds, err := splitCrontab(expr)
	if err != nil {
		return err
	}
	cron := gocron.NewDefaultCron(withSeconds)
	return cron.IsValid(expr, time.Local, time.Now())
}

// splitCrontab reports whether the expression carries a leading seconds field,
// counting fields outside any TZ= prefix.
func splitCrontab(expr string) (string, bool, error) {
	fields := splitFields(expr)
	// Drop a leading TZ=... token; it is not a schedule field.
	if len(fields) > 0 && hasPrefixFold(fields[0], "TZ=") || len(fields) > 0 && hasPrefixFold(fields[0], "CRON_TZ=") {
		fields = fields[1:]
	}
	switch len(fields) {
	case 5:
		return expr, false, nil
	case 6:
		return expr, true, nil
	case 0:
		return expr, false, fmt.Errorf("empty expression")
	default:
		return expr, false, fmt.Errorf("expected 5 or 6 fields, got %d", len(fields))
	}
}

func splitFields(s string) []string {
	var out []string
	var cur []byte
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ' ', '\t':
			if len(cur) > 0 {
				out = append(out, string(cur))
				cur = cur[:0]
			}
		default:
			cur = append(cur, s[i])
		}
	}
	if len(cur) > 0 {
		out = append(out, string(cur))
	}
	return out
}

func hasPrefixFold(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

// SyncOptions is a repeating import.
type SyncOptions struct {
	Schedule Schedule
	// RunOnce performs one run. full reports whether the caller should ignore
	// the watermark and walk the whole export.
	RunOnce func(ctx context.Context, full bool) error
	// RunImmediately runs once at start before the schedule takes over, so
	// starting a daily job does not wait a day for the first import.
	RunImmediately bool
	// ImmediateFull makes that first run a full sweep. `--full` with a
	// schedule means "walk everything now, then stay incremental", which is
	// the common way to bootstrap a sync without waiting for --full-every.
	ImmediateFull bool
	// FullEvery, when positive, runs one watermark-free full sweep on this
	// interval alongside the incremental schedule. It is the safety net: an
	// item whose updated_at is wrong, or one missed inside a window, is still
	// picked up. Zero disables it.
	FullEvery time.Duration
	// OnStarted is called once the scheduler is live. Tests use it instead of
	// sleeping to know when jobs can fire.
	OnStarted func()
	// Location is the timezone cron expressions evaluate in. Default local.
	Location *time.Location
}

// Sync runs on a cron schedule until the context is cancelled and returns the
// last run's error, so a supervisor exits non-zero when the final run failed.
//
// A failed run never stops the schedule: a transient source outage must not end
// a long-running job. The lock inside Run is what prevents two overlapping runs
// from writing the same state.
func Sync(ctx context.Context, opts SyncOptions) error {
	if opts.RunOnce == nil {
		return fmt.Errorf("sync: no run function")
	}
	if err := opts.Schedule.Validate(); err != nil {
		return err
	}
	if opts.FullEvery < 0 {
		return fmt.Errorf("sync: full interval must be positive")
	}

	var schedulerOpts []gocron.SchedulerOption
	if opts.Location != nil {
		schedulerOpts = append(schedulerOpts, gocron.WithLocation(opts.Location))
	}
	sched, err := gocron.NewScheduler(schedulerOpts...)
	if err != nil {
		return fmt.Errorf("sync: create scheduler: %w", err)
	}
	defer func() { _ = sched.Shutdown() }()

	var lastErr error
	run := func(full bool) {
		if err := opts.RunOnce(ctx, full); err != nil {
			lastErr = err
			return
		}
		lastErr = nil
	}

	def, err := jobDefinition(opts.Schedule)
	if err != nil {
		return err
	}
	if _, err := sched.NewJob(def, gocron.NewTask(func() { run(false) }), gocron.WithContext(ctx)); err != nil {
		return fmt.Errorf("sync: add job: %w", err)
	}
	if opts.FullEvery > 0 {
		if _, err := sched.NewJob(gocron.DurationJob(opts.FullEvery),
			gocron.NewTask(func() { run(true) }), gocron.WithContext(ctx)); err != nil {
			return fmt.Errorf("sync: add full job: %w", err)
		}
	}

	sched.Start()
	if opts.OnStarted != nil {
		opts.OnStarted()
	}

	if opts.RunImmediately {
		run(opts.ImmediateFull)
	}

	<-ctx.Done()
	// A cancelled sync is a clean stop; report only a real run failure.
	return lastErr
}

// jobDefinition maps a Schedule onto a gocron definition.
func jobDefinition(s Schedule) (gocron.JobDefinition, error) {
	if s.Every > 0 {
		return gocron.DurationJob(s.Every), nil
	}
	_, withSeconds, err := splitCrontab(s.Cron)
	if err != nil {
		return nil, fmt.Errorf("sync: %w", err)
	}
	return gocron.CronJob(s.Cron, withSeconds), nil
}
