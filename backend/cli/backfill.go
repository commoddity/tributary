package cli

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/commoddity/tributary/backend/corpus"
	"github.com/spf13/cobra"
)

const (
	maxBackfillConcurrency = 8
	backfillTimeout        = 30 * time.Second
)

// BackfillOptions is the resolved paragraph-backfill command line.
type BackfillOptions struct {
	ConfigPath  string
	ExportURL   string
	Apply       bool
	Concurrency int
	ReportPath  string
	ExpectDocs  int
	FromReport  string
	Fetch       *corpus.Fetcher
	Extract     corpus.ExtractFunc
	HTTPClient  *http.Client
	Retry       corpus.RetryPolicy
	Stderr      io.Writer
}

func (r *runtime) cmdBackfill() *cobra.Command {
	parent := &cobra.Command{
		Use:   "backfill",
		Short: "Idempotently fill additive metadata on stored documents",
	}
	parent.AddCommand(r.backfillParagraphs())
	return parent
}

func (r *runtime) backfillParagraphs() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "paragraphs",
		Short: "Fill sections.paragraph_starts without changing text, chunks, or embeddings",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, code, ok := parseBackfillFlags(cmd, r.opts.Stderr)
			if !ok {
				if code != 0 {
					return &ExitError{Code: code}
				}
				return nil
			}
			ctx, stop := signalContext()
			defer stop()
			if c := backfillRun(ctx, opts, r.opts.Stdout, r.opts.Stderr); c != 0 {
				return &ExitError{Code: c}
			}
			return nil
		},
	}
	flags := cmd.Flags()
	flags.String("config", "", "config file (env TRIBUTARY_CONFIG, default tributary.yaml)")
	flags.String("export", "", "paginated export endpoint used to resolve document locators")
	flags.Bool("apply", false, "write paragraph_starts; without it the run is a dry run")
	flags.Int("concurrency", 1, "bounded fetch/extract workers (1-8)")
	flags.String("report", "", "write a JSON report to this path")
	flags.Int("expect-documents", 0, "require this exact count of documents needing backfill before applying")
	flags.String("from-report", "", "apply only if the dry-run report matches the current plan")
	return cmd
}

func parseBackfillFlags(cmd *cobra.Command, stderr io.Writer) (BackfillOptions, int, bool) {
	flags := cmd.Flags()
	var opts BackfillOptions
	opts.ConfigPath, _ = flags.GetString("config")
	opts.ExportURL, _ = flags.GetString("export")
	opts.Apply, _ = flags.GetBool("apply")
	opts.Concurrency, _ = flags.GetInt("concurrency")
	opts.ReportPath, _ = flags.GetString("report")
	opts.ExpectDocs, _ = flags.GetInt("expect-documents")
	opts.FromReport, _ = flags.GetString("from-report")
	opts.Stderr = stderr
	if opts.Concurrency < 1 || opts.Concurrency > maxBackfillConcurrency {
		_, _ = fmt.Fprintf(stderr, "tributary: --concurrency must be between 1 and %d\n", maxBackfillConcurrency)
		return BackfillOptions{}, 2, false
	}
	if opts.ExpectDocs < 0 {
		_, _ = fmt.Fprintln(stderr, "tributary: --expect-documents must be non-negative")
		return BackfillOptions{}, 2, false
	}
	if opts.Apply && opts.ReportPath == "" {
		_, _ = fmt.Fprintln(stderr, "tributary: --apply requires --report")
		return BackfillOptions{}, 2, false
	}
	if opts.Apply && opts.ExpectDocs == 0 && opts.FromReport == "" {
		_, _ = fmt.Fprintln(stderr, "tributary: --apply requires --expect-documents or --from-report")
		return BackfillOptions{}, 2, false
	}
	return opts, 0, true
}
