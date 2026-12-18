package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestBackfillParseFlagsValidation(t *testing.T) {
	cases := []struct {
		name string
		args []string
		code int
		want string
	}{
		{name: "concurrency zero", args: []string{"backfill", "paragraphs", "--concurrency", "0"}, code: 2, want: "--concurrency"},
		{name: "concurrency high", args: []string{"backfill", "paragraphs", "--concurrency", "9"}, code: 2, want: "--concurrency"},
		{name: "expect negative", args: []string{"backfill", "paragraphs", "--expect-documents", "-1"}, code: 2, want: "--expect-documents"},
		{name: "apply requires report", args: []string{"backfill", "paragraphs", "--apply", "--expect-documents", "1"}, code: 2, want: "--apply requires --report"},
		{name: "apply requires gate", args: []string{"backfill", "paragraphs", "--apply", "--report", "r.json"}, code: 2, want: "--apply requires --expect-documents or --from-report"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var errb bytes.Buffer
			code := Execute(tc.args, &bytes.Buffer{}, &errb)
			if code != tc.code {
				t.Fatalf("code=%d stderr=%q", code, errb.String())
			}
			if !strings.Contains(errb.String(), tc.want) {
				t.Fatalf("stderr=%q want %q", errb.String(), tc.want)
			}
		})
	}
}

func TestBackfillHelpListsParagraphs(t *testing.T) {
	var out bytes.Buffer
	if code := Execute([]string{"backfill", "--help"}, &out, &bytes.Buffer{}); code != 0 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(out.String(), "paragraphs") {
		t.Fatalf("help=%q", out.String())
	}
}
