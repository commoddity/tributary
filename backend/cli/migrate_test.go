package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestMigrate_help(t *testing.T) {
	var out bytes.Buffer
	if code := Execute([]string{"migrate", "--help"}, &out, &bytes.Buffer{}); code != 0 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(out.String(), "--config") {
		t.Fatalf("usage=%q", out.String())
	}
}

func TestMigrate_unknownFlag(t *testing.T) {
	var errb bytes.Buffer
	code := Execute([]string{"migrate", "--nope"}, &bytes.Buffer{}, &errb)
	if code != 2 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(errb.String(), "tributary-cli:") {
		t.Fatalf("stderr=%q", errb.String())
	}
}
