package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

func TestParse_methodIsPreservedAndValidated(t *testing.T) {
	raw := []byte(`
name: probe
questions:
  - id: q1
    question: Does the timeline order hold?
    kind: temporal
    class: general
    mode: research
    method: build-a-timeline
    gold:
      - provider: sample
        external_id: pg-7166
    notes: It must name the order.
`)
	set, err := evals.Parse(raw)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got := set.Questions[0].Method; got != "build-a-timeline" {
		t.Fatalf("method = %q, want build-a-timeline", got)
	}

	bad := []byte(strings.Replace(string(raw), "method: build-a-timeline", "method: no-such-method", 1))
	if _, err := evals.Parse(bad); err == nil {
		t.Fatal("an unknown question method must be rejected")
	} else if !strings.Contains(err.Error(), "method") {
		t.Fatalf("error = %q, want it to name the method", err)
	}

	omitted := []byte(strings.Replace(string(raw), "    method: build-a-timeline\n", "", 1))
	set2, err := evals.Parse(omitted)
	if err != nil {
		t.Fatalf("Parse without method: %v", err)
	}
	if got := set2.Questions[0].Method; got != "" {
		t.Fatalf("omitted method = %q, want empty", got)
	}
}
