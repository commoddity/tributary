package evals

import "fmt"

// RegressionOutcome names how a regression pass ended.
type RegressionOutcome string

const (
	OutcomeComplete RegressionOutcome = "complete"
	OutcomePartial  RegressionOutcome = "partial"
	OutcomeCapped   RegressionOutcome = "capped"
)

// RegressionArm is a single arm's outcome in a regression pass.
type RegressionArm struct {
	Baseline Baseline
	CostUSD  float64
	Scored   int
}

// RegressionPass describes one operator-started regression run.
type RegressionPass struct {
	Set       Set
	SetPath   string
	MaxCost   float64
	Baselines []Baseline
}

// RegressionResult is what a regression pass reports back to the operator.
type RegressionResult struct {
	Completed bool
	Outcome   RegressionOutcome
	CostUSD   float64
	Questions int
	Scored    int
	Skipped   int
	Arms      []RegressionArm
	Notes     []string
}

// Validate checks that a pass can be started: a set, a positive cost cap, and at
// least one known baseline.
func (p RegressionPass) Validate() error {
	if len(p.Set.Questions) == 0 {
		return fmt.Errorf("evals: regression pass needs a question set")
	}
	if p.MaxCost <= 0 {
		return fmt.Errorf("evals: regression pass needs a positive cost cap, got %v", p.MaxCost)
	}
	if len(p.Baselines) == 0 {
		return fmt.Errorf("evals: regression pass needs at least one baseline")
	}
	for _, b := range p.Baselines {
		if !validBaselines[b] {
			return fmt.Errorf("evals: unknown baseline %q", b)
		}
	}
	return nil
}

// OutcomeFor classifies a finished pass from how much of the set was scored and
// whether the cap stopped it.
func OutcomeFor(maxCost, cost float64, skipped, scored int) RegressionOutcome {
	if maxCost > 0 && cost >= maxCost {
		return OutcomeCapped
	}
	if skipped > 0 {
		return OutcomePartial
	}
	if scored == 0 {
		return OutcomePartial
	}
	return OutcomeComplete
}

// NewRegressionResult builds the operator-facing summary for a finished pass.
func NewRegressionResult(p RegressionPass, cost float64, skipped, scored int, arms []RegressionArm, notes []string) RegressionResult {
	outcome := OutcomeFor(p.MaxCost, cost, skipped, scored)
	return RegressionResult{
		Completed: outcome == OutcomeComplete,
		Outcome:   outcome,
		CostUSD:   cost,
		Questions: len(p.Set.Questions),
		Scored:    scored,
		Skipped:   skipped,
		Arms:      arms,
		Notes:     notes,
	}
}

// Summary renders the one-line completion report for an operator.
func (r RegressionResult) Summary() string {
	return fmt.Sprintf("outcome: %s  scored: %d/%d  skipped: %d  cost_usd: %.4f",
		r.Outcome, r.Scored, r.Questions, r.Skipped, r.CostUSD)
}
