package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/contract"
)

// writeConfig copies the tracked template into a temp file so config.Load has
// something real to read, matching the push command's tests.
func writeConfig(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../tributary.template.yaml")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "tributary.yaml")
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// setToken points the importer at a token so the flag tests exercise the flag
// logic rather than the config.
func setToken(t *testing.T) {
	t.Helper()
	t.Setenv("TRIBUTARY_AUTH__PUSH_TOKEN", "test-token")
	t.Setenv("TRIBUTARY_AUTH__EXPORT_TOKEN", "test-export-token")
}

func TestImportFlags(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		token    bool
		wantCode int
		wantIn   string
	}{
		{"no source", []string{}, true, 2, "one of --manifest or --export"},
		{"both sources", []string{"--manifest", "m.jsonl", "--export", "https://example.org/x"}, true, 2, "mutually exclusive"},
		{"positional argument", []string{"--manifest", "m.jsonl", "extra"}, true, 2, "no positional"},
		{"missing token", []string{"--manifest", "m.jsonl", "--kind", "article"}, false, 2, "push token is not configured"},
		{"missing export token", []string{"--export", "https://example.org/export/items", "--kind", "article"}, true, 2, "export token is not configured"},
		{"manifest ok", []string{"--manifest", "m.jsonl", "--kind", "article"}, true, 0, ""},
		{"export ok", []string{"--export", "https://example.org/export/items", "--kind", "article"}, true, 0, ""},
		{"cron without export", []string{"--manifest", "m.jsonl", "--cron", "0 3 * * *"}, true, 2, "--export"},
		{"cron and every", []string{"--export", "https://example.org/export/items", "--cron", "0 3 * * *", "--every", "24h"}, true, 2, "either"},
		{"bad cron", []string{"--export", "https://example.org/export/items", "--cron", "not-a-cron"}, true, 2, "cron"},
		{"full on manifest", []string{"--manifest", "m.jsonl", "--full"}, true, 2, "require --export"},
		{"since on manifest", []string{"--manifest", "m.jsonl", "--since", "2026-12-01T00:00:00Z"}, true, 2, "require --export"},
		{"bad since", []string{"--export", "https://example.org/export/items", "--since", "yesterday"}, true, 2, "RFC 3339"},
		{"bad until", []string{"--export", "https://example.org/export/items", "--until", "2026"}, true, 2, "RFC 3339"},
		{"until before since", []string{"--export", "https://example.org/export/items", "--since", "2026-12-02T00:00:00Z", "--until", "2026-12-01T00:00:00Z"}, true, 2, "after --since"},
		{"external id with schedule", []string{"--export", "https://example.org/export/items", "--external-id", "7", "--every", "24h"}, true, 2, "cannot be combined with a schedule"},
		{"external id with since", []string{"--export", "https://example.org/export/items", "--external-id", "7", "--since", "2026-12-01T00:00:00Z"}, true, 2, "cannot be combined"},
		{"external id with full", []string{"--export", "https://example.org/export/items", "--external-id", "7", "--full"}, true, 2, "drop --full"},
		{"full every without schedule", []string{"--export", "https://example.org/export/items", "--full-every", "168h"}, true, 2, "requires a schedule"},
		{"full window ok", []string{"--export", "https://example.org/export/items", "--kind", "article", "--since", "2026-12-01T00:00:00Z", "--until", "2026-12-02T00:00:00Z"}, true, 0, ""},
		{"external id ok", []string{"--export", "https://example.org/export/items", "--kind", "article", "--external-id", "7"}, true, 0, ""},
		{"missing kind", []string{"--export", "https://example.org/export/items"}, true, 2, "--kind is required"},
		{"podcast kind", []string{"--manifest", "m.jsonl", "--kind", "podcast_episode"}, true, 2, "transcription"},
		{"video kind", []string{"--manifest", "m.jsonl", "--kind", "video"}, true, 2, "transcription"},
		{"unknown kind", []string{"--manifest", "m.jsonl", "--kind", "essay"}, true, 2, "not importable"},
		{"full every ok", []string{"--export", "https://example.org/export/items", "--kind", "book", "--every", "24h", "--full-every", "168h"}, true, 0, ""},
		{"concurrency ok", []string{"--export", "https://example.org/export/items", "--kind", "article", "--concurrency", "4"}, true, 0, ""},
		{"concurrency zero", []string{"--export", "https://example.org/export/items", "--kind", "article", "--concurrency", "0"}, true, 2, "--concurrency must be between 1 and 8"},
		{"concurrency too high", []string{"--export", "https://example.org/export/items", "--kind", "article", "--concurrency", "9"}, true, 2, "--concurrency must be between 1 and 8"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.token {
				setToken(t)
			} else {
				t.Setenv("TRIBUTARY_AUTH__PUSH_TOKEN", "")
			}
			if tt.wantIn == "export token is not configured" {
				t.Setenv("TRIBUTARY_AUTH__PUSH_TOKEN", "test-token")
				t.Setenv("TRIBUTARY_AUTH__EXPORT_TOKEN", "")
			}
			args := append([]string{"--config", writeConfig(t)}, tt.args...)
			var out, errb bytes.Buffer
			opts, code, ok := parseFlags(args, &out, &errb)
			if tt.wantCode == 0 {
				if !ok || code != 0 {
					t.Fatalf("ok=%v code=%d stderr=%s", ok, code, errb.String())
				}
				if opts.Manifest == "" && opts.Export == "" {
					t.Fatal("a source should be set on success")
				}
				return
			}
			if ok {
				t.Fatal("want a rejection")
			}
			if code != tt.wantCode {
				t.Fatalf("code = %d, want %d", code, tt.wantCode)
			}
			if !strings.Contains(errb.String(), tt.wantIn) {
				t.Fatalf("stderr %q does not mention %q", errb.String(), tt.wantIn)
			}
		})
	}
}

func TestImportConfigError(t *testing.T) {
	setToken(t)
	var out, errb bytes.Buffer
	if _, code, ok := parseFlags([]string{"--config", "/nonexistent/tributary.yaml", "--manifest", "m.jsonl", "--kind", "article"}, &out, &errb); ok || code != 1 {
		t.Fatalf("want a config failure, ok=%v code=%d", ok, code)
	}
}

func TestImportHelp(t *testing.T) {
	var out bytes.Buffer
	if code := Execute([]string{"import", "--help"}, &out, &bytes.Buffer{}); code != 0 {
		t.Fatalf("code = %d", code)
	}
	for _, want := range []string{"manifest", "export", "sync"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("usage does not mention %q", want)
		}
	}
}

func runRoot(t *testing.T, opts RootOptions, args ...string) int {
	t.Helper()
	var out, errb bytes.Buffer
	if opts.Stdout == nil {
		opts.Stdout = &out
	}
	if opts.Stderr == nil {
		opts.Stderr = &errb
	}
	cmd := NewRoot(opts)
	cmd.SetArgs(args)
	cmd.SetOut(opts.Stdout)
	cmd.SetErr(opts.Stderr)
	if err := cmd.Execute(); err != nil {
		var exit *ExitError
		if errors.As(err, &exit) {
			return exit.Code
		}
		return 2
	}
	return 0
}

func TestImportCobra_missingKind(t *testing.T) {
	setToken(t)
	var errb bytes.Buffer
	code := runRoot(t, RootOptions{Stderr: &errb},
		"import", "manifest", "m.jsonl", "--config", writeConfig(t))
	if code != 2 {
		t.Fatalf("code = %d stderr=%s", code, errb.String())
	}
	if !strings.Contains(errb.String(), "--kind is required") {
		t.Fatalf("stderr = %q", errb.String())
	}
}

func TestImportCobra_manifestResolves(t *testing.T) {
	setToken(t)
	var got ImportOptions
	code := runRoot(t, RootOptions{
		ImportRunner: func(o ImportOptions) int {
			got = o
			return 0
		},
	}, "import", "manifest", "/tmp/m.jsonl", "--config", writeConfig(t), "--kind", "article")
	if code != 0 {
		t.Fatalf("code = %d", code)
	}
	if got.Manifest != "/tmp/m.jsonl" || got.Kind != contract.KindArticle {
		t.Fatalf("opts = %+v", got)
	}
}

func TestImportCobra_exportBadSince(t *testing.T) {
	setToken(t)
	var errb bytes.Buffer
	code := runRoot(t, RootOptions{Stderr: &errb},
		"import", "export", "https://example.org/items",
		"--config", writeConfig(t), "--kind", "article",
		"--since", "yesterday")
	if code != 2 {
		t.Fatalf("code = %d stderr=%s", code, errb.String())
	}
	if !strings.Contains(errb.String(), "RFC 3339") {
		t.Fatalf("stderr = %q", errb.String())
	}
}
