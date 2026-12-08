// The publication gate.
//
// A report existing is not the same as a number being publishable. This is the
// difference between the two, and every rule here exists because publishing without it
// would make a claim the run did not earn: a score nobody calibrated, a calibration
// written by a model, or a private set's numbers presented as a public result.
package evals

import (
	"fmt"
	"strings"
)

// MinimumLabelledAnswers is the calibration bar the intent sets: a small human-labelled
// subset of at least thirty answers.
const MinimumLabelledAnswers = 30

// Publishable reports why a report may not be published, or nil when it may.
//
// setPath is the set path the run used. It is checked rather than the report's hash
// because only the caller knows where the set came from, and a report over a private
// set must never be presented as a public result whatever its numbers say.
func Publishable(r Report, setPath string) error {
	var problems []string

	if !IsPublicSet(setPath) {
		problems = append(problems,
			"the set is not the committed public set, so its numbers are not a public result")
	}

	switch {
	case r.Calibration == nil:
		problems = append(problems,
			"the run is not calibrated: there are no human labels, so a judged score cannot be published as reliability")
	case r.Calibration.Source != SourceHuman:
		problems = append(problems,
			"the calibration labels are not human: they measure whether two models agree, not whether the judge agrees with a person")
	case r.Calibration.AnswersCompared < MinimumLabelledAnswers:
		problems = append(problems,
			fmt.Sprintf("the calibration compared %d answers, and the bar is %d",
				r.Calibration.AnswersCompared, MinimumLabelledAnswers))
	}

	if strings.TrimSpace(r.Config.JudgeModel) == "" {
		problems = append(problems, "no judge model is recorded, so the score cannot be traced to what produced it")
	}

	// A research row that reports judged dimensions must have the answers behind them.
	//
	// The original rule refused any dimensions on the research arm, because the arm counted
	// completion and never called a judge — so dimensions could only have come from a later
	// change that added the claim without measuring it. The arm now loads each finished
	// job's report and judges it, so the invariant is narrower and more useful: a dimension
	// with no judged answers under it is a score nothing produced.
	if r.Comparison != nil {
		for _, b := range r.Comparison.Baselines {
			if b.Baseline != BaselineResearch {
				continue
			}
			if len(b.Dimensions) == 0 {
				continue
			}
			judged := 0
			for _, a := range b.Answers {
				if a.Err == "" && len(a.Judgement.Verdicts) > 0 {
					judged++
				}
			}
			if judged == 0 {
				problems = append(problems,
					"the research arm reports judged dimensions but carries no judged answer; "+
						"publish its cost and completion, not a score")
			}
		}
	}

	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("evals: this report may not be published: %s", strings.Join(problems, "; "))
}
