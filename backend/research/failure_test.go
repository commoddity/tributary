package research

import (
	"strings"
	"testing"
)

func TestFailureSentenceIsASentenceNotAnEngineError(t *testing.T) {
	cases := []struct {
		reason string
		want   string
	}{
		{"research: report json: unexpected end of JSON input", "cut short"},
		{"research: no report object in the answer", "cut short"},
		{"model: all providers failed: near-empty answer", "stopped responding"},
		{"model: all providers failed: failed to create completion: context deadline exceeded", "stopped responding"},
		{"research: no evidence", "nothing it could cite"},
		{"research: no_evidence_news_scope", "limited to journalism"},
		{"research: no_evidence_exclude_news", "excludes journalism"},
		{"research: focus_works_unavailable", "holds none of them"},
		{"research: unknown method \"astrology\"", "does not have loaded"},
		{"research: plan has 9 ideas, the most a checkpoint shows is 8", "rejected"},
	}
	for _, c := range cases {
		got := FailureSentence("literature-review", c.reason)
		if !strings.Contains(got, c.want) {
			t.Errorf("FailureSentence(%q) = %q, want it to mention %q", c.reason, got, c.want)
		}
		if got[0] < 'A' || got[0] > 'Z' {
			t.Errorf("not capitalised: %q", got)
		}
		if !strings.HasSuffix(got, ".") {
			t.Errorf("not a sentence: %q", got)
		}
		if strings.Contains(got, "research:") || strings.Contains(got, "model:") {
			t.Errorf("leaked an engine prefix: %q", got)
		}
	}
}

// TestAnUnknownFailureStillSaysSomethingUseful covers the default: a cause nobody
// anticipated must not produce an empty notification.
func TestAnUnknownFailureStillSaysSomethingUseful(t *testing.T) {
	got := FailureSentence("literature-review", "something nobody predicted")
	if !strings.Contains(got, "stopped before it finished") {
		t.Fatalf("got %q", got)
	}
}

func TestAWrongShapeFailureNamesTheMethodAndDoesNotAskForARetry(t *testing.T) {
	reason := "research: the report's sections do not follow the method: compare-sources needs one section per work"
	got := FailureSentence(methodCompareSources, reason)
	if !strings.Contains(got, "No comparison was written") {
		t.Fatalf("a comparison's shape failure did not say what was not written: %q", got)
	}
	if strings.Contains(got, "Trying again") {
		t.Fatalf("a deterministic shape failure asked the reader to retry: %q", got)
	}
	if !strings.HasSuffix(got, ".") {
		t.Fatalf("not a sentence: %q", got)
	}
	timeline := FailureSentence(methodTimeline, reason)
	if !strings.Contains(timeline, "No timeline was written") {
		t.Fatalf("a timeline's shape failure borrowed the comparison's words: %q", timeline)
	}
}

func TestAWrongShapeFailureHasItsOwnCode(t *testing.T) {
	reason := "research: the report's sections do not follow the method"
	if got := FailureCode(reason); got != "report_shape" {
		t.Fatalf("FailureCode = %q, want report_shape", got)
	}
}

func TestAWrongShapeIsNotRetriedByTheEngine(t *testing.T) {
	e := &Engine{}
	if got := e.maxAttemptsFor(ErrWrongShape); got != 1 {
		t.Fatalf("attempts for a wrong shape = %d, want 1: the writer already asked once", got)
	}
	if got := e.maxAttemptsFor(ErrNoInlineCitations); got != defaultMaxStepAttempts {
		t.Fatalf("attempts for a citation failure = %d, want the full budget", got)
	}
}

// TestFailureCodesAreStable pins the value a caller may switch on, so the prose can
// change without breaking code that reads the class.
func TestFailureCodesAreStable(t *testing.T) {
	cases := map[string]string{
		"research: report json: unexpected end of JSON input": "report_unwritten",
		"model: all providers failed: near-empty answer":      "model_unavailable",
		"research: no evidence":                               "no_evidence",
		"research: no_evidence_news_scope":                    "no_evidence",
		"research: unknown method \"x\"":                      "unknown_method",
		"a cause nobody predicted":                            "internal",
	}
	for reason, want := range cases {
		if got := FailureCode(reason); got != want {
			t.Errorf("FailureCode(%q) = %q, want %q", reason, got, want)
		}
	}
}

// TestRedactionRemovesCredentialsAndKeepsTheCause keeps the technical detail useful
// while making it safe to show. The detail exists to diagnose with, so it is not
// stripped to nothing; what must never survive is a credential.
func TestRedactionRemovesCredentialsAndKeepsTheCause(t *testing.T) {
	cases := map[string]string{
		"Authorization: Bearer sk-secret-123": "sk-secret-123",
		"Authorization: Basic dXNlcjpwYXNz":   "dXNlcjpwYXNz",
		"authorization: bearer sk-lower-456":  "sk-lower-456",
		"GET /v1?api_key=sk-query-789":        "sk-query-789",
		"upstream rejected token=sk-cli-012":  "sk-cli-012",
		"token=a token=b token=c":             "token=c",
	}
	for reason, secret := range cases {
		got := RedactTechnical(reason + " cause=timeout")
		if strings.Contains(got, secret) {
			t.Errorf("a credential survived %q: %q", reason, got)
		}
		if !strings.Contains(got, "timeout") {
			t.Errorf("the cause was lost from %q: %q", reason, got)
		}
		if !strings.Contains(got, "[redacted]") {
			t.Errorf("nothing marked as redacted in %q: %q", reason, got)
		}
	}
}

func TestRedactionKeepsTheTextBeforeAMarker(t *testing.T) {
	got := RedactTechnical("research: provider failed: Bearer sk-live-9 then gave up")
	if !strings.HasPrefix(got, "research: provider failed:") {
		t.Fatalf("the text before the marker was lost: %q", got)
	}
	if !strings.Contains(got, "then gave up") {
		t.Fatalf("the text after the marker was lost: %q", got)
	}
	if strings.Contains(got, "sk-live-9") {
		t.Fatalf("a credential survived: %q", got)
	}
}

// TestRedactionLeavesCleanTextAlone keeps the detail readable when there was never
// a credential in it: a redactor that mangles every message is worse than none.
func TestRedactionLeavesCleanTextAlone(t *testing.T) {
	const reason = "research: report json: unexpected end of JSON input"
	if got := RedactTechnical(reason); got != reason {
		t.Fatalf("RedactTechnical changed a clean cause: %q", got)
	}
}

// TestRedactionKeepsTheCauseAfterACredential covers the shape a real provider error
// takes: the credential first, then the reason. A scan that ran to the end of the
// message left a bare `Bearer [redacted]` and the detail said nothing.
func TestRedactionKeepsTheCauseAfterACredential(t *testing.T) {
	got := RedactTechnical("Bearer sk-live-1 research: report json: unexpected end of JSON input")
	if !strings.Contains(got, "unexpected end of JSON input") {
		t.Fatalf("the cause after the token was lost: %q", got)
	}
	if strings.Contains(got, "sk-live-1") {
		t.Fatalf("a credential survived: %q", got)
	}
}

// TestACredentialContainingAColonIsRemovedWhole is why a colon is not a terminator.
// A base64 secret can contain one, and stopping there would print the rest of it.
func TestACredentialContainingAColonIsRemovedWhole(t *testing.T) {
	got := RedactTechnical("api_key=abc:def:ghi then the call failed")
	if strings.Contains(got, "def") || strings.Contains(got, "ghi") {
		t.Fatalf("part of the credential survived: %q", got)
	}
	if !strings.Contains(got, "then the call failed") {
		t.Fatalf("the cause was lost: %q", got)
	}
}
