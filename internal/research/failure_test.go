package research

import (
	"strings"
	"testing"
)

// TestFailureSentenceIsASentenceNotAnEngineError is the difference between a
// notification a reader can act on and the engine's own wording.
//
// "research: report json: unexpected end of JSON input" is precise and it is not
// something to put in front of a reader. The mapping is by cause so the sentence
// does not change with the provider's part of the message.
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
		{"research: unknown method \"astrology\"", "does not have loaded"},
		{"research: plan has 9 ideas, the most a checkpoint shows is 8", "rejected"},
	}
	for _, c := range cases {
		got := FailureSentence("literature-review", c.reason)
		if !strings.Contains(got, c.want) {
			t.Errorf("FailureSentence(%q) = %q, want it to mention %q", c.reason, got, c.want)
		}
		// A sentence: capitalised, ends with a full stop, and carries no package
		// prefix from the error it came from.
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

// TestFailureCodesAreStable pins the value a caller may switch on, so the prose can
// change without breaking code that reads the class.
func TestFailureCodesAreStable(t *testing.T) {
	cases := map[string]string{
		"research: report json: unexpected end of JSON input": "report_unwritten",
		"model: all providers failed: near-empty answer":      "model_unavailable",
		"research: no evidence":                               "no_evidence",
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
		// The common header shape. A bare `Bearer` word is not the credential, so
		// keeping it and dropping the token is both truthful and safe.
		"Authorization: Bearer sk-secret-123": "sk-secret-123",
		// A scheme other than Bearer, which the first version left intact.
		"Authorization: Basic dXNlcjpwYXNz": "dXNlcjpwYXNz",
		// Lowercase, because a struct dump does not promise capitalisation.
		"authorization: bearer sk-lower-456": "sk-lower-456",
		// A query-string or config key, with and without the separator.
		"GET /v1?api_key=sk-query-789":       "sk-query-789",
		"upstream rejected token=sk-cli-012": "sk-cli-012",
		// Repeated, which the naive rescan looped on forever.
		"token=a token=b token=c": "token=c",
	}
	for reason, secret := range cases {
		// The cause leads, so losing it cannot be hidden by the prefix. The first
		// version of this test appended the cause and then asserted it was present,
		// which passed even when redaction had eaten the whole message.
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

// TestRedactionKeepsTheTextBeforeAMarker is the regression guard for a builder that
// dropped everything it had not yet copied. With `model: failed` ahead of the
// marker, a redaction that only wrote from the marker onward returned a bare
// `Bearer [redacted]` and threw the cause away — the detail became decorative.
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
