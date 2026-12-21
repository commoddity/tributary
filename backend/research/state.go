// Package research runs a research job as a Postgres-backed state machine.
package research

import (
	"fmt"
	"strings"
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

// Transition is one move the machine allows.
type Transition struct {
	From State
	To   State
	// FollowUpOnly marks the edge a research-further turn may take and a plain
	// question may not: it plans and harvests in one request, with no checkpoint.
	FollowUpOnly bool
	// OnReviewCap marks the review edge, which a third round may not take.
	OnReviewCap bool
	RewriteCap  bool
	DirectOnly  bool
}

// Transitions is every allowed move. Allowed refuses anything absent from it,
// except the two universal edges into Failed and Cancelled.
var Transitions = []Transition{
	{From: Planning, To: AwaitingReview},
	{From: Planning, To: Harvesting, FollowUpOnly: true},
	{From: AwaitingReview, To: Harvesting},
	{From: Harvesting, To: Writing},
	{From: Writing, To: Reviewing},
	{From: Reviewing, To: Done},
	{From: Reviewing, To: Harvesting, OnReviewCap: true},
	{From: Reviewing, To: Writing, OnReviewCap: true, RewriteCap: true},
	{From: Planning, To: Done, DirectOnly: true},
}

// Allowed reports whether the machine permits from → to. A terminal state has no
// exit, including to itself. It is the method-agnostic check; engine callers use
// AllowedFor so a direct-only edge stays closed to every other method.
func Allowed(from, to State, reviewRounds int, followUp bool) error {
	return AllowedFor("", from, to, reviewRounds, followUp)
}

// AllowedFor reports whether the method permits from → to. DirectOnly edges are
// allowed only for simpleRetrievalMethod.
func AllowedFor(method string, from, to State, reviewRounds int, followUp bool) error {
	if from == to || Terminal(from) {
		return fmt.Errorf("%w: %s to %s", ErrTransition, from, to)
	}
	if to == Cancelled || to == Failed {
		return nil
	}
	for _, t := range Transitions {
		if t.From != from || t.To != to {
			continue
		}
		if t.DirectOnly && !strings.EqualFold(strings.TrimSpace(method), simpleRetrievalMethod) {
			continue
		}
		if t.FollowUpOnly && !followUp {
			continue
		}
		if t.OnReviewCap {
			limit := 2
			if t.RewriteCap {
				limit = rewriteRoundCap
			}
			if reviewRounds >= limit {
				return fmt.Errorf("%w: %d rounds already used", ErrReviewCap, reviewRounds)
			}
		}
		return nil
	}
	return fmt.Errorf("%w: %s to %s", ErrTransition, from, to)
}

// BudgetRoute is where a job goes when spend passes its budget. The route is
// always legal from the current state: writing finishes in reviewing so its saved
// report survives, reviewing finishes done, and harvesting writes only when it
// already has evidence. Anything else fails.
func BudgetRoute(from State, evidenceCount int) State {
	switch from {
	case Writing:
		if evidenceCount > 0 {
			return Reviewing
		}
		return Failed
	case Reviewing:
		if evidenceCount > 0 {
			return Done
		}
		return Failed
	case Harvesting:
		if evidenceCount > 0 {
			return Writing
		}
		return Failed
	default:
		return Failed
	}
}

// Terminal is a state with no exit.
func Terminal(s State) bool {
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
