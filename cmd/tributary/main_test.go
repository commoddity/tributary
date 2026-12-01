package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	const usageText = "Usage: tributary <command>\n\nCommands:\n  serve    start the HTTP service\n  migrate  apply database migrations\n  push     push documents\n  version  print the version\n\nServe flags:\n  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)\n"
	const help = "dev\n\n" + usageText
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
		{name: "migrate", args: []string{"migrate"}, code: 1, stderr: "tributary: migrate is not implemented\n"},
		{name: "push", args: []string{"push"}, code: 1, stderr: "tributary: push is not implemented\n"},
		{name: "unknown", args: []string{"eval"}, code: 2, stderr: "tributary: unknown command \"eval\"\n\n" + usageText},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TRIBUTARY_CONFIG", "")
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
