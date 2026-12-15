// The review budget scales with the prompt, because the reviewer now reads the evidence
// and a fixed ceiling was spent on reasoning before any verdict was written.

package research

import "testing"

func TestReviewBudgetScalesWithItsPrompt(t *testing.T) {
	small := reviewTokens(4_000)
	large := reviewTokens(40_000)

	if small < 16_000 {
		t.Fatalf("a short prompt got %d tokens, below the measured floor of 16000", small)
	}
	if large <= small {
		t.Fatalf("a ten-times-larger prompt got %d tokens against %d; the budget does not scale", large, small)
	}
	if large > 32_000 {
		t.Fatalf("the ceiling is %d, want at most 32000 so one call cannot be unbounded", large)
	}
}

func TestReviewBudgetCoversThePromptItReads(t *testing.T) {
	const promptChars = 30_000
	if budget := reviewTokens(promptChars); budget < promptChars/2 {
		t.Fatalf("a prompt of %d chars got a budget of %d, which cannot hold one token per two chars", promptChars, budget)
	}
}
