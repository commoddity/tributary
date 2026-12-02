package config

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	defaults := Config{HTTPListen: "127.0.0.1:8080", ShutdownTimeout: 10 * time.Second, LogLevel: slog.LevelInfo, MaxDocumentBytes: 10000000}
	tests := []struct {
		name    string
		yaml    string
		path    string
		environ []string
		want    Config
		errHas  []string
		errNot  string
	}{
		{name: "empty file", yaml: "", want: defaults},
		{name: "comments only", yaml: "# nothing here\n# still nothing\n", want: defaults},
		{name: "example file", path: "../../tributary.example.yaml", want: defaults},
		{
			name: "log level from file",
			yaml: "log:\n  level: debug\n",
			want: Config{HTTPListen: "127.0.0.1:8080", ShutdownTimeout: 10 * time.Second, LogLevel: slog.LevelDebug, MaxDocumentBytes: 10000000},
		},
		{
			name:    "env overrides listen",
			yaml:    "http:\n  listen: 127.0.0.1:8080\n",
			environ: []string{"TRIBUTARY_HTTP__LISTEN=127.0.0.1:9090"},
			want:    Config{HTTPListen: "127.0.0.1:9090", ShutdownTimeout: 10 * time.Second, LogLevel: slog.LevelInfo, MaxDocumentBytes: 10000000},
		},
		{
			name:    "env shutdown timeout",
			environ: []string{"TRIBUTARY_HTTP__SHUTDOWN_TIMEOUT=3s"},
			want:    Config{HTTPListen: "127.0.0.1:8080", ShutdownTimeout: 3 * time.Second, LogLevel: slog.LevelInfo, MaxDocumentBytes: 10000000},
		},
		{
			name: "document byte limit from file",
			yaml: "ingest:\n  max_document_bytes: 2000000\n",
			want: Config{HTTPListen: "127.0.0.1:8080", ShutdownTimeout: 10 * time.Second, LogLevel: slog.LevelInfo, MaxDocumentBytes: 2000000},
		},
		{
			name:    "env document byte limit",
			environ: []string{"TRIBUTARY_INGEST__MAX_DOCUMENT_BYTES=3000000"},
			want:    Config{HTTPListen: "127.0.0.1:8080", ShutdownTimeout: 10 * time.Second, LogLevel: slog.LevelInfo, MaxDocumentBytes: 3000000},
		},
		{name: "zero document byte limit", yaml: "ingest:\n  max_document_bytes: 0\n", errHas: []string{"ingest.max_document_bytes"}},
		{name: "negative document byte limit", yaml: "ingest:\n  max_document_bytes: -1\n", errHas: []string{"ingest.max_document_bytes"}},
		{name: "document byte limit above ceiling", yaml: "ingest:\n  max_document_bytes: 50000001\n", errHas: []string{"ingest.max_document_bytes"}},
		{
			name:    "non-integer document byte limit",
			environ: []string{"TRIBUTARY_INGEST__MAX_DOCUMENT_BYTES=canary-bytes"},
			errHas:  []string{"ingest.max_document_bytes"},
			errNot:  "canary-bytes",
		},
		{name: "unknown top-level key", yaml: "nope: canary-yaml\n", errHas: []string{"nope", "unknown key"}, errNot: "canary-yaml"},
		{name: "unknown nested key", yaml: "http:\n  nope: canary-yaml\n", errHas: []string{"http.nope"}, errNot: "canary-yaml"},
		{name: "duplicate key", yaml: "http:\n  listen: 127.0.0.1:8080\n  listen: canary-dup\n", errHas: []string{"listen"}, errNot: "canary-dup"},
		{name: "unknown env var", environ: []string{"TRIBUTARY_NOPE=canary-env"}, errHas: []string{"TRIBUTARY_NOPE"}, errNot: "canary-env"},
		{name: "config path env is allowed", yaml: "log:\n  level: info\n", environ: []string{"TRIBUTARY_CONFIG=/tmp/unused"}, want: defaults},
		{
			name:    "secrets from env",
			environ: []string{"TRIBUTARY_DB__URL=postgres://db.example/app", "TRIBUTARY_AUTH__DEV_TOKEN=dev-token-value"},
			want: Config{
				HTTPListen: "127.0.0.1:8080", ShutdownTimeout: 10 * time.Second, LogLevel: slog.LevelInfo,
				DatabaseURL: "postgres://db.example/app", DevToken: "dev-token-value", MaxDocumentBytes: 10000000,
			},
		},
		{name: "db secret in yaml", yaml: "db:\n  url: canary-yaml-secret\n", errHas: []string{"secret key", "db"}, errNot: "canary-yaml-secret"},
		{name: "auth secret in yaml", yaml: "auth:\n  dev_token: canary-yaml-secret\n", errHas: []string{"secret key", "auth"}, errNot: "canary-yaml-secret"},
		{name: "missing file", path: "does-not-exist.yaml", errHas: []string{"config: open"}},
		{name: "bad timeout", yaml: "http:\n  shutdown_timeout: no\n", errHas: []string{"http.shutdown_timeout"}},
		{name: "bad level", yaml: "log:\n  level: loud\n", errHas: []string{"log.level"}},
		{name: "bad listen", yaml: "http:\n  listen: not-a-port\n", errHas: []string{"http.listen"}},
		{name: "empty env listen", environ: []string{"TRIBUTARY_HTTP__LISTEN="}, errHas: []string{"http.listen"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.path
			switch path {
			case "":
				path = filepath.Join(t.TempDir(), "tributary.yaml")
				if err := os.WriteFile(path, []byte(tt.yaml), 0o600); err != nil {
					t.Fatal(err)
				}
			case "does-not-exist.yaml":
				path = filepath.Join(t.TempDir(), path)
			}
			got, err := load(path, tt.environ)
			if len(tt.errHas) > 0 {
				if err == nil {
					t.Fatalf("err = nil, want error containing %q", tt.errHas)
				}
				for _, s := range tt.errHas {
					if !strings.Contains(err.Error(), s) {
						t.Fatalf("err = %q, want it to contain %q", err, s)
					}
				}
				if tt.errNot != "" && strings.Contains(err.Error(), tt.errNot) {
					t.Fatalf("err = %q leaks %q", err, tt.errNot)
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLoadReadsProcessEnvironment(t *testing.T) {
	saved := map[string]string{}
	for _, kv := range os.Environ() {
		name, value, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "TRIBUTARY_") {
			saved[name] = value
			if err := os.Unsetenv(name); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Cleanup(func() {
		_ = os.Unsetenv("TRIBUTARY_LOG__LEVEL")
		for name, value := range saved {
			_ = os.Setenv(name, value)
		}
	})
	if err := os.Setenv("TRIBUTARY_LOG__LEVEL", "warn"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "tributary.yaml")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got.LogLevel != slog.LevelWarn {
		t.Fatalf("LogLevel = %v, want %v", got.LogLevel, slog.LevelWarn)
	}
}

func TestPathFromFlag(t *testing.T) {
	tests := []struct {
		name    string
		flag    string
		environ []string
		want    string
	}{
		{name: "flag wins", flag: "a.yaml", environ: []string{"TRIBUTARY_CONFIG=b.yaml"}, want: "a.yaml"},
		{name: "env", environ: []string{"TRIBUTARY_CONFIG=b.yaml"}, want: "b.yaml"},
		{name: "empty env", environ: []string{"TRIBUTARY_CONFIG="}, want: "tributary.yaml"},
		{name: "default", want: "tributary.yaml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pathFromFlag(tt.flag, tt.environ); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
