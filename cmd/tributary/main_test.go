package main

import (
	"bytes"
	"testing"
)

func TestRun(t *testing.T) {
	const help = "dev\n\nUsage: tributary <command>\n\nCommands:\n  serve    start the HTTP service\n  migrate  apply database migrations\n  push     push documents\n  version  print the version\n"
	tests := []struct {
		name   string
		args   []string
		code   int
		stdout string
		stderr string
	}{
		{name: "no args", code: 0, stdout: help},
		{name: "help", args: []string{"help"}, code: 0, stdout: help},
		{name: "short help", args: []string{"-h"}, code: 0, stdout: help},
		{name: "long help", args: []string{"--help"}, code: 0, stdout: help},
		{name: "version", args: []string{"version"}, code: 0, stdout: "dev\n"},
		{name: "version extra", args: []string{"version", "now"}, code: 2, stderr: "tributary: version does not take arguments\n"},
		{name: "serve", args: []string{"serve"}, code: 1, stderr: "tributary: serve is not implemented\n"},
		{name: "serve flag", args: []string{"serve", "--config", "tributary.yaml"}, code: 1, stderr: "tributary: serve is not implemented\n"},
		{name: "migrate", args: []string{"migrate"}, code: 1, stderr: "tributary: migrate is not implemented\n"},
		{name: "push", args: []string{"push"}, code: 1, stderr: "tributary: push is not implemented\n"},
		{name: "unknown", args: []string{"eval"}, code: 2, stderr: "tributary: unknown command \"eval\"\n\nUsage: tributary <command>\n\nCommands:\n  serve    start the HTTP service\n  migrate  apply database migrations\n  push     push documents\n  version  print the version\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := run(tt.args, &stdout, &stderr); got != tt.code {
				t.Fatalf("code = %d, want %d", got, tt.code)
			}
			if stdout.String() != tt.stdout {
				t.Fatalf("stdout = %q, want %q", stdout.String(), tt.stdout)
			}
			if stderr.String() != tt.stderr {
				t.Fatalf("stderr = %q, want %q", stderr.String(), tt.stderr)
			}
		})
	}
}
