package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPush(t *testing.T) {
	book, err := os.ReadFile("../../internal/contract/testdata/accept/book.json")
	if err != nil {
		t.Fatal(err)
	}
	var called int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called++
		if r.Header.Get("Authorization") != "Bearer canary-token" {
			t.Fatal("missing bearer")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"run_id":1,"embedding":"synchronous","documents":[{"provider":"example-press","external_id":"book-1","status":"created","counts":{"sections":2,"chunks":2,"embedded":2},"embedding_state":"embedded"}]}`))
	}))
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	cfg := writeConfig(t)
	if err := os.WriteFile(filepath.Join(dir, "one.json"), book, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TRIBUTARY_AUTH__PUSH_TOKEN", "canary-token")
	var stdout, stderr bytes.Buffer
	code := pushCmd([]string{"--config", cfg, "--url", srv.URL, dir}, &stdout, &stderr)
	if code != 0 || called != 1 {
		t.Fatalf("code=%d calls=%d stderr=%s", code, called, stderr.String())
	}
	if strings.Contains(stderr.String(), "canary-token") {
		t.Fatal("token in stderr")
	}
	var line map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout.String())), &line); err != nil {
		t.Fatal(err)
	}
	if line["status"] != "created" {
		t.Fatalf("status = %v, want created", line["status"])
	}
	if line["provider"] != "example-press" {
		t.Fatalf("provider = %v", line["provider"])
	}
	if line["external_id"] != "book-1" {
		t.Fatalf("external_id = %v", line["external_id"])
	}
	counts, ok := line["counts"].(map[string]any)
	if !ok {
		t.Fatalf("counts missing or wrong type: %T", line["counts"])
	}
	for _, key := range []string{"sections", "chunks", "embedded"} {
		v, ok := counts[key]
		if !ok {
			t.Fatalf("counts.%s missing", key)
		}
		switch n := v.(type) {
		case float64:
			if int(n) != 2 {
				t.Fatalf("counts.%s = %v, want 2", key, n)
			}
		case json.Number:
			i, err := n.Int64()
			if err != nil || i != 2 {
				t.Fatalf("counts.%s = %v, want 2", key, n)
			}
		default:
			t.Fatalf("counts.%s type = %T", key, v)
		}
	}
}

func TestPushErrors(t *testing.T) {
	var stdout, stderr bytes.Buffer
	cfg := writeConfig(t)
	t.Setenv("TRIBUTARY_AUTH__PUSH_TOKEN", "canary-token")
	if code := pushCmd([]string{"--config", cfg, "--url", "ftp://bad", "x.json"}, &stdout, &stderr); code != 2 {
		t.Fatalf("bad url code=%d", code)
	}
	t.Setenv("TRIBUTARY_AUTH__PUSH_TOKEN", "")
	stderr.Reset()
	if code := pushCmd([]string{"--config", cfg, "missing"}, &stdout, &stderr); code != 1 {
		t.Fatalf("no token code=%d", code)
	}
	if got := strings.TrimSpace(stderr.String()); got != "tributary: push token is not configured" {
		t.Fatalf("no token stderr = %q", got)
	}
}
