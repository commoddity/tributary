// Package research runs a research job as a Postgres-backed state machine.
package research

import (
	"errors"
	"fmt"
)

// State is one place a research job can be.
type State string

const (
	Planning       State = "planning"
	AwaitingReview State = "awaiting_review"
	Harvesting     State = "harvesting"
	Writing        State = "writing"
	Reviewing      State = "reviewing"
	Done           State = "done"
	Failed         State = "failed"
	Cancelled      State = "cancelled"
)

// States is every state, in the order tests walk them.
var States = []State{
	Planning, AwaitingReview, Harvesting, Writing, Reviewing, Done, Failed, Cancelled,
}

// ErrTransition is a forbidden move. The text names the two states.
var ErrTransition = errors.New("research: forbidden transition")

// ErrReviewCap is a third reviewing → harvesting move.
var ErrReviewCap = errors.New("research: review round cap")

// Allowed reports whether a job in from, which has already taken reviewRounds
// trips from reviewing back to harvesting, may move to to.
//
// followUp permits planning -> harvesting, which is how a follow-up skips the
// checkpoint. The edge is not reachable for a plain job, so a first question still
// cannot skip review.
func Allowed(from, to State, reviewRounds int, followUp bool) error {
	if from == to {
		return fmt.Errorf("%w: %s to %s", ErrTransition, from, to)
	}
	if terminal(from) {
		return fmt.Errorf("%w: %s to %s", ErrTransition, from, to)
	}
	if to == Cancelled || to == Failed {
		return nil
	}
	switch {
	case from == Planning && to == AwaitingReview:
		return nil
	case from == Planning && to == Harvesting && followUp:
		// A follow-up is a continuation: its plan was drafted and approved in the
		// same request, so there is no checkpoint for the reader to pass.
		return nil
	case from == AwaitingReview && to == Harvesting:
		return nil
	case from == Harvesting && to == Writing:
		return nil
	case from == Writing && to == Reviewing:
		return nil
	case from == Reviewing && to == Done:
		return nil
	case from == Reviewing && to == Harvesting:
		if reviewRounds >= 2 {
			return fmt.Errorf("%w: %d rounds already used", ErrReviewCap, reviewRounds)
		}
		return nil
	default:
		return fmt.Errorf("%w: %s to %s", ErrTransition, from, to)
	}
}

// BudgetRoute is where a job goes when spend passes its budget.
// Evidence already gathered is written up. None means the job has failed.
func BudgetRoute(evidenceCount int) State {
	if evidenceCount > 0 {
		return Writing
	}
	return Failed
}

func terminal(s State) bool {
	return s == Done || s == Failed || s == Cancelled
}

// Runnable is a state a worker may claim. The human holds awaiting_review.
func Runnable(s State) bool {
	switch s {
	case Planning, Harvesting, Writing, Reviewing:
		return true
	default:
		return false
	}
}
