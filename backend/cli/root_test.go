package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRoot_help(t *testing.T) {
	var out bytes.Buffer
	code := Execute([]string{"--help"}, &out, &bytes.Buffer{})
	if code != 0 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(out.String(), "import") {
		t.Fatalf("help should list import: %q", out.String())
	}
}

func TestRoot_unknownCommand(t *testing.T) {
	var errb bytes.Buffer
	code := Execute([]string{"frobnicate"}, &bytes.Buffer{}, &errb)
	if code != 2 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(errb.String(), "tributary-cli:") {
		t.Fatalf("stderr=%q", errb.String())
	}
}
