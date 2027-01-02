package evals

import (
	"regexp"
	"strings"
)

var markerNumberPattern = regexp.MustCompile(`\[(\d+)\]`)

func sentenceMarkerCounts(s string) int {
	seen := map[string]bool{}
	for _, m := range markerNumberPattern.FindAllStringSubmatch(s, -1) {
		seen[m[1]] = true
	}
	return len(seen)
}

// MultiMarkerSentences counts sentences that cite at least two distinct passage
// markers. A report with none cannot satisfy the causal-relational requirement:
// every claim has its own single citation and no sentence puts two cited claims
// into relation.
func MultiMarkerSentences(answer string) int {
	count := 0
	for _, s := range splitSentences(answer) {
		if sentenceMarkerCounts(s) >= 2 {
			count++
		}
	}
	return count
}

// ApplyStackingCheck fails dialectical_structure when a cited report has no
// sentence relating two distinct citations. Source-by-source stacking leaves
// exactly one marker per sentence, and the reading judge has mistaken the
// within-source links for cross-claim relations.
func ApplyStackingCheck(j *Judgement, answer Answer) {
	if len(answer.Passages) < 2 {
		return
	}
	if multiMarkerInAnyParagraph(answer.Text) {
		return
	}
	for i, v := range j.Verdicts {
		if v.Dimension != DimDialecticalStructure || !v.Pass {
			continue
		}
		v.Pass = false
		v.Level = 1
		v.Note = "no sentence cites two passages, so the report stacks one source at a time. " + v.Note
		j.Verdicts[i] = v
	}
}

func multiMarkerInAnyParagraph(text string) bool {
	for _, para := range strings.Split(text, "\n") {
		p := strings.TrimSpace(para)
		if p == "" || strings.HasPrefix(p, "#") {
			continue
		}
		for _, s := range splitSentences(p) {
			if sentenceMarkerCounts(s) >= 2 {
				return true
			}
		}
	}
	return false
}
