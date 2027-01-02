package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/report"
)

func TestEvalRegression_requiresPositiveCap(t *testing.T) {
	for _, args := range [][]string{
		{"--set", "x.yaml"},
		{"--set", "x.yaml", "--max-cost", "0"},
		{"--set", "x.yaml", "--max-cost", "-1"},
		{"--max-cost", "1"},
	} {
		var out, errb bytes.Buffer
		if code := evalRegression(args, &out, &errb); code != 2 {
			t.Fatalf("args %v: code=%d, want 2 (stderr=%s)", args, code, errb.String())
		}
		if !strings.Contains(errb.String(), "--max-cost") {
			t.Fatalf("args %v: stderr=%q, want it to mention --max-cost", args, errb.String())
		}
	}
}

func TestEvalRegression_unknownBaselineRejected(t *testing.T) {
	var out, errb bytes.Buffer
	code := evalRegression([]string{"--set", "x.yaml", "--max-cost", "1", "--baselines", "nope"}, &out, &errb)
	if code != 2 {
		t.Fatalf("code=%d, want 2", code)
	}
}

func TestEvalRegression_dryRunMakesNoCall(t *testing.T) {
	dir := t.TempDir()
	setPath := dir + "/set.yaml"
	if err := writeRegressionSet(setPath); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	code := evalRegression([]string{"--set", setPath, "--max-cost", "0.5", "--dry-run", "--out", dir}, &out, &errb)
	if code != 0 {
		t.Fatalf("code=%d stderr=%s", code, errb.String())
	}
	if !strings.Contains(out.String(), "cap $0.50") || !strings.Contains(out.String(), "research") {
		t.Fatalf("stdout=%q", out.String())
	}
}

func TestParseRegressionFlags_acceptsKnownBaselines(t *testing.T) {
	opts, code := parseRegressionFlags([]string{"--set", "s.yaml", "--max-cost", "2", "--baselines", "research,grounded"})
	if code != 0 {
		t.Fatalf("code=%d, want 0", code)
	}
	if len(opts.baselines) != 2 || opts.maxCost != 2 {
		t.Fatalf("opts=%+v", opts)
	}
}

func TestParseRegressionFlags_acceptsRejudge(t *testing.T) {
	opts, code := parseRegressionFlags([]string{"--set", "s.yaml", "--max-cost", "2", "--rejudge"})
	if code != 0 {
		t.Fatalf("code=%d, want 0", code)
	}
	if !opts.rejudge {
		t.Fatal("rejudge was not carried")
	}
}

func TestReportSourceQuotes_prefersTheWritersAlignedPassage(t *testing.T) {
	rep := report.Report{Sources: []report.Source{
		{ChunkID: 7, Quote: "the expanded section the writer read"},
		{ChunkID: 8, Quote: "  "},
	}}
	got := reportSourceQuotes(rep)
	if got[7] != "the expanded section the writer read" {
		t.Fatalf("chunk 7 = %q", got[7])
	}
	if _, ok := got[8]; ok {
		t.Fatal("blank quote should not be recorded")
	}
}

func TestReportSourceQuotes_keepsTheExpandedPassageOverAClaimSpan(t *testing.T) {
	rep := report.Report{Sources: []report.Source{
		{ChunkID: 7, Quote: "the expanded section the writer read"},
		{ChunkID: 7, Quote: "a short claim span"},
	}}
	got := reportSourceQuotes(rep)
	if got[7] != "the expanded section the writer read" {
		t.Fatalf("chunk 7 = %q, want the expanded passage", got[7])
	}
}

func writeRegressionSet(path string) error {
	return os.WriteFile(path, []byte(`name: regression
judging_only: true
questions:
  - id: q1
    question: One?
    notes: It should answer one.
    kind: theory
    class: general
    mode: research
`), 0o600)
}

func TestEvalRegression_parsesTheClarificationArm(t *testing.T) {
	base := []string{"--set", "x.yaml", "--max-cost", "5"}
	tests := []struct {
		name       string
		extra      []string
		wantCode   int
		wantUnit   string
		wantTokens int
	}{
		{name: "defaults to the chunk arm at the configured budget", wantCode: 0, wantUnit: "chunk"},
		{name: "the section arm is selectable", extra: []string{"--clarify-unit", "section"}, wantCode: 0, wantUnit: "section"},
		{name: "a budget override is carried", extra: []string{"--clarify-budget-tokens", "64000"}, wantCode: 0, wantUnit: "chunk", wantTokens: 64000},
		{name: "an unknown unit is refused", extra: []string{"--clarify-unit", "paragraph"}, wantCode: 2},
		{name: "a negative budget is refused", extra: []string{"--clarify-budget-tokens", "-1"}, wantCode: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := append(append([]string{}, base...), tt.extra...)
			opts, code := parseRegressionFlags(args)
			if code != tt.wantCode {
				t.Fatalf("code = %d, want %d", code, tt.wantCode)
			}
			if tt.wantCode != 0 {
				return
			}
			if opts.clarifyUnit != tt.wantUnit {
				t.Fatalf("clarifyUnit = %q, want %q", opts.clarifyUnit, tt.wantUnit)
			}
			if opts.clarifyBudgetTokens != tt.wantTokens {
				t.Fatalf("clarifyBudgetTokens = %d, want %d", opts.clarifyBudgetTokens, tt.wantTokens)
			}
		})
	}
}
