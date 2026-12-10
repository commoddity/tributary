package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/corpus"
	"github.com/commoddity/tributary/backend/logx"
)

// importRun executes one import run, or a repeating one in sync mode.
func importRun(ctx context.Context, opts ImportOptions, stdout, stderr io.Writer) int {
	cacheDir, statePath, err := resolvePaths(opts)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 2
	}
	stateDir := filepath.Dir(statePath)

	cfg, err := config.Load(config.PathFromFlag(opts.ConfigPath))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	log := logx.WithComponent(logx.NewHandler(stderr, cfg.LogLevel), "corpus-import")
	fetcher := corpus.NewFetcher(corpus.FetchOptions{})

	// oneRun performs a single walk. In sync mode it sends the previous run's
	// watermark as `since`, so only changed items are returned. A full sweep
	// ignores the watermark and re-reads everything, which is the safety net
	// for an item the export never reported as changed.
	oneRun := func(ctx context.Context, full bool) error {
		startedAt := time.Now()
		since := opts.Since
		if opts.Sync && since.IsZero() && !full {
			since = corpus.LoadWatermark(stateDir)
		}
		// A batched walk continues from where the last batch stopped. A full
		// sweep deliberately starts over, because its purpose is to re-read
		// everything.
		resumeCursor := corpus.LoadCursor(stateDir)
		if full {
			resumeCursor = ""
		}
		res, err := corpus.Run(ctx, corpus.RunOptions{
			ManifestPath: opts.Manifest,
			ExportURL:    opts.Export,
			ServerURL:    opts.ServerURL,
			Token:        opts.Token,
			CacheDir:     cacheDir,
			StatePath:    statePath,
			Fetch:        fetcher,
			Since:        since,
			Until:        opts.Until,
			ExternalID:   opts.ExternalID,
			Kind:         opts.Kind,
			MaxItems:     opts.MaxItems,
			ResumeCursor: resumeCursor,
			Log:          log,
		})
		if err != nil {
			// An interrupted or fatal run still reports what it achieved, so an
			// operator restarting a long import knows where it stopped.
			if ctx.Err() != nil {
				_, _ = fmt.Fprint(stdout, res.Summary())
				log.Info("import", "outcome", "interrupted",
					"created", res.Created, "updated", res.Updated, "unchanged", res.Unchanged,
					"rejected", res.Rejected, "failed", res.Failed, "deleted", res.Deleted,
					"sync", opts.Sync, "full", full,
					"duration", time.Since(startedAt).Round(time.Millisecond).String())
				return err
			}
			log.Error("import", "outcome", "failed", "operation", "import",
				"error_class", "run", "sync", opts.Sync)
			if res.Created+res.Updated+res.Unchanged+res.FailedItems()+res.Deleted > 0 {
				_, _ = fmt.Fprint(stdout, res.Summary())
			}
			return err
		}
		log.Info("import", "outcome", "completed",
			"created", res.Created, "updated", res.Updated, "unchanged", res.Unchanged,
			"rejected", res.Rejected, "failed", res.Failed, "deleted", res.Deleted,
			"sync", opts.Sync, "full", full, "since", since.Format(time.RFC3339),
			"attempted", res.Attempted, "truncated", res.Truncated,
			"duration", time.Since(startedAt).Round(time.Millisecond).String())
		_, _ = fmt.Fprint(stdout, res.Summary())
		if res.FailedItems() > 0 {
			return fmt.Errorf("%d item(s) failed", res.FailedItems())
		}
		return nil
	}

	if !opts.Sync {
		if err := oneRun(ctx, opts.Full); err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
			return 1
		}
		return 0
	}

	log.Info("sync", "outcome", "started",
		"cron", opts.Schedule.Cron, "every", opts.Schedule.Every.String(),
		"full_every", opts.FullEvery.String(), "state", statePath)
	if err := corpus.Sync(ctx, corpus.SyncOptions{
		Schedule:       opts.Schedule,
		RunOnce:        oneRun,
		RunImmediately: opts.RunFirst,
		ImmediateFull:  opts.Full,
		FullEvery:      opts.FullEvery,
		Location:       opts.Location,
	}); err != nil {
		log.Error("sync", "outcome", "failed", "operation", "sync", "error_class", "last_run")
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	log.Info("sync", "outcome", "stopped", "operation", "sync")
	return 0
}

// resolvePaths picks the cache and state locations, defaulting both outside the
// repository. A default that lands in the working tree would put corpus-derived
// state into tracked files, which the importer must never do.
func resolvePaths(opts ImportOptions) (cacheDir, statePath string, err error) {
	cacheDir = opts.CacheDir
	if cacheDir == "" {
		base, derr := os.UserCacheDir()
		if derr != nil {
			return "", "", fmt.Errorf("no cache directory available; pass --cache")
		}
		cacheDir = filepath.Join(base, "tributary-import", "cache")
	}
	statePath = opts.StatePath
	if statePath == "" {
		statePath = filepath.Join(filepath.Dir(cacheDir), "state.json")
	}
	return cacheDir, statePath, nil
}
