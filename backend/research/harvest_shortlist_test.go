package research

import (
	"testing"

	"github.com/commoddity/tributary/backend/search"
)

// TestShortlistTokens_growsWithThePrompt guards the sizing rule that the measured truncations
// exposed: every one had reasoning_tokens exactly equal to max_tokens, so the ceiling was the
// limit rather than the judgement.
func TestShortlistTokens_growsWithThePrompt(t *testing.T) {
	small := shortlistTokens(4_000)
	large := shortlistTokens(16_000)
	if large <= small {
		t.Fatalf("a four-times-larger prompt got %d tokens against %d; the budget does not scale", large, small)
	}
	if large > 16_000 {
		t.Fatalf("the ceiling is %d, want at most 16000 so one call cannot be unbounded", large)
	}
}

// TestShortlistTokens_coversTheObservedTruncations is the regression for the measured failures.
func TestShortlistTokens_coversTheObservedTruncations(t *testing.T) {
	for _, promptChars := range []int{7_551, 16_576} {
		budget := shortlistTokens(promptChars)
		if budget*2 < promptChars {
			t.Fatalf("prompt of %d chars: a doubled budget of %d is less than one token per char",
				promptChars, budget*2)
		}
	}
}

// TestReadTokens_isNotFarBelowShortlist keeps the two stage budgets from drifting apart: both
// stages now retry on truncation, but a stage that starts much smaller will truncate more often
// for no reason.
func TestReadTokens_isNotFarBelowShortlist(t *testing.T) {
	const prompt = 10_000
	if readTokens(prompt) < shortlistTokens(prompt)/2 {
		t.Fatalf("stage-two budget %d is far below stage-one %d for the same input",
			readTokens(prompt), shortlistTokens(prompt))
	}
}

// TestTopHits_isBoundedByWhatStageTwoReads keeps the truncation fallback from reading the whole
// result set: the fallback exists to salvage a sub-question, not to bypass the shortlist.
func TestTopHits_isBoundedByWhatStageTwoReads(t *testing.T) {
	hits := make([]search.Hit, 0, 20)
	for i := 0; i < 20; i++ {
		hits = append(hits, search.Hit{DocumentID: int64(i + 1), Title: "A Work",
			ChunkIDs: []int64{int64(i + 1)}})
	}
	got := topHits(hits)
	if len(got) == 0 || len(got) >= len(hits) {
		t.Fatalf("topHits returned %d of %d; it must keep a bounded subset", len(got), len(hits))
	}
	if got[0].DocumentID != hits[0].DocumentID {
		t.Fatalf("topHits dropped the first-ranked hit: got document %d", got[0].DocumentID)
	}
}

// TestTopHits_skipsAHitItCannotRead is the behaviour the test above depends on: a result with no
// chunk id has nothing to fetch, so including it in the fallback would ask stage two to read a
// passage that does not exist.
func TestTopHits_skipsAHitItCannotRead(t *testing.T) {
	hits := []search.Hit{
		{DocumentID: 1, Title: "No chunks"},
		{DocumentID: 2, Title: "Readable", ChunkIDs: []int64{20}},
	}
	got := topHits(hits)
	if len(got) != 1 || got[0].DocumentID != 2 {
		t.Fatalf("got %+v, want only the readable hit", got)
	}
}
