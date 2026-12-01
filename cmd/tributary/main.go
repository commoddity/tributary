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
	"syscall"

	"github.com/commoddity/tributary/internal/auth"
	"github.com/commoddity/tributary/internal/buildinfo"
	"github.com/commoddity/tributary/internal/config"
	"github.com/commoddity/tributary/internal/logx"
	"github.com/commoddity/tributary/internal/server"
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
	case "migrate", "push":
		_, _ = fmt.Fprintf(stderr, "tributary: %s is not implemented\n", args[0])
		return 1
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
	srv := server.New(server.Options{
		Listen:          cfg.HTTPListen,
		ShutdownTimeout: cfg.ShutdownTimeout,
		Handler:         handler,
		Auth:            auth.NewDevToken(cfg.DevToken),
		Ready:           []server.ReadyCheck{server.NotConfigured("db")},
	})
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := srv.Run(ctx); err != nil {
		return 1
	}
	return 0
}

const usage = `Usage: tributary <command>

Commands:
  serve    start the HTTP service
  migrate  apply database migrations
  push     push documents
  version  print the version

Serve flags:
  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)
`

const serveUsage = `Usage: tributary serve [--config PATH]

  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)
`
