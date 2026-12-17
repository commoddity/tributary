package cli

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

func (r *runtime) cmdImport() *cobra.Command {
	importRoot := &cobra.Command{
		Use:   "import",
		Short: "Import a corpus into a running instance",
	}
	importRoot.PersistentFlags().String("config", "", "config file")
	importRoot.PersistentFlags().String("url", "http://127.0.0.1:8080", "ingest API base URL")
	importRoot.PersistentFlags().String("cache", "", "intermediate cache directory")
	importRoot.PersistentFlags().String("state", "", "resume state file")
	importRoot.PersistentFlags().String("kind", "", "kind this run imports")
	importRoot.PersistentFlags().Int("max-items", 0, "import at most this many items (0 = no limit)")
	importRoot.PersistentFlags().Int("concurrency", 1, "how many batches to send to the ingest server at once")

	importRoot.AddCommand(r.importManifest(), r.importExport(), r.importSync())
	return importRoot
}

func (r *runtime) runImport(cmd *cobra.Command, positional, mode string, extra func(*cobra.Command) []string) error {
	opts, code, ok := r.resolveImport(cmd, positional, mode, extra)
	if !ok {
		if code != 0 {
			return &ExitError{Code: code}
		}
		return nil
	}
	if r.opts.ImportRunner != nil {
		if c := r.opts.ImportRunner(opts); c != 0 {
			return &ExitError{Code: c}
		}
		return nil
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if c := importRun(ctx, opts, r.opts.Stdout, r.opts.Stderr); c != 0 {
		return &ExitError{Code: c}
	}
	return nil
}

func (r *runtime) resolveImport(cmd *cobra.Command, positional, mode string, extra func(*cobra.Command) []string) (ImportOptions, int, bool) {
	var argv []string
	flags := cmd.Flags()
	if v, _ := flags.GetString("config"); v != "" {
		argv = append(argv, "--config", v)
	}
	if v, _ := flags.GetString("url"); v != "" {
		argv = append(argv, "--url", v)
	}
	if v, _ := flags.GetString("cache"); v != "" {
		argv = append(argv, "--cache", v)
	}
	if v, _ := flags.GetString("state"); v != "" {
		argv = append(argv, "--state", v)
	}
	if v, _ := flags.GetString("kind"); v != "" {
		argv = append(argv, "--kind", v)
	}
	if v, _ := flags.GetInt("max-items"); v != 0 {
		argv = append(argv, "--max-items", fmt.Sprint(v))
	}
	if v, _ := flags.GetInt("concurrency"); v != 0 {
		argv = append(argv, "--concurrency", fmt.Sprint(v))
	}
	switch mode {
	case "manifest":
		argv = append(argv, "--manifest", positional)
	case "export", "sync":
		argv = append(argv, "--export", positional)
	}
	if extra != nil {
		argv = append(argv, extra(cmd)...)
	}
	return parseFlags(argv, r.opts.Stdout, r.opts.Stderr)
}

func (r *runtime) importManifest() *cobra.Command {
	return &cobra.Command{
		Use:   "manifest <path>",
		Short: "Import a JSONL manifest once",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return r.runImport(cmd, args[0], "manifest", nil)
		},
	}
}

func (r *runtime) importExport() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "export <url>",
		Short: "Walk an export endpoint once",
		Args:  cobra.ExactArgs(1),
	}
	cmd.Flags().String("since", "", "only items changed at or after this RFC 3339 instant")
	cmd.Flags().String("until", "", "only items changed before this RFC 3339 instant")
	cmd.Flags().String("external-id", "", "import exactly one item by external id")
	cmd.Flags().Bool("full", false, "ignore the watermark and walk the whole export")
	cmd.MarkFlagsMutuallyExclusive("external-id", "since", "until", "full")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return r.runImport(cmd, args[0], "export", exportExtraFlags)
	}
	return cmd
}

func (r *runtime) importSync() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sync <url>",
		Short: "Repeat an export walk on a schedule",
		Args:  cobra.ExactArgs(1),
	}
	cmd.Flags().String("cron", "", "crontab expression")
	cmd.Flags().Duration("every", 0, "repeat on this interval")
	cmd.Flags().String("tz", "", "timezone for cron")
	cmd.Flags().Bool("once", true, "run immediately at start, then on schedule")
	cmd.Flags().Bool("full", false, "ignore the watermark on the first run")
	cmd.Flags().Duration("full-every", 0, "also run a full sweep on this interval")
	cmd.Flags().String("since", "", "only items changed at or after this RFC 3339 instant")
	cmd.Flags().String("until", "", "only items changed before this RFC 3339 instant")
	cmd.MarkFlagsMutuallyExclusive("cron", "every")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return r.runImport(cmd, args[0], "sync", syncExtraFlags)
	}
	return cmd
}

func exportExtraFlags(cmd *cobra.Command) []string {
	return changedFlags(cmd, map[string]string{
		"since":       "string",
		"until":       "string",
		"external-id": "string",
		"full":        "bool",
	})
}

func syncExtraFlags(cmd *cobra.Command) []string {
	out := changedFlags(cmd, map[string]string{
		"since":      "string",
		"until":      "string",
		"full":       "bool",
		"cron":       "string",
		"every":      "duration",
		"tz":         "string",
		"full-every": "duration",
	})
	if once, _ := cmd.Flags().GetBool("once"); !once {
		out = append(out, "--once=false")
	}
	return out
}

func changedFlags(cmd *cobra.Command, spec map[string]string) []string {
	var out []string
	for name, typ := range spec {
		f := cmd.Flags().Lookup(name)
		if f == nil || !f.Changed {
			continue
		}
		switch typ {
		case "bool":
			if v, _ := cmd.Flags().GetBool(name); v {
				out = append(out, "--"+name)
			}
		case "duration":
			if v, _ := cmd.Flags().GetDuration(name); v != 0 {
				out = append(out, "--"+name, v.String())
			}
		case "string":
			if v, _ := cmd.Flags().GetString(name); v != "" {
				out = append(out, "--"+name, v)
			}
		}
	}
	return out
}
