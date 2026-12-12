package research

import "testing"

// measuredReviewReasoningTokens is the reasoning a real review spent before any output.
const measuredReviewReasoningTokens = 2_500

func TestTheReviewAsksForMoreThanItsReasoningNeeds(t *testing.T) {
	if reviewTokens <= measuredReviewReasoningTokens*3 {
		t.Fatalf("review budget = %d, want a wide margin over the %d reasoning tokens a measured review spent before it wrote a verdict",
			reviewTokens, measuredReviewReasoningTokens)
	}
}
