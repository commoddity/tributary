package evals

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/commoddity/tributary/backend/clarify"
)

var citationMarkerPattern = regexp.MustCompile(`\[\d+\]`)

// ApplyCitationHygiene downgrades citation_precision and faithfulness when the
// answer carries no citation marker at all, or when one citation marker is
// reused across distinct claims: no model call can overrule either absence.
func ApplyCitationHygiene(j *Judgement, answer string) {
	if !citationMarkerPattern.MatchString(answer) {
		downgrade(j, DimFaithfulness, "no citation marker appears in the answer; ")
		downgrade(j, DimCitationPrecision, "no citation marker appears in the answer; ")
		return
	}
	if n, claims := mostReusedCitation(answer); n > 0 {
		note := fmt.Sprintf("citation [%d] is reused across %d distinct claims; ", n, claims)
		downgrade(j, DimCitationPrecision, note)
	}
}

func downgrade(j *Judgement, dim Dimension, prefix string) {
	for i, v := range j.Verdicts {
		if v.Dimension != dim || !v.Pass {
			continue
		}
		v.Pass = false
		v.Note = prefix + v.Note
		j.Verdicts[i] = v
	}
}

func mostReusedCitation(answer string) (marker int, claims int) {
	seen := make(map[int]map[string]struct{})
	for _, sentence := range clarify.SplitSentences(answer) {
		claim := strings.TrimSpace(citationMarkerPattern.ReplaceAllString(sentence, ""))
		if claim == "" {
			continue
		}
		for _, match := range citationMarkerPattern.FindAllString(sentence, -1) {
			n, err := strconv.Atoi(match[1 : len(match)-1])
			if err != nil {
				continue
			}
			set, ok := seen[n]
			if !ok {
				set = make(map[string]struct{})
				seen[n] = set
			}
			set[claim] = struct{}{}
		}
	}
	for n, set := range seen {
		if len(set) > claims || (len(set) == claims && n < marker) {
			marker, claims = n, len(set)
		}
	}
	if claims < 2 {
		return 0, 0
	}
	return marker, claims
}
