package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/identity"
	"github.com/commoddity/tributary/backend/logx"
)

const defaultConnection = "Username-Password-Authentication"

type connectionReader interface {
	Connection(ctx context.Context, name string) (identity.Connection, error)
}

func checkSignUpDisabled(ctx context.Context, reader connectionReader, name string) error {
	conn, err := reader.Connection(ctx, name)
	if err != nil {
		return fmt.Errorf("identity: cannot read connection %q: %w", name, err)
	}
	if !conn.DisableSignUp {
		return fmt.Errorf("identity: connection %q allows public sign-up; disable sign-up on the connection", name)
	}
	return nil
}

func checkStartupSignUp(ctx context.Context, cfg config.Config, handler slog.Handler) error {
	if cfg.ManagementClientID == "" || cfg.ManagementClientSecret == "" {
		return errors.New("identity: cannot verify the auth connection's sign-up setting without the Management API client")
	}
	httpClient, err := identity.NewHTTPClient(cfg.IdentityCAFile)
	if err != nil {
		return fmt.Errorf("identity.ca_file: %w", err)
	}
	mgmt, err := newManagement(cfg, logx.WithComponent(handler, "identity"), httpClient)
	if err != nil {
		return err
	}
	if mgmt == nil {
		return errors.New("identity: Management API client is not configured")
	}
	conn := cfg.IdentityConnection
	if conn == "" {
		conn = defaultConnection
	}
	return checkSignUpDisabled(ctx, mgmt, conn)
}
