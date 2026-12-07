// Command tributary is the service binary.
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

	"github.com/commoddity/tributary/backend/buildinfo"
	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/migrations"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/skills"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		_, _ = fmt.Fprintf(stdout, "%s\n\n%s", buildinfo.Version(), usage)
		return 0
	}
	switch args[0] {
	case "version":
		if len(args) != 1 {
			_, _ = fmt.Fprintln(stderr, "tributary: version does not take arguments")
			return 2
		}
		_, _ = fmt.Fprintln(stdout, buildinfo.Version())
		return 0
	case "serve":
		return serve(args[1:], stdout, stderr)
	case "migrate":
		return migrate(args[1:], stdout, stderr)
	case "embed":
		return embedCmd(args[1:], stdout, stderr)
	case "push":
		return pushCmd(args[1:], stdout, stderr)
	case "eval":
		return evalCmd(args[1:], stdout, stderr)
	default:
		_, _ = fmt.Fprintf(stderr, "tributary: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}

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
	// Methods are checked before the database so a bad directory fails startup
	// without opening a connection.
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
	// A failed startup load is logged by the identity component; the
	// validator fails closed per request and retries on the next lookup.
	_ = authn.Refresh(ctx)
	srv, err := buildServer(cfg, handler, st, checks, authn)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: embed: invalid configuration\n")
		return 1
	}
	if err := srv.Run(ctx); err != nil {
		return 1
	}
	return 0
}

func migrate(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("migrate", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	configFlag := fs.String("config", "", "config file")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, migrateUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary: migrate flags: %v\n", err)
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "tributary: migrate does not take arguments")
		return 2
	}
	cfg, err := config.Load(config.PathFromFlag(*configFlag))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	if cfg.DatabaseURL == "" {
		_, _ = fmt.Fprintln(stderr, "tributary: database url is not configured")
		return 1
	}

	log := logx.WithComponent(logx.NewHandler(stderr, cfg.LogLevel), "migrate")
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	fail := func(class, msg string) int {
		log.Error("migrate", "outcome", "failed", "operation", "migrate", "error_class", class)
		_, _ = fmt.Fprintf(stderr, "tributary: migrate: %s\n", msg)
		return 1
	}
	target, err := migrations.Target()
	if err != nil {
		return fail("migrations", "migrations failed: "+err.Error())
	}
	s, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return fail("unavailable", "database unavailable")
	}
	defer s.Close()
	if err := s.Migrate(ctx); err != nil {
		if errors.Is(err, store.ErrUnavailable) {
			return fail("unavailable", "database unavailable")
		}
		return fail("migrations", "migrations failed: "+strings.ReplaceAll(err.Error(), cfg.DatabaseURL, "[database url]"))
	}
	log.Info("migrate", "outcome", "applied", "version", target)
	return 0
}

const usage = `Usage: tributary <command>

Commands:
  serve    start the HTTP service
  migrate  apply database migrations
  push     push documents
  eval     run an evaluation question set
  embed    embedding tools
  version  print the version

Serve flags:
  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)

Migrate flags:
  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)

Push flags:
  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)
  --url URL       ingest API base URL (default http://127.0.0.1:8080)

Embed check flags:
  --config PATH         config file (env TRIBUTARY_CONFIG, default tributary.yaml)
  --local-base-url URL  local embedding base URL
  --local-model ID      local model id
  --bulk-base-url URL   bulk embedding base URL
  --bulk-model ID       bulk model id
`

const serveUsage = `Usage: tributary serve [--config PATH]

  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)
`

const migrateUsage = `Usage: tributary migrate [--config PATH]

  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)
`
