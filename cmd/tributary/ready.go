package main

import (
	"context"

	"github.com/commoddity/tributary/internal/server"
)

type readier interface {
	Ready(ctx context.Context) string
}

type dbCheck struct{ r readier }

func (dbCheck) Name() string                        { return "db" }
func (c dbCheck) Status(ctx context.Context) string { return c.r.Ready(ctx) }

type unavailable string

func (u unavailable) Name() string                { return string(u) }
func (unavailable) Status(context.Context) string { return "unavailable" }

// readyChecks returns the readiness checks for databaseURL. An empty URL is
// not configured and is never opened.
func readyChecks(ctx context.Context, databaseURL string, open func(context.Context, string) (readier, error)) []server.ReadyCheck {
	if databaseURL == "" {
		return []server.ReadyCheck{server.NotConfigured("db")}
	}
	r, err := open(ctx, databaseURL)
	if err != nil {
		return []server.ReadyCheck{unavailable("db")}
	}
	return []server.ReadyCheck{dbCheck{r}}
}
