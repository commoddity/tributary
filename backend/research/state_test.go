package research

import (
	"errors"
	"testing"
)

func TestAllowed(t *testing.T) {
	ok := map[[2]State]bool{
		{Planning, AwaitingReview}:   true,
		{AwaitingReview, Harvesting}: true,
		{Harvesting, Writing}:        true,
		{Writing, Reviewing}:         true,
		{Reviewing, Done}:            true,
		{Reviewing, Harvesting}:      true,
	}
	for _, from := range States {
		for _, to := range States {
			err := Allowed(from, to, 0, false)
			want := ok[[2]State{from, to}] || (!terminalState(from) && from != to && (to == Failed || to == Cancelled))
			if want && err != nil {
				t.Errorf("Allowed(%s, %s) = %v, want nil", from, to, err)
			}
			if !want && err == nil {
				t.Errorf("Allowed(%s, %s) = nil, want an error", from, to)
			}
		}
	}
}

// TestFollowUpMaySkipTheCheckpoint is the edge research further needs: a follow-up
// plans and harvests in one request, while a plain question still stops for review.
func TestFollowUpMaySkipTheCheckpoint(t *testing.T) {
	if err := Allowed(Planning, Harvesting, 0, true); err != nil {
		t.Fatalf("a follow-up may skip review: %v", err)
	}
	// The same move without the flag is the regression this guards: a first question
	// that skips its checkpoint is the feature inverted.
	if err := Allowed(Planning, Harvesting, 0, false); err == nil {
		t.Fatal("a plain job reached harvesting without review")
	}
	if err := Allowed(Planning, AwaitingReview, 0, true); err != nil {
		t.Fatalf("a follow-up may still stop: %v", err)
	}
}

func TestReviewCap(t *testing.T) {
	if err := Allowed(Reviewing, Harvesting, 1, false); err != nil {
		t.Fatalf("round 2: %v", err)
	}
	err := Allowed(Reviewing, Harvesting, 2, false)
	if !errors.Is(err, ErrReviewCap) {
		t.Fatalf("round 3: %v, want ErrReviewCap", err)
	}
}

func TestBudgetRoute(t *testing.T) {
	if got := BudgetRoute(0); got != Failed {
		t.Fatalf("no evidence: %s", got)
	}
	if got := BudgetRoute(2); got != Writing {
		t.Fatalf("evidence: %s", got)
	}
}

func terminalState(s State) bool {
	return s == Done || s == Failed || s == Cancelled
}
