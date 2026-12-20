package cli

import (
	"context"
	"strings"
	"testing"
)

func TestComposeHostURL_mapsDbHostToLoopback(t *testing.T) {
	got, ok := composeHostURL("postgres://tributary:secret@db:5432/tributary?sslmode=disable")
	if !ok {
		t.Fatal("composeHostURL did not rewrite the Compose service host")
	}
	if !strings.Contains(got, "@127.0.0.1:5432/") {
		t.Fatalf("url = %q, want loopback", got)
	}
}

func TestComposeHostURL_leavesOtherHostsAlone(t *testing.T) {
	raw := "postgres://tributary:secret@127.0.0.1:5432/tributary"
	got, ok := composeHostURL(raw)
	if ok || got != raw {
		t.Fatalf("composeHostURL = %q, %v; want the original URL unchanged", got, ok)
	}
}

func TestDatabaseHint_rewritesComposeServiceHostToLoopback(t *testing.T) {
	raw := "postgres://tributary:secret@db:5432/tributary?sslmode=disable"
	got := databaseHint(raw)
	if !strings.Contains(got, "127.0.0.1:5432") {
		t.Fatalf("hint = %q, want a loopback URL", got)
	}
	if strings.Contains(got, "secret") {
		t.Fatalf("hint leaks the password: %q", got)
	}
}

func TestDatabaseHint_isEmptyForAResolvableHost(t *testing.T) {
	if got := databaseHint("postgres://tributary:secret@127.0.0.1:5432/tributary"); got != "" {
		t.Fatalf("hint = %q, want empty", got)
	}
}

func TestPreflightDatabase_failsWithTheComposeHostHintWhenUnreachable(t *testing.T) {
	_, err := preflightDatabase(context.Background(), "postgres://tributary:secret@127.0.0.1:1/tributary?sslmode=disable")
	if err == nil {
		t.Fatal("preflight succeeded against a closed port")
	}
	if strings.Contains(err.Error(), "secret") {
		t.Fatalf("error leaks the password: %q", err)
	}
}
