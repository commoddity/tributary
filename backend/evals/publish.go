// The publication gate.
package evals

import (
	"fmt"
	"strings"
)

// MinimumLabelledAnswers is the calibration bar the intent sets: a small human-labelled
// subset of at least thirty answers.
const MinimumLabelledAnswers = 30

// Publishable reports why a report may not be published, or nil when it may.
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
