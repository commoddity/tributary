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
	"syscall"
	"time"

	"github.com/commoddity/tributary/internal/config"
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
	}, 0, true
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

The token is TRIBUTARY_AUTH__PUSH_TOKEN and must carry the ingest:write
permission. Exit 0 clean, 1 a failed item, 2 usage or configuration.
`
