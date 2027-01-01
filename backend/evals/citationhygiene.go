package evals

import "regexp"

var citationMarkerPattern = regexp.MustCompile(`\[\d+\]`)

// ApplyCitationHygiene downgrades faithfulness and citation_precision when the
// answer carries no citation marker at all: no model call can overrule the
// absence of every citation.
func ApplyCitationHygiene(j *Judgement, answer string) {
	if citationMarkerPattern.MatchString(answer) {
		return
	}
	for i, v := range j.Verdicts {
		switch v.Dimension {
		case DimFaithfulness, DimCitationPrecision:
			if v.Pass {
				v.Pass = false
				v.Note = "no citation marker appears in the answer; " + v.Note
				j.Verdicts[i] = v
			}
		}
	}
}
