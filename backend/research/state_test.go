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
			err := Allowed(from, to, 0)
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

func TestReviewCap(t *testing.T) {
	if err := Allowed(Reviewing, Harvesting, 1); err != nil {
		t.Fatalf("round 2: %v", err)
	}
	err := Allowed(Reviewing, Harvesting, 2)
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
