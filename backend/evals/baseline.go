// Baselines: the alternatives a report compares Tributary against.
package evals

import (
	"fmt"
	"sort"
	"strings"
)

// Baseline names one system a run compares.
type Baseline string

const (
	// BaselineResearch drives a real research job: plan, harvest, write. It is the
	// product's primary arm, because research is the only path a reader can take.
	BaselineResearch Baseline = "research"
	// BaselineGrounded answers through the clarification answerer over corpus-wide
	// retrieval. It is one retrieval and one generation, so it is the cheap
	// comparison arm.
	BaselineGrounded Baseline = "grounded"
	// BaselinePlainLLM answers the same question from the same model with no
	// retrieval at all. It is never scored on the citation dimensions.
	BaselinePlainLLM Baseline = "plain_llm"
	// BaselineClarification answers a follow-up from a finished report's cited
	// evidence (Gather + AnswerFrom). It searches only that report's documents,
	// so it has no gold retrieval score.
	BaselineClarification Baseline = "clarification"
)

var validBaselines = map[Baseline]bool{
	BaselineResearch:      true,
	BaselineGrounded:      true,
	BaselinePlainLLM:      true,
	BaselineClarification: true,
}

// ParseBaselines reads a comma-separated list of baseline names.
func ParseBaselines(list string) ([]Baseline, error) {
	out := make([]Baseline, 0, len(validBaselines))
	seen := make(map[Baseline]bool, len(validBaselines))
	for _, raw := range strings.Split(list, ",") {
		name := Baseline(strings.TrimSpace(raw))
		if name == "" {
			continue
		}
		if !validBaselines[name] {
			return nil, fmt.Errorf("evals: unknown baseline %q; known baselines are %s",
				name, strings.Join(knownBaselineNames(), ", "))
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out, nil
}

// knownBaselineNames lists the accepted names in a stable order, for an error and
// for help text that must not depend on map iteration.
func knownBaselineNames() []string {
	out := make([]string, 0, len(validBaselines))
	for name := range validBaselines {
		out = append(out, string(name))
	}
	sort.Strings(out)
	return out
}

// KnownBaselines returns every accepted baseline name, sorted.
func KnownBaselines() []string { return knownBaselineNames() }

// ScoresRetrieval reports whether a baseline produces ranked ids that retrieval
// metrics describe. A plain-model baseline produces an answer and no ranking, so a
// recall figure for it would be a zero about nothing.
func (b Baseline) ScoresRetrieval() bool {
	return b == BaselineResearch || b == BaselineGrounded
}

// ScoresAnswers reports whether a baseline produces an answer a judge can read.
func (b Baseline) ScoresAnswers() bool {
	return b == BaselineResearch || b == BaselineGrounded || b == BaselinePlainLLM || b == BaselineClarification
}

// Ungrounded reports whether the baseline answers without retrieval, which is what
// decides its rubric.
func (b Baseline) Ungrounded() bool {
	return b == BaselinePlainLLM
}
