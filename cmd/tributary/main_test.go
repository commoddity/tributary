package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeConfig copies the example config into a temp dir and returns its path.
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

func TestRun(t *testing.T) {
	const usageText = "Usage: tributary <command>\n\nCommands:\n  serve    start the HTTP service\n  migrate  apply database migrations\n  push     push documents\n  version  print the version\n\nServe flags:\n  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)\n\nMigrate flags:\n  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)\n"
	const help = "dev\n\n" + usageText
	cfg := writeConfig(t)
	tests := []struct {
		name      string
		args      []string
		code      int
		stdout    string
		stderr    string
		stdoutHas string
		stderrHas string
	}{
		{name: "no args", code: 0, stdout: help},
		{name: "help", args: []string{"help"}, code: 0, stdout: help},
		{name: "short help", args: []string{"-h"}, code: 0, stdout: help},
		{name: "long help", args: []string{"--help"}, code: 0, stdout: help},
		{name: "version", args: []string{"version"}, code: 0, stdout: "dev\n"},
		{name: "version extra", args: []string{"version", "now"}, code: 2, stderr: "tributary: version does not take arguments\n"},
		{name: "serve", args: []string{"serve"}, code: 1, stderr: "tributary: config: open tributary.yaml: no such file or directory\n"},
		{name: "serve missing config", args: []string{"serve", "--config", "missing.yaml"}, code: 1, stderr: "tributary: config: open missing.yaml: no such file or directory\n"},
		{name: "serve bad flag", args: []string{"serve", "--bogus"}, code: 2, stderrHas: "tributary: serve flags:"},
		{name: "serve help", args: []string{"serve", "--help"}, code: 0, stdoutHas: "--config"},
		{name: "serve extra arg", args: []string{"serve", "--config", "tributary.yaml", "extra"}, code: 2, stderr: "tributary: serve does not take arguments\n"},
		{name: "migrate missing config", args: []string{"migrate"}, code: 1, stderr: "tributary: config: open tributary.yaml: no such file or directory\n"},
		{name: "migrate help", args: []string{"migrate", "--help"}, code: 0, stdoutHas: "--config"},
		{name: "migrate bad flag", args: []string{"migrate", "--bogus"}, code: 2, stderrHas: "tributary: migrate flags:"},
		{name: "migrate extra arg", args: []string{"migrate", "--config", cfg, "extra"}, code: 2, stderr: "tributary: migrate does not take arguments\n"},
		{name: "migrate no url", args: []string{"migrate", "--config", cfg}, code: 1, stderr: "tributary: database url is not configured\n"},
		{name: "push", args: []string{"push"}, code: 1, stderr: "tributary: push is not implemented\n"},
		{name: "unknown", args: []string{"eval"}, code: 2, stderr: "tributary: unknown command \"eval\"\n\n" + usageText},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TRIBUTARY_CONFIG", "")
			t.Setenv("TRIBUTARY_DB__URL", "")
			var stdout, stderr bytes.Buffer
			if got := run(tt.args, &stdout, &stderr); got != tt.code {
				t.Fatalf("code = %d, want %d; stderr %q", got, tt.code, stderr.String())
			}
			if tt.stdoutHas != "" {
				if !strings.Contains(stdout.String(), tt.stdoutHas) {
					t.Fatalf("stdout = %q, want it to contain %q", stdout.String(), tt.stdoutHas)
				}
			} else if stdout.String() != tt.stdout {
				t.Fatalf("stdout = %q, want %q", stdout.String(), tt.stdout)
			}
			if tt.stderrHas != "" {
				if !strings.Contains(stderr.String(), tt.stderrHas) {
					t.Fatalf("stderr = %q, want it to contain %q", stderr.String(), tt.stderrHas)
				}
			} else if stderr.String() != tt.stderr {
				t.Fatalf("stderr = %q, want %q", stderr.String(), tt.stderr)
			}
		})
	}
}

func TestMigrateHidesDatabaseURL(t *testing.T) {
	t.Setenv("TRIBUTARY_CONFIG", "")
	t.Setenv("TRIBUTARY_DB__URL", "postgres://tributary:secret-token@127.0.0.1:1/tributary?sslmode=disable")
	var stdout, stderr bytes.Buffer
	if got := run([]string{"migrate", "--config", writeConfig(t)}, &stdout, &stderr); got != 1 {
		t.Fatalf("code = %d, want 1; stderr %q", got, stderr.String())
	}
	out := stdout.String() + stderr.String()
	for _, secret := range []string{"secret-token", "127.0.0.1:1"} {
		if strings.Contains(out, secret) {
			t.Fatalf("output contains %q: %q", secret, out)
		}
	}
	if !strings.Contains(stderr.String(), "tributary: migrate: database unavailable") {
		t.Fatalf("stderr = %q, want database unavailable", stderr.String())
	}
	var logged bool
	for line := range strings.Lines(stderr.String()) {
		var rec map[string]any
		if json.Unmarshal([]byte(line), &rec) != nil {
			continue
		}
		if rec["component"] == "migrate" && rec["outcome"] == "failed" && rec["error_class"] == "unavailable" {
			logged = true
		}
	}
	if !logged {
		t.Fatalf("stderr = %q, want a migrate failed log with error_class unavailable", stderr.String())
	}
}
