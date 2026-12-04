package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeConfig copies the example config into a temp file so config.Load has
// something real to read, matching the push command's tests.
func writeConfig(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../tributary.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "tributary.yaml")
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// setToken points the importer at a token so the flag tests exercise the flag
// logic rather than the config.
func setToken(t *testing.T) {
	t.Helper()
	t.Setenv("TRIBUTARY_AUTH__PUSH_TOKEN", "test-token")
}

func TestImportFlags(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		token    bool
		wantCode int
		wantIn   string
	}{
		{"no source", []string{}, true, 2, "one of --manifest or --export"},
		{"both sources", []string{"--manifest", "m.jsonl", "--export", "https://example.org/x"}, true, 2, "mutually exclusive"},
		{"positional argument", []string{"--manifest", "m.jsonl", "extra"}, true, 2, "no positional"},
		{"missing token", []string{"--manifest", "m.jsonl"}, false, 2, "push token is not configured"},
		{"manifest ok", []string{"--manifest", "m.jsonl"}, true, 0, ""},
		{"export ok", []string{"--export", "https://example.org/export/items"}, true, 0, ""},
		{"cron without export", []string{"--manifest", "m.jsonl", "--cron", "0 3 * * *"}, true, 2, "--export"},
		{"cron and every", []string{"--export", "https://example.org/export/items", "--cron", "0 3 * * *", "--every", "24h"}, true, 2, "either"},
		{"bad cron", []string{"--export", "https://example.org/export/items", "--cron", "not-a-cron"}, true, 2, "cron"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.token {
				setToken(t)
			} else {
				t.Setenv("TRIBUTARY_AUTH__PUSH_TOKEN", "")
			}
			args := append([]string{"--config", writeConfig(t)}, tt.args...)
			var out, errb bytes.Buffer
			opts, code, ok := parseFlags(args, &out, &errb)
			if tt.wantCode == 0 {
				if !ok || code != 0 {
					t.Fatalf("ok=%v code=%d stderr=%s", ok, code, errb.String())
				}
				if opts.Manifest == "" && opts.Export == "" {
					t.Fatal("a source should be set on success")
				}
				return
			}
			if ok {
				t.Fatal("want a rejection")
			}
			if code != tt.wantCode {
				t.Fatalf("code = %d, want %d", code, tt.wantCode)
			}
			if !strings.Contains(errb.String(), tt.wantIn) {
				t.Fatalf("stderr %q does not mention %q", errb.String(), tt.wantIn)
			}
		})
	}
}

func TestImportConfigError(t *testing.T) {
	setToken(t)
	var out, errb bytes.Buffer
	if _, code, ok := parseFlags([]string{"--config", "/nonexistent/tributary.yaml", "--manifest", "m.jsonl"}, &out, &errb); ok || code != 1 {
		t.Fatalf("want a config failure, ok=%v code=%d", ok, code)
	}
}

func TestImportHelp(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"--help"}, &out, &errb); code != 0 {
		t.Fatalf("code = %d", code)
	}
	for _, want := range []string{"--manifest", "--export", "ingest:write"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("usage does not mention %q", want)
		}
	}
}
