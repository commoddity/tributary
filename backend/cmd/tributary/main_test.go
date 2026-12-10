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

// privateSetPath writes a minimal valid set outside the public sample directory,
// so the output guard treats it as private material.
func privateSetPath(t *testing.T) string {
	t.Helper()
	const body = `name: private
questions:
  - id: q1
    question: What does the work argue?
    kind: lookup
    class: general
    gold:
      - provider: sample
        external_id: pg-7166
    notes: It must name the argument.
`
	path := filepath.Join(t.TempDir(), "questions.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// tempControlsDir writes a control set whose questions carry no targets, which is the
// shape a set built from a report written before targets existed has.
func tempControlsDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	set := `{
  "source_reports": ["r.json"],
  "created_at": "2026-01-01T00:00:00Z",
  "questions": [
    {"ID": "q1", "Question": "What is X?", "Kind": "theory", "Class": "general",
     "Mode": "research", "Notes": "y", "Targets": null}
  ],
  "originals": [
    {"question_id": "q1", "text": "An answer that is long enough to be accepted [1]."}
  ],
  "items": []
}`
	if err := os.WriteFile(filepath.Join(dir, "controls.json"), []byte(set), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRun(t *testing.T) {
	const usageText = usage
	checkFlags := []string{"--config", "", "--local-base-url", "http://127.0.0.1:1/v1", "--local-model", "m", "--bulk-base-url", "http://127.0.0.1:1/v1", "--bulk-model", "m"}
	without := func(flag string) []string {
		out := []string{"embed", "check"}
		for i := 0; i < len(checkFlags); i += 2 {
			if checkFlags[i] != flag {
				out = append(out, checkFlags[i], checkFlags[i+1])
			}
		}
		return out
	}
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
		{name: "push", args: []string{"push"}, code: 2, stderr: "tributary: push requires exactly one path\n"},
		{name: "unknown", args: []string{"frobnicate"}, code: 2, stderr: "tributary: unknown command \"frobnicate\"\n\n" + usageText},
		{name: "eval no subcommand", args: []string{"eval"}, code: 2, stderrHas: "tributary: eval needs a subcommand"},
		{name: "eval unknown subcommand", args: []string{"eval", "nope"}, code: 2, stderrHas: `tributary: unknown eval command "nope"`},
		{
			// A controls directory holds report text, so it may only be written under
			// the ignored output directory even when the source set is public.
			name: "eval controls make refuses a tracked output directory",
			args: []string{"eval", "controls", "make", "--report", "r.json", "--out", "docs"},
			code: 2, stderrHas: "may only be written under",
		},
		{
			// Generation spends money, so it needs a cap before anything else happens.
			name: "eval controls make needs a cap to generate",
			args: []string{"eval", "controls", "make", "--report", "r.json",
				"--out", "backend/evals/out/controls/x", "--generate", "--max-cost", "0"},
			code: 2, stderrHas: "positive --max-cost",
		},
		{
			name: "eval controls make needs a report",
			args: []string{"eval", "controls", "make", "--out", "backend/evals/out/controls/x"},
			code: 2, stderrHas: "needs at least one --report",
		},
		{
			// The deterministic build reads no model of any kind. A config that does
			// not load must therefore not stop it: requiring one would make a free,
			// offline step depend on keys it never uses.
			name: "eval controls make builds without a loadable config",
			args: []string{"eval", "controls", "make", "--config", "missing.yaml",
				"--report", "does-not-exist.json", "--out", "backend/evals/out/controls/x"},
			code: 1, stderrHas: "evals: read report",
		},
		{name: "eval controls needs a subcommand", args: []string{"eval", "controls"}, code: 2,
			stderrHas: "eval controls needs a subcommand"},
		{name: "eval floor needs a subcommand", args: []string{"eval", "floor"}, code: 2,
			stderrHas: "eval floor needs a subcommand"},
		{name: "eval floor unknown subcommand", args: []string{"eval", "floor", "nope"}, code: 2,
			stderrHas: `unknown eval floor command "nope"`},
		{
			// A missing floor file is a read failure, not a pass: a check that cannot
			// find its record has not checked anything.
			name: "eval floor show needs the file to exist",
			args: []string{"eval", "floor", "show", "--floor", "does-not-exist.yaml"},
			code: 1, stderrHas: "read floor",
		},
		{
			name: "eval floor check needs controls and a label",
			args: []string{"eval", "floor", "check", "--controls", "backend/evals/out/controls/x"},
			code: 2, stderrHas: "needs --controls and --label",
		},
		{
			// The gap only works one dimension at a time, because naming everything at
			// once is a wall of text nobody acts on.
			name: "eval floor gap needs a dimension",
			args: []string{"eval", "floor", "gap", "--controls", "backend/evals/out/controls/x",
				"--label", "baseline"},
			code: 2, stderrHas: "needs --controls, --label and --dimension",
		},
		{
			name: "eval floor gap refuses a dimension outside the four",
			args: []string{"eval", "floor", "gap", "--controls", "backend/evals/out/controls/x",
				"--label", "baseline", "--dimension", "faithfulness"},
			code: 2, stderrHas: "four key dimensions",
		},
		{
			// Writing the record changes what "worse" means, so it is deliberate.
			name: "eval floor set needs an explicit yes",
			args: []string{"eval", "floor", "set", "--controls", "backend/evals/out/controls/x",
				"--label", "baseline"},
			code: 2, stderrHas: "changes what",
		},
		{
			// A judged run spends money, so it needs a cap before anything else.
			name: "eval controls judge needs a cap",
			args: []string{"eval", "controls", "judge", "--controls", "backend/evals/out/controls/x", "--label", "baseline"},
			code: 2, stderrHas: "positive --max-cost",
		},
		{
			// An even repeat count cannot decide a tie, and a tie counts as a failure.
			name: "eval controls judge refuses an even rep count",
			args: []string{"eval", "controls", "judge", "--controls", "backend/evals/out/controls/x",
				"--label", "baseline", "--max-cost", "1", "--reps", "2"},
			code: 2, stderrHas: "should be odd",
		},
		{
			name: "eval controls judge needs a label",
			args: []string{"eval", "controls", "judge", "--controls", "backend/evals/out/controls/x", "--max-cost", "1"},
			code: 2, stderrHas: "needs --label",
		},
		{
			// A control set built from a stored report carries the questions that report
			// recorded, and a report written before targets existed records none. The run
			// would then measure the faults without the requirements and print a figure.
			name: "eval controls judge refuses an untargeted measurement",
			args: []string{"eval", "controls", "judge", "--controls", tempControlsDir(t),
				"--label", "x", "--max-cost", "1", "--dimension", "analytic_depth"},
			code: 2, stderrHas: "carries targets for",
		},
		{
			name: "eval controls compare needs both labels",
			args: []string{"eval", "controls", "compare", "--controls", "backend/evals/out/controls/x", "--a", "baseline"},
			code: 2, stderrHas: "needs --controls, --a and --b",
		},
		{
			name: "eval controls summarise needs a label",
			args: []string{"eval", "controls", "summarise", "--controls", "backend/evals/out/controls/x"},
			code: 2, stderrHas: "needs --controls and --label",
		},
		{name: "eval help", args: []string{"eval", "--help"}, code: 0, stdoutHas: "question set YAML (required)"},
		{name: "eval run needs a set", args: []string{"eval", "run"}, code: 2, stderrHas: "tributary: eval run needs --set"},
		{
			// A missing cap is the one thing this command must never allow: an
			// unbounded run over a set of theory questions is a real bill.
			name: "eval run needs a positive cap",
			args: []string{"eval", "run", "--set", "x.yaml", "--max-cost", "0"}, code: 2,
			stderrHas: "tributary: eval run needs a positive --max-cost",
		},
		{name: "eval run missing file", args: []string{"eval", "run", "--set", "does-not-exist.yaml"}, code: 1, stderrHas: "evals: read set"},
		{
			// A set outside the public sample directory is private material, and
			// its report may only be written under the ignored output directory.
			name:      "eval run refuses a private report in the tracked tree",
			args:      []string{"eval", "run", "--set", privateSetPath(t), "--out", "docs"},
			code:      2,
			stderrHas: "is private, so its report may only be written under",
		},
		{
			// A baseline name that is not one of the four is rejected by name, before
			// any database or provider work.
			name:      "eval run rejects an unknown baseline",
			args:      []string{"eval", "run", "--set", privateSetPath(t), "--baselines", "quick"},
			code:      2,
			stderrHas: `unknown baseline "quick"`,
		},
		{
			// A bare model id is not guessed at a provider.
			name:      "eval run rejects a model that is not a provider/model pair",
			args:      []string{"eval", "run", "--set", privateSetPath(t), "--models", "just-a-model"},
			code:      2,
			stderrHas: "is not a provider/model pair",
		},
		{name: "eval labels needs a set", args: []string{"eval", "labels"}, code: 2, stderrHas: "eval labels needs --set"},
		{
			name:      "eval labels missing set file",
			args:      []string{"eval", "labels", "--set", "does-not-exist.yaml"},
			code:      1,
			stderrHas: "evals: read set",
		},
		{name: "embed no subcommand", args: []string{"embed"}, code: 2, stderrHas: "tributary: embed needs a subcommand"},
		{name: "embed unknown subcommand", args: []string{"embed", "nope"}, code: 2, stderrHas: "tributary: unknown embed command \"nope\""},
		{name: "embed help", args: []string{"embed", "--help"}, code: 0, stdoutHas: "--local-base-url URL  local embedding base URL"},
		{name: "embed check help", args: []string{"embed", "check", "--help"}, code: 0, stdoutHas: "--bulk-model ID       bulk model id"},
		{name: "embed check bad flag", args: []string{"embed", "check", "--bogus"}, code: 2, stderrHas: "tributary: embed check flags:"},
		{name: "embed check extra arg", args: append(without(""), "extra"), code: 2, stderr: "tributary: embed check does not take arguments\n"},
		{name: "embed check missing local url", args: without("--local-base-url"), code: 2, stderr: "tributary: embed check: --local-base-url is required\n"},
		{name: "embed check missing local model", args: without("--local-model"), code: 2, stderr: "tributary: embed check: --local-model is required\n"},
		{name: "embed check missing bulk url", args: without("--bulk-base-url"), code: 2, stderr: "tributary: embed check: --bulk-base-url is required\n"},
		{name: "embed check missing bulk model", args: without("--bulk-model"), code: 2, stderr: "tributary: embed check: --bulk-model is required\n"},
		{
			name: "embed check bad url", code: 2, stderr: "tributary: embed check: invalid --bulk-base-url\n",
			args: []string{"embed", "check", "--local-base-url", "http://127.0.0.1:1/v1", "--local-model", "m", "--bulk-base-url", "http://127.0.0.1:1/v1/embeddings", "--bulk-model", "m"},
		},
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

func TestServeRejectsMissingMethodDir(t *testing.T) {
	raw, err := os.ReadFile(writeConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "no-methods")
	updated := strings.Replace(string(raw), "method_dirs: \"\"", "method_dirs: "+missing, 1)
	if updated == string(raw) {
		t.Fatal("example config has no method_dirs key to replace")
	}
	path := filepath.Join(t.TempDir(), "tributary.yaml")
	if err := os.WriteFile(path, []byte(updated), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := serve([]string{"--config", path}, &stdout, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), missing) {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
}
