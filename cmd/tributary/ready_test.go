package main

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type stubReadier string

func (s stubReadier) Ready(context.Context) string { return string(s) }

func TestReadyChecks(t *testing.T) {
	const url = "postgres://tributary:secret-token@127.0.0.1:1/tributary"
	tests := []struct {
		name   string
		url    string
		open   func(context.Context, string) (readier, error)
		want   string
		opened bool
	}{
		{name: "empty url", url: "", want: "not_configured"},
		{
			name: "ok", url: url, want: "ok", opened: true,
			open: func(context.Context, string) (readier, error) { return stubReadier("ok"), nil },
		},
		{
			name: "open error", url: url, want: "unavailable", opened: true,
			open: func(context.Context, string) (readier, error) { return nil, errors.New("open " + url) },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opened := false
			open := func(ctx context.Context, u string) (readier, error) {
				opened = true
				if u != tt.url {
					t.Fatalf("open url = %q, want %q", u, tt.url)
				}
				return tt.open(ctx, u)
			}
			checks := readyChecks(t.Context(), tt.url, open)
			if opened != tt.opened {
				t.Fatalf("opened = %v, want %v", opened, tt.opened)
			}
			if len(checks) != 1 || checks[0].Name() != "db" {
				t.Fatalf("checks = %v, want one check named db", checks)
			}
			got := checks[0].Status(t.Context())
			if got != tt.want {
				t.Fatalf("status = %q, want %q", got, tt.want)
			}
			if strings.Contains(got, "secret-token") || strings.Contains(got, "127.0.0.1") {
				t.Fatalf("status %q contains the database url", got)
			}
		})
	}
}
