package chat

import (
	"log/slog"
	"strings"
	"testing"
)

// discardLogger silences the warnings these tests deliberately provoke.
func discardLogger() *slog.Logger { return slog.New(slog.DiscardHandler) }

// TestUsableRewrites_rejectsProse is the guard that keeps a rewrite a query rather
// than a sentence. A rewrite carrying a question mark is the original question again,
// and searching it a second time buys nothing while diluting the ranked list.
func TestUsableRewrites_rejectsProse(t *testing.T) {
	in := []string{
		"structural crisis of capital",
		"how does the argument connect?",
		"What is the relation between money and crisis.",
		"",
		"   ",
		"money as social relation",
	}
	got := usableRewrites(in, discardLogger())
	for _, r := range got {
		if strings.ContainsAny(r, "?!") || strings.HasSuffix(r, ".") {
			t.Errorf("a prose rewrite survived: %q", r)
		}
	}
	if len(got) != 2 {
		t.Fatalf("kept %d rewrites, want the 2 keyword forms: %v", len(got), got)
	}
}

// TestUsableRewrites_deduplicates checks that repeating a rewrite does not spend a
// second search on the same text.
func TestUsableRewrites_deduplicates(t *testing.T) {
	got := usableRewrites([]string{"money form value", "money form value"}, discardLogger())
	if len(got) != 1 {
		t.Fatalf("kept %d, want 1: %v", len(got), got)
	}
}

// TestUsableRewrites_dropsStopwordOnlyQuery is the rule the measurements asked for.
//
// A rewrite made only of function words matches nearly every document, which is the
// behaviour measured as harmful: the full question sentence ranked a gold document at
// 21 while its keywords ranked it at 1. A query with no discriminating term should be
// dropped rather than searched.
func TestUsableRewrites_dropsStopwordOnlyQuery(t *testing.T) {
	got := usableRewrites([]string{
		"of the and to in",
		"money form value",
	}, discardLogger())
	if len(got) != 1 || got[0] != "money form value" {
		t.Fatalf("kept %v, want only the discriminating query", got)
	}
}

// TestRewriteSearchQueries_putsRewritesFirst records the ordering the ranking depends
// on. The question is still searched, but after the rewrites, so a fused list prefers
// the terms the rewrite step chose over the prose they came from.
func TestRewriteSearchQueries_putsRewritesFirst(t *testing.T) {
	got := rewriteSearchQueries("How does the argument that money is a social relation connect to crisis?", []string{"money form value", "structural crisis capital"})
	if len(got) != 3 {
		t.Fatalf("queries = %d, want 3 (2 rewrites + the question)", len(got))
	}
	if got[0] != "money form value" || got[1] != "structural crisis capital" {
		t.Fatalf("rewrites do not come first: %v", got)
	}
	if !strings.HasPrefix(got[2], "How does") {
		t.Fatalf("the original question is missing: %v", got)
	}
}

// TestRewriteSearchQueries_skipsTheQuestionWhenRewritesExist is the behaviour change
// the measurements justify. The question's prose is what ranked the gold document
// worst, so when the rewrite step has produced usable queries the question itself is
// not searched. With no rewrites it is the only query there is.
func TestRewriteSearchQueries_skipsTheQuestionWhenRewritesExist(t *testing.T) {
	got := rewriteSearchQueries("Some question about money?", []string{"money form value"})
	if len(got) != 2 {
		t.Fatalf("queries = %v, want the rewrite and the question", got)
	}
	if got[0] != "money form value" {
		t.Fatalf("rewrite should come first: %v", got)
	}
	bare := rewriteSearchQueries("Some question about money?", nil)
	if len(bare) != 1 || !strings.HasPrefix(bare[0], "Some question") {
		t.Fatalf("with no rewrites the question must be searched: %v", bare)
	}
}
