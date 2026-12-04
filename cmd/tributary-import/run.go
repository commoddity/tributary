package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/commoddity/tributary/internal/corpus"
	"github.com/commoddity/tributary/internal/logx"
)

// importRun executes one import run and reports the outcome.
func importRun(ctx context.Context, opts options, stdout, stderr io.Writer) int {
	cacheDir, statePath, err := resolvePaths(opts)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-import: %v\n", err)
		return 2
	}

	log := logx.WithComponent(logx.NewHandler(stderr, slog.LevelInfo), "corpus-import")
	startedAt := time.Now()

	fetcher := corpus.NewFetcher(corpus.FetchOptions{})
	res, err := corpus.Run(ctx, corpus.RunOptions{
		ManifestPath: opts.Manifest,
		ExportURL:    opts.Export,
		ServerURL:    opts.ServerURL,
		Token:        opts.Token,
		CacheDir:     cacheDir,
		StatePath:    statePath,
		Fetch:        fetcher,
	})
	if err != nil {
		log.Error("import", "outcome", "failed", "operation", "import", "error_class", "run")
		_, _ = fmt.Fprintf(stderr, "tributary-import: %v\n", err)
		return 1
	}

	log.Info("import", "outcome", "completed",
		"created", res.Created, "updated", res.Updated, "unchanged", res.Unchanged,
		"rejected", res.Rejected, "failed", res.Failed,
		"duration", time.Since(startedAt).Round(time.Millisecond).String())

	_, _ = fmt.Fprint(stdout, res.Summary())
	if res.FailedItems() > 0 {
		return 1
	}
	return 0
}

// resolvePaths picks the cache and state locations, defaulting both outside the
// repository. A default that lands in the working tree would put corpus-derived
// state into tracked files, which the importer must never do.
func resolvePaths(opts options) (cacheDir, statePath string, err error) {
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
