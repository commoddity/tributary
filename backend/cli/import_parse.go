package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/corpus"
)

// ImportOptions is the resolved import command line.
type ImportOptions struct {
	ConfigPath  string
	ServerURL   string
	Manifest    string
	Export      string
	CacheDir    string
	StatePath   string
	Token       string
	TokenSource corpus.TokenSource
	ExportToken string
	Schedule    corpus.Schedule
	Location    *time.Location
	RunFirst    bool
	Sync        bool
	Full        bool
	FullEvery   time.Duration
	Since       time.Time
	Until       time.Time
	ExternalID  string
	Kind        contract.Kind
	// MaxItems bounds a run to the first N items. A walk stops at N and the
	// next run resumes from the recorded cursor, so a corpus can be imported in
	// reviewable batches instead of one long pass.
	MaxItems    int
	Concurrency int
}

// parseFlags validates the command line and loads config. It returns ok=false
// with an exit code when the invocations cannot proceed.
func parseFlags(args []string, stdout, stderr io.Writer) (ImportOptions, int, bool) {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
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
	concurrencyFlag := fs.Int("concurrency", 1, "how many batches to send to the ingest server at once")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, usage)
			return ImportOptions{}, 0, false
		}
		_, _ = fmt.Fprintf(stderr, "tributary: flags: %v\n", err)
		return ImportOptions{}, 2, false
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "tributary: takes no positional arguments")
		return ImportOptions{}, 2, false
	}

	switch {
	case *manifestFlag == "" && *exportFlag == "":
		_, _ = fmt.Fprintln(stderr, "tributary: one of --manifest or --export is required")
		return ImportOptions{}, 2, false
	case *manifestFlag != "" && *exportFlag != "":
		_, _ = fmt.Fprintln(stderr, "tributary: --manifest and --export are mutually exclusive")
		return ImportOptions{}, 2, false
	}

	schedule := corpus.Schedule{Cron: *cronFlag, Every: *everyFlag}
	sync := *cronFlag != "" || *everyFlag != 0
	if sync {
		if *exportFlag == "" {
			_, _ = fmt.Fprintln(stderr, "tributary: --cron and --every require --export")
			return ImportOptions{}, 2, false
		}
		if err := schedule.Validate(); err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
			return ImportOptions{}, 2, false
		}
	}

	var location *time.Location
	if *tzFlag != "" {
		loc, err := time.LoadLocation(*tzFlag)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: unknown timezone %q\n", *tzFlag)
			return ImportOptions{}, 2, false
		}
		location = loc
	}

	windowed := *sinceFlag != "" || *untilFlag != "" || *externalIDFlag != "" || *fullFlag || *fullEveryFlag != 0
	if windowed && *exportFlag == "" {
		_, _ = fmt.Fprintln(stderr, "tributary: --since, --until, --external-id, --full and --full-every require --export")
		return ImportOptions{}, 2, false
	}
	since, err := parseInstant(*sinceFlag)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: --since: %v\n", err)
		return ImportOptions{}, 2, false
	}
	until, err := parseInstant(*untilFlag)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: --until: %v\n", err)
		return ImportOptions{}, 2, false
	}
	if !since.IsZero() && !until.IsZero() && !until.After(since) {
		_, _ = fmt.Fprintln(stderr, "tributary: --until must be after --since")
		return ImportOptions{}, 2, false
	}
	if *externalIDFlag != "" {
		switch {
		case sync:
			_, _ = fmt.Fprintln(stderr, "tributary: --external-id cannot be combined with a schedule")
			return ImportOptions{}, 2, false
		case !since.IsZero() || !until.IsZero():
			_, _ = fmt.Fprintln(stderr, "tributary: --external-id cannot be combined with --since or --until")
			return ImportOptions{}, 2, false
		case *fullFlag || *fullEveryFlag != 0:
			_, _ = fmt.Fprintln(stderr, "tributary: --external-id already targets one item; drop --full or --full-every")
			return ImportOptions{}, 2, false
		}
	}
	if *fullEveryFlag != 0 {
		if !sync {
			_, _ = fmt.Fprintln(stderr, "tributary: --full-every requires a schedule (--cron or --every)")
			return ImportOptions{}, 2, false
		}
		if *fullEveryFlag < 0 {
			_, _ = fmt.Fprintln(stderr, "tributary: --full-every must be positive")
			return ImportOptions{}, 2, false
		}
	}

	if *concurrencyFlag < 1 || *concurrencyFlag > maxImportConcurrency {
		_, _ = fmt.Fprintf(stderr, "tributary: --concurrency must be between 1 and %d\n", maxImportConcurrency)
		return ImportOptions{}, 2, false
	}

	kind := contract.Kind(strings.TrimSpace(*kindFlag))
	if kind == "" {
		_, _ = fmt.Fprintf(stderr,
			"tributary: --kind is required: an ingest run imports one kind at a time (%s)\n",
			corpus.SupportedKindList())
		return ImportOptions{}, 2, false
	}
	if !corpus.KindSupported(kind) {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", corpus.UnsupportedKindError(kind))
		return ImportOptions{}, 2, false
	}

	cfg, err := config.Load(config.PathFromFlag(*configFlag))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return ImportOptions{}, 1, false
	}
	source, srcErr := pushTokenSource(cfg)
	if srcErr != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", srcErr)
		return ImportOptions{}, 1, false
	}
	if cfg.PushToken == "" && source == nil {
		_, _ = fmt.Fprintln(stderr, "tributary: push token is not configured (TRIBUTARY_AUTH__PUSH_TOKEN)")
		return ImportOptions{}, 2, false
	}
	if *exportFlag != "" && cfg.ExportToken == "" {
		_, _ = fmt.Fprintln(stderr, "tributary: export token is not configured (TRIBUTARY_AUTH__EXPORT_TOKEN)")
		return ImportOptions{}, 2, false
	}

	return ImportOptions{
		ConfigPath:  config.PathFromFlag(*configFlag),
		ServerURL:   *urlFlag,
		Manifest:    *manifestFlag,
		Export:      *exportFlag,
		CacheDir:    *cacheFlag,
		StatePath:   *stateFlag,
		Token:       cfg.PushToken,
		TokenSource: source,
		ExportToken: cfg.ExportToken,
		Schedule:    schedule,
		Location:    location,
		RunFirst:    *onceFlag,
		Sync:        sync,
		Full:        *fullFlag,
		FullEvery:   *fullEveryFlag,
		Since:       since,
		Until:       until,
		ExternalID:  *externalIDFlag,
		Kind:        kind,
		MaxItems:    *maxItemsFlag,
		Concurrency: *concurrencyFlag,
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

const maxImportConcurrency = 8

const usage = `Usage: tributary import (manifest PATH | export URL | sync URL) [flags]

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
  --concurrency N  send up to N extracted batches at once (default 1; max 8)

The ingest token is TRIBUTARY_AUTH__PUSH_TOKEN, or minted and refreshed from
identity.ingest_client_id plus TRIBUTARY_AUTH__CLIENT_SECRET when that variable
is unset. It must carry ingest:write. Export walks also send
TRIBUTARY_AUTH__EXPORT_TOKEN to the export feed. Exit 0 clean, 1 a failed item,
2 usage or configuration.
`
