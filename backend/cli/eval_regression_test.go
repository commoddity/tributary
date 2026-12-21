package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"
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
