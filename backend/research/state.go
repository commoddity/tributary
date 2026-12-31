// Package research runs a research job as a Postgres-backed state machine.
package research

import (
	"fmt"
	"strings"

	"github.com/commoddity/tributary/backend/database/store"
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
	OnReviewCap       bool
	RewriteCap        bool
	DirectOnly        bool
	RewriteDone       bool
	PostHarvestReview bool
}

// Transitions is every allowed move. Allowed refuses anything absent from it,
// except the two universal edges into Failed and Cancelled.
var Transitions = []Transition{
	{From: Planning, To: AwaitingReview},
	{From: Planning, To: Harvesting, FollowUpOnly: true},
	{From: AwaitingReview, To: Harvesting},
	{From: AwaitingReview, To: Writing, PostHarvestReview: true},
	{From: Harvesting, To: AwaitingReview, PostHarvestReview: true},
	{From: Harvesting, To: Writing},
	{From: Writing, To: Reviewing},
	{From: Writing, To: Done, RewriteDone: true},
	{From: Reviewing, To: Done},
	{From: Reviewing, To: Harvesting, OnReviewCap: true},
	{From: Reviewing, To: Writing, OnReviewCap: true, RewriteCap: true},
	{From: Planning, To: Done, DirectOnly: true},
}

// ReviewCaps bounds how many review rounds may send a job back to search or
// back to the writer. A zero cap still runs the review as a final verdict but
// never sends the job back.
type ReviewCaps struct {
	GapRounds     int
	RewriteRounds int
}

// DefaultReviewCaps is the cap pair used when no configuration sets one.
func DefaultReviewCaps() ReviewCaps {
	return ReviewCaps{GapRounds: 0, RewriteRounds: 1}
}

// ReviewAllowed reports whether a review round at reviewRounds may run.
func (c ReviewCaps) ReviewAllowed(reviewRounds int) bool {
	return reviewRounds <= 0 || reviewRounds < max(c.GapRounds, c.RewriteRounds)
}

// RewriteDone reports whether a written revision at reviewRounds has no review round left.
func (c ReviewCaps) RewriteDone(reviewRounds int) bool {
	return reviewRounds > 0 && reviewRounds >= max(c.GapRounds, c.RewriteRounds)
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
	return AllowedWithCaps(method, from, to, reviewRounds, followUp, DefaultReviewCaps())
}

// AllowedWithCaps is AllowedFor with explicit review-loop caps.
func AllowedWithCaps(method string, from, to State, reviewRounds int, followUp bool, caps ReviewCaps) error {
	return allowed(method, from, to, reviewRounds, followUp, caps, false)
}

// AllowedWithCheckpoint is AllowedWithCaps plus the post-harvest checkpoint
// context: the post_harvest edges exist only while the job carries that marker.
func AllowedWithCheckpoint(method string, from, to State, reviewRounds int, followUp bool, caps ReviewCaps, checkpoint string) error {
	return allowed(method, from, to, reviewRounds, followUp, caps, checkpoint == store.CheckpointPostHarvest)
}

func allowed(method string, from, to State, reviewRounds int, followUp bool, caps ReviewCaps, postHarvest bool) error {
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
		if t.PostHarvestReview != postHarvest {
			continue
		}
		if t.DirectOnly && !strings.EqualFold(strings.TrimSpace(method), simpleRetrievalMethod) {
			continue
		}
		if t.FollowUpOnly && !followUp {
			continue
		}
		if t.RewriteDone && !caps.RewriteDone(reviewRounds) {
			continue
		}
		if t.OnReviewCap {
			limit := caps.GapRounds
			if t.RewriteCap {
				limit = caps.RewriteRounds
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
