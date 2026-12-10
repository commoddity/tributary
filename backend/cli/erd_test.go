package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestErd_help(t *testing.T) {
	var out bytes.Buffer
	if code := Execute([]string{"erd", "--help"}, &out, &bytes.Buffer{}); code != 0 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(out.String(), "--check") {
		t.Fatalf("usage=%q", out.String())
	}
}

func TestVersion(t *testing.T) {
	var out bytes.Buffer
	if code := Execute([]string{"version"}, &out, &bytes.Buffer{}); code != 0 {
		t.Fatalf("code=%d", code)
	}
	if out.Len() == 0 {
		t.Fatal("expected version output")
	}
}
