package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/signal"
	"strings"
	"syscall"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/migrations"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/spf13/cobra"
)

func (r *runtime) cmdMigrate() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Apply database migrations",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			code := migrateRun(migrateArgs(cmd), r.opts.Stdout, r.opts.Stderr)
			if code != 0 {
				return &ExitError{Code: code}
			}
			return nil
		},
	}
	cmd.Flags().String("config", "", "config file (env TRIBUTARY_CONFIG, default tributary.yaml)")
	return cmd
}

func migrateArgs(cmd *cobra.Command) []string {
	cfg, _ := cmd.Flags().GetString("config")
	if cfg == "" {
		return nil
	}
	return []string{"--config", cfg}
}

// migrateRun applies embedded migrations. It mirrors the former server migrate command.
func migrateRun(args []string, stdout, stderr io.Writer) int {
	_ = stdout
	var configPath string
	for i := 0; i < len(args); i++ {
		if args[i] == "--config" && i+1 < len(args) {
			configPath = args[i+1]
			i++
		}
	}
	cfg, err := config.Load(config.PathFromFlag(configPath))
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
	dbURL, err := preflightDatabase(ctx, cfg.DatabaseURL)
	if err != nil {
		return fail("unavailable", "database unavailable")
	}
	s, err := store.Open(ctx, dbURL)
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
