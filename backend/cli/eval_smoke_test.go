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
		stderrHas string
	}{
		{name: "no subcommand", args: []string{"eval"}, code: 2, stderrHas: "needs a subcommand"},
		{name: "unknown", args: []string{"eval", "nope"}, code: 2, stderrHas: "unknown eval command"},
		{
			name:      "controls make refuses tracked dir",
			args:      []string{"eval", "controls", "make", "--report", "r.json", "--out", "docs"},
			code:      2,
			stderrHas: "may only be written under",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var errb bytes.Buffer
			if code := Execute(tt.args, &bytes.Buffer{}, &errb); code != tt.code {
				t.Fatalf("code=%d stderr=%s", code, errb.String())
			}
			if tt.stderrHas != "" && !strings.Contains(errb.String(), tt.stderrHas) {
				t.Fatalf("stderr=%q", errb.String())
			}
		})
	}
}
