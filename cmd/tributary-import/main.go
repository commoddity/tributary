// Command tributary-import imports a corpus into a running Tributary instance.
//
// It is a separate binary from the server on purpose: fetching and extracting
// happen here, so the server keeps its no-fetch property. See
// planning/intents/F06.md.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/commoddity/tributary/internal/config"
	"github.com/commoddity/tributary/internal/contract"
	"github.com/commoddity/tributary/internal/corpus"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		_, _ = fmt.Fprint(stdout, usage)
		return 0
	}

	opts, code, ok := parseFlags(args, stdout, stderr)
	if !ok {
		return code
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	return importRun(ctx, opts, stdout, stderr)
}

// options is the resolved command line.
type options struct {
	ConfigPath string
	ServerURL  string
	Manifest   string
	Export     string
	CacheDir   string
	StatePath  string
	Token      string
	Schedule   corpus.Schedule
	Location   *time.Location
	RunFirst   bool
	Sync       bool
	Full       bool
	FullEvery  time.Duration
	Since      time.Time
	Until      time.Time
	ExternalID string
	Kind       contract.Kind
	// MaxItems bounds a run to the first N items. A walk stops at N and the
	// next run resumes from the recorded cursor, so a corpus can be imported in
	// reviewable batches instead of one long pass.
	MaxItems int
}

// parseFlags validates the command line and loads config. It returns ok=false
// with an exit code when the invocations cannot proceed.
func parseFlags(args []string, stdout, stderr io.Writer) (options, int, bool) {
	fs := flag.NewFlagSet("tributary-import", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	configFlag := fs.String("config", "", "config file")
	urlFlag := fs.String("url", "http://127.0.0.1:8080", "ingest API base URL")
	manifestFlag := fs.String("manifest", "", "JSONL corpus manifest")
	exportFlag := fs.String("export", "", "paginated export endpoint")
	cacheFlag := fs.String("cache", "", "intermediate cache directory")
	stateFlag := fs.String("state", "", "resume state file")
	everyFlag := fs.Duration("every", 0, "repeat on this interval (sync mode)")
	cronFlag := fs.String("cron", "", "crontab expression for sync mode, e.g. \"0 3 * * *\"")
	tzFlag := fs.String("tz", "", "timezone cron expressions evaluate in (default local)")
	onceFlag := fs.Bool("once", true, "run immediately at start, then on schedule")
	fullFlag := fs.Bool("full", false, "ignore the watermark and walk the whole export")
	fullEveryFlag := fs.Duration("full-every", 0, "also run a full watermark-free sweep on this interval")
	sinceFlag := fs.String("since", "", "only items changed at or after this RFC 3339 instant")
	untilFlag := fs.String("until", "", "only items changed before this RFC 3339 instant")
	externalIDFlag := fs.String("external-id", "", "import exactly one item by external id")
	kindFlag := fs.String("kind", "", "the one kind this run imports: "+corpus.SupportedKindList())
	maxItemsFlag := fs.Int("max-items", 0, "import at most this many items, then stop (0 = no limit)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, usage)
			return options{}, 0, false
		}
		_, _ = fmt.Fprintf(stderr, "tributary-import: flags: %v\n", err)
		return options{}, 2, false
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "tributary-import: takes no positional arguments")
		return options{}, 2, false
	}

	// Exactly one source. A manifest and an export are different inputs to the
	// same loader, so accepting both would make precedence unclear.
	switch {
	case *manifestFlag == "" && *exportFlag == "":
		_, _ = fmt.Fprintln(stderr, "tributary-import: one of --manifest or --export is required")
		return options{}, 2, false
	case *manifestFlag != "" && *exportFlag != "":
		_, _ = fmt.Fprintln(stderr, "tributary-import: --manifest and --export are mutually exclusive")
		return options{}, 2, false
	}

	// Sync mode: a scheduled walk of an export. A manifest has no `since`
	// semantics, so it cannot be synced, and a schedule without an export is a
	// usage error rather than a silent single run.
	schedule := corpus.Schedule{Cron: *cronFlag, Every: *everyFlag}
	sync := *cronFlag != "" || *everyFlag != 0
	if sync {
		if *exportFlag == "" {
			_, _ = fmt.Fprintln(stderr, "tributary-import: --cron and --every require --export")
			return options{}, 2, false
		}
		if err := schedule.Validate(); err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary-import: %v\n", err)
			return options{}, 2, false
		}
	}

	var location *time.Location
	if *tzFlag != "" {
		loc, err := time.LoadLocation(*tzFlag)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary-import: unknown timezone %q\n", *tzFlag)
			return options{}, 2, false
		}
		location = loc
	}

	// The window and single-item flags are read-only views of the export, so
	// they only make sense against an export. A manifest is a fixed file, and
	// silently ignoring these flags would look like they had worked.
	windowed := *sinceFlag != "" || *untilFlag != "" || *externalIDFlag != "" || *fullFlag || *fullEveryFlag != 0
	if windowed && *exportFlag == "" {
		_, _ = fmt.Fprintln(stderr, "tributary-import: --since, --until, --external-id, --full and --full-every require --export")
		return options{}, 2, false
	}
	since, err := parseInstant(*sinceFlag)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-import: --since: %v\n", err)
		return options{}, 2, false
	}
	until, err := parseInstant(*untilFlag)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-import: --until: %v\n", err)
		return options{}, 2, false
	}
	if !since.IsZero() && !until.IsZero() && !until.After(since) {
		_, _ = fmt.Fprintln(stderr, "tributary-import: --until must be after --since")
		return options{}, 2, false
	}
	// A single item cannot be paginated, scheduled, or windowed.
	if *externalIDFlag != "" {
		switch {
		case sync:
			_, _ = fmt.Fprintln(stderr, "tributary-import: --external-id cannot be combined with a schedule")
			return options{}, 2, false
		case !since.IsZero() || !until.IsZero():
			_, _ = fmt.Fprintln(stderr, "tributary-import: --external-id cannot be combined with --since or --until")
			return options{}, 2, false
		case *fullFlag || *fullEveryFlag != 0:
			_, _ = fmt.Fprintln(stderr, "tributary-import: --external-id already targets one item; drop --full or --full-every")
			return options{}, 2, false
		}
	}
	if *fullEveryFlag != 0 {
		if !sync {
			_, _ = fmt.Fprintln(stderr, "tributary-import: --full-every requires a schedule (--cron or --every)")
			return options{}, 2, false
		}
		if *fullEveryFlag < 0 {
			_, _ = fmt.Fprintln(stderr, "tributary-import: --full-every must be positive")
			return options{}, 2, false
		}
	}

	// An ingest run is one kind. A missing --kind is a usage error rather than
	// a guess, because inferring the kind from a URL is how an .mp3 becomes an
	// article and a citation points at a page that has no text.
	kind := contract.Kind(strings.TrimSpace(*kindFlag))
	if kind == "" {
		_, _ = fmt.Fprintf(stderr,
			"tributary-import: --kind is required: an ingest run imports one kind at a time (%s)\n",
			corpus.SupportedKindList())
		return options{}, 2, false
	}
	if !corpus.KindSupported(kind) {
		_, _ = fmt.Fprintf(stderr, "tributary-import: %v\n", corpus.UnsupportedKindError(kind))
		return options{}, 2, false
	}

	cfg, err := config.Load(config.PathFromFlag(*configFlag))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-import: %v\n", err)
		return options{}, 1, false
	}
	if cfg.PushToken == "" {
		_, _ = fmt.Fprintln(stderr, "tributary-import: push token is not configured (TRIBUTARY_AUTH__PUSH_TOKEN)")
		return options{}, 2, false
	}

	return options{
		ConfigPath: config.PathFromFlag(*configFlag),
		ServerURL:  *urlFlag,
		Manifest:   *manifestFlag,
		Export:     *exportFlag,
		CacheDir:   *cacheFlag,
		StatePath:  *stateFlag,
		Token:      cfg.PushToken,
		Schedule:   schedule,
		Location:   location,
		RunFirst:   *onceFlag,
		Sync:       sync,
		Full:       *fullFlag,
		FullEvery:  *fullEveryFlag,
		Since:      since,
		Until:      until,
		ExternalID: *externalIDFlag,
		Kind:       kind,
		MaxItems:   *maxItemsFlag,
	}, 0, true
}

// parseInstant reads an RFC 3339 instant, or returns the zero time for empty.
func parseInstant(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("want RFC 3339 such as 2026-12-03T00:00:00Z, got %q", s)
	}
	return t.UTC(), nil
}

const usage = `Usage: tributary-import [--config PATH] (--manifest PATH | --export URL) [flags]

Imports a corpus into a running Tributary instance. Fetching and extraction
happen here; the server never fetches.

Source (exactly one):
  --manifest PATH   JSONL manifest, one item per line
  --export URL      paginated export endpoint

Flags:
  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)
  --url URL       ingest API base URL (default http://127.0.0.1:8080)
  --cache DIR     intermediate cache directory (default: user cache dir)
  --state PATH    resume state file (default: beside the cache)

Sync mode (requires --export):
  --cron EXPR     crontab, 5 fields or 6 with seconds, e.g. "0 3 * * *"
  --every DUR     simple interval instead of a crontab, e.g. 24h
  --tz ZONE       timezone for the crontab (default local)
  --once          run once at start before the schedule (default true)
  --full-every DUR  also run a full sweep on this interval

Export filters:
  --full          ignore the watermark and walk the whole export
  --since TIME    only items changed at or after TIME (RFC 3339)
  --until TIME    only items changed before TIME (RFC 3339)
  --external-id ID  import exactly one item and stop
  --max-items N   import at most N items, then stop; the next run resumes

The token is TRIBUTARY_AUTH__PUSH_TOKEN and must carry the ingest:write
permission. Exit 0 clean, 1 a failed item, 2 usage or configuration.
`
