package clarify

import "testing"

func TestClaimFor_returnsTheVerifiedSentence(t *testing.T) {
	text := "First sentence [1]. The state is the product of society [2]. Last sentence [3]."
	if got := ClaimFor(text, 2); got != "The state is the product of society." {
		t.Fatalf("claim %q", got)
	}
	if got := ClaimFor(text, 9); got != "" {
		t.Fatalf("missing marker claim %q", got)
	}
}

func TestClaimFor_stripsMarkersAndClampsLongSentences(t *testing.T) {
	long := "Alpha [1] " + stringsRepeat("word ", 80) + " end [2]."
	got := ClaimFor(long, 2)
	if got == "" || got[len(got)-3:] != "…" {
		t.Fatalf("long claim %q", got)
	}
	if got2 := ClaimFor("A [1] claim with **bold**.", 1); got2 != "A claim with **bold**." {
		t.Fatalf("clean claim %q", got2)
	}
}

func stringsRepeat(s string, n int) string {
	out := ""
	for i := 0; i < n; i++ {
		out += s
	}
	return out
}
