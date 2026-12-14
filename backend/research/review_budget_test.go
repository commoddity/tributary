package research

import (
	"context"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

// measuredReviewBudgetTokens is what a real review spent before writing no verdict.
const measuredReviewBudgetTokens = 16_000

func TestTheReviewAsksForShallowReasoningSoItsVerdictFitsTheBudget(t *testing.T) {
	fake := &scriptModel{texts: []string{`{"unsupported":[],"gaps":[]}`}}
	_, err := Review(context.Background(), store.ResearchJob{Question: "q"}, Plan{},
		report.Report{Question: "q"}, WriteDeps{Model: fake, Loader: prompts.Loader{}})
	if err != nil {
		t.Fatalf("review: %v", err)
	}
	if fake.lastReasoning != model.ReasoningEffortLow {
		t.Fatalf("the review asked for reasoning %q; at %d output tokens a deliberating review "+
			"spends the whole budget thinking and returns no verdict",
			fake.lastReasoning, measuredReviewBudgetTokens)
	}
}
