package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../../tributary.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "tributary.yaml")
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRun_serverOnly(t *testing.T) {
	const help = "dev\n\n" + usage
	tests := []struct {
		name      string
		args      []string
		code      int
		stdout    string
		stderr    string
		stderrHas string
	}{
		{name: "no args", code: 0, stdout: help},
		{name: "help", args: []string{"help"}, code: 0, stdout: help},
		{name: "version", args: []string{"version"}, code: 0, stdout: "dev\n"},
		{name: "migrate moved", args: []string{"migrate"}, code: 2, stderrHas: "unknown command"},
		{name: "eval moved", args: []string{"eval"}, code: 2, stderrHas: "unknown command"},
		{name: "unknown", args: []string{"frobnicate"}, code: 2, stderrHas: "unknown command"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			code := run(tt.args, &out, &errb)
			if code != tt.code {
				t.Fatalf("code=%d want %d stderr=%s", code, tt.code, errb.String())
			}
			if tt.stdout != "" && out.String() != tt.stdout {
				t.Fatalf("stdout=%q", out.String())
			}
			if tt.stderrHas != "" && !strings.Contains(errb.String(), tt.stderrHas) {
				t.Fatalf("stderr=%q", errb.String())
			}
		})
	}
}
