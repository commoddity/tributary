package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os/signal"
	"syscall"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/skills"
)

func serve(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	configFlag := fs.String("config", "", "config file")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, serveUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary: serve flags: %v\n", err)
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "tributary: serve does not take arguments")
		return 2
	}
	cfg, err := config.Load(config.PathFromFlag(*configFlag))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	handler := logx.NewHandler(stderr, cfg.LogLevel)
	methods, err := skills.Load(cfg.ResearchMethodDirs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	skills.LogLoaded(logx.WithComponent(handler, "skills"), methods)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	var st *store.Store
	checks := readyChecks(ctx, cfg.DatabaseURL, func(ctx context.Context, url string) (readier, error) {
		s, err := store.Open(ctx, url)
		if err != nil {
			return nil, err
		}
		st = s
		return s, nil
	})
	if st != nil {
		defer st.Close()
	}
	srvLog := logx.WithComponent(handler, "server")
	srvLog.Info("database_check", "outcome", "database_check", "status", checks[0].Status(ctx))
	authn, err := newAuthenticator(cfg, logx.WithComponent(handler, "identity"))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	_ = authn.Refresh(ctx)
	srv, err := buildServer(cfg, handler, st, checks, authn)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "tributary: embed: invalid configuration")
		return 1
	}
	if err := srv.Run(ctx); err != nil {
		return 1
	}
	return 0
}

const serveUsage = `Usage: tributary serve [--config PATH]

  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)
`
