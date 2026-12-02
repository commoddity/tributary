package store

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestReadyStatus(t *testing.T) {
	undefinedTable := fmt.Errorf("read version: %w", &pgconn.PgError{Code: "42P01"})
	tests := []struct {
		name            string
		pingErr         error
		queryErr        error
		current, target int64
		want            string
	}{
		{name: "applied", current: 1, target: 1, want: "ok"},
		{name: "behind", current: 0, target: 1, want: "migrations_pending"},
		{name: "ahead", current: 2, target: 1, want: "migrations_pending"},
		{name: "no embedded migrations", current: 0, target: 0, want: "migrations_pending"},
		{name: "no version table", queryErr: undefinedTable, target: 1, want: "migrations_pending"},
		{name: "ping failed", pingErr: errors.New("refused"), target: 1, want: "unavailable"},
		{name: "query failed", queryErr: &pgconn.PgError{Code: "57P01"}, target: 1, want: "unavailable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := readyStatus(tt.pingErr, tt.queryErr, tt.current, tt.target); got != tt.want {
				t.Fatalf("readyStatus = %q, want %q", got, tt.want)
			}
		})
	}
}
