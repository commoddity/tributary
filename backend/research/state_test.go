package research

import (
	"errors"
	"testing"
)

func TestAllowed(t *testing.T) {
	for _, from := range States {
		for _, to := range States {
			for _, followUp := range []bool{false, true} {
				err := AllowedWithCaps("literature-review", from, to, 0, followUp, ReviewCaps{GapRounds: 2, RewriteRounds: 3})
				want := expected(from, to, followUp)
				if want && err != nil {
					t.Errorf("Allowed(%s, %s, followUp=%t) = %v, want nil", from, to, followUp, err)
				}
				if !want && err == nil {
					t.Errorf("Allowed(%s, %s, followUp=%t) = nil, want an error", from, to, followUp)
				}
			}
		}
	}
}

func expected(from, to State, followUp bool) bool {
	if from == to || Terminal(from) {
		return false
	}
	if to == Failed || to == Cancelled {
		return true
	}
	for _, tr := range Transitions {
		if tr.From == from && tr.To == to {
			if tr.PostHarvestReview || tr.DirectOnly || (tr.FollowUpOnly && !followUp) || tr.RewriteDone {
				continue
			}
			return true
		}
	}
	return false
}

func TestFollowUpMaySkipTheCheckpoint(t *testing.T) {
	if err := Allowed(Planning, Harvesting, 0, true); err != nil {
		t.Fatalf("a follow-up may skip review: %v", err)
	}
	if err := Allowed(Planning, Harvesting, 0, false); err == nil {
		t.Fatal("a plain job reached harvesting without review")
	}
	if err := Allowed(Planning, AwaitingReview, 0, true); err != nil {
		t.Fatalf("a follow-up may still stop: %v", err)
	}
}

func TestReviewCap(t *testing.T) {
	caps := ReviewCaps{GapRounds: 1, RewriteRounds: 1}
	if err := AllowedWithCaps("literature-review", Reviewing, Harvesting, 0, false, caps); err != nil {
		t.Fatalf("round 1: %v", err)
	}
	if err := AllowedWithCaps("literature-review", Reviewing, Harvesting, 1, false, caps); !errors.Is(err, ErrReviewCap) {
		t.Fatalf("round 2: %v, want ErrReviewCap", err)
	}
}

func TestBudgetRoute(t *testing.T) {
	tests := []struct {
		name     string
		from     State
		evidence int
		want     State
	}{
		{name: "harvesting with evidence writes", from: Harvesting, evidence: 2, want: Writing},
		{name: "harvesting without evidence fails", from: Harvesting, evidence: 0, want: Failed},
		{name: "writing finishes in review", from: Writing, evidence: 2, want: Reviewing},
		{name: "writing without evidence fails", from: Writing, evidence: 0, want: Failed},
		{name: "reviewing finishes done", from: Reviewing, evidence: 2, want: Done},
		{name: "reviewing without evidence fails", from: Reviewing, evidence: 0, want: Failed},
		{name: "planning fails", from: Planning, evidence: 0, want: Failed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BudgetRoute(tt.from, tt.evidence)
			if got != tt.want {
				t.Fatalf("BudgetRoute(%s, %d) = %s, want %s", tt.from, tt.evidence, got, tt.want)
			}
			if err := AllowedFor("literature-review", tt.from, got, 0, false); err != nil {
				t.Fatalf("BudgetRoute(%s, %d) = %s is not an allowed transition: %v", tt.from, tt.evidence, got, err)
			}
		})
	}
}

// TestEveryStateReachable proves the table has no island: a state a reader can
// see but the machine cannot enter is dead vocabulary in the UI and the logs.
func TestEveryStateReachable(t *testing.T) {
	seen := map[State]bool{Planning: true}
	changed := true
	for changed {
		changed = false
		for _, tr := range Transitions {
			if seen[tr.From] && !seen[tr.To] {
				seen[tr.To] = true
				changed = true
			}
		}
		if !seen[Failed] {
			seen[Failed] = true
			changed = true
		}
		if !seen[Cancelled] {
			seen[Cancelled] = true
			changed = true
		}
	}
	for _, s := range States {
		if !seen[s] {
			t.Errorf("%s is unreachable from %s", s, Planning)
		}
	}
}

// TestTerminalStatesAbsorb proves a finished job cannot move: every exit from
// Done, Failed or Cancelled is refused.
func TestTerminalStatesAbsorb(t *testing.T) {
	for _, from := range []State{Done, Failed, Cancelled} {
		for _, to := range States {
			if err := Allowed(from, to, 0, true); err == nil {
				t.Errorf("%s → %s is allowed; a finished job must not move", from, to)
			}
		}
	}
}

// TestDeclaredStatesAreComplete proves States lists every constant the package
// declares, so a new state cannot be added without appearing in the diagram.
func TestDeclaredStatesAreComplete(t *testing.T) {
	declared := []State{Planning, AwaitingReview, Harvesting, Writing, Reviewing, Done, Failed, Cancelled}
	if len(declared) != len(States) {
		t.Fatalf("States has %d entries, the package declares %d", len(States), len(declared))
	}
	for i, s := range declared {
		if States[i] != s {
			t.Errorf("States[%d] = %s, want %s", i, States[i], s)
		}
	}
}

// TestRunnableExcludesHumanAndTerminal proves a worker never claims the
// checkpoint or a finished job.
func TestRunnableExcludesHumanAndTerminal(t *testing.T) {
	for _, s := range []State{AwaitingReview, Done, Failed, Cancelled} {
		if Runnable(s) {
			t.Errorf("Runnable(%s) = true; a worker must not claim it", s)
		}
	}
}

func TestAllowedForDirectMethod(t *testing.T) {
	if err := AllowedFor(simpleRetrievalMethod, Planning, Done, 0, false); err != nil {
		t.Fatalf("simple-retrieval plan to done: %v", err)
	}
	if err := AllowedFor("literature-review", Planning, Done, 0, false); !errors.Is(err, ErrTransition) {
		t.Fatalf("literature-review plan to done = %v, want ErrTransition", err)
	}
	if err := AllowedFor("literature-review", Planning, AwaitingReview, 0, false); err != nil {
		t.Fatalf("literature-review plan to review: %v", err)
	}
}
