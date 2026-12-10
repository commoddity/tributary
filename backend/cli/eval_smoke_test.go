package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestEval_smoke(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		code      int
		stdoutHas string
		stderrHas string
	}{
		{name: "no subcommand", args: []string{"eval"}, code: 0, stdoutHas: "run"},
		{name: "unknown subcommand", args: []string{"eval", "nope"}, code: 0, stdoutHas: "Available Commands"},
		{name: "run missing set", args: []string{"eval", "run"}, code: 2, stderrHas: "--set"},
		{
			name:      "controls make refuses tracked dir",
			args:      []string{"eval", "controls", "make", "--report", "r.json", "--out", "docs"},
			code:      2,
			stderrHas: "may only be written under",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			if code := Execute(tt.args, &out, &errb); code != tt.code {
				t.Fatalf("code=%d stdout=%s stderr=%s", code, out.String(), errb.String())
			}
			if tt.stdoutHas != "" && !strings.Contains(out.String(), tt.stdoutHas) {
				t.Fatalf("stdout=%q", out.String())
			}
			if tt.stderrHas != "" && !strings.Contains(errb.String(), tt.stderrHas) {
				t.Fatalf("stderr=%q", errb.String())
			}
		})
	}
}
