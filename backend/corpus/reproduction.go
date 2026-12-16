package corpus

import (
	"strings"
	"unicode"

	"github.com/commoddity/tributary/backend/contract"
)

const (
	reproductionShingles    = 5
	reproductionContainment = 0.60
	reproductionMinRunes    = 1000
	reproductionMinWords    = 150
)

// CandidateWork is a work that a section might reproduce.
type CandidateWork struct {
	Work    string
	Authors []string
	Text    string
}

// DetectReproduction reports whether a section reproduces one of works.
//
// A section is a reproduction when it is long enough to stand on its own and
// at least reproductionContainment of its word 5-gram shingles also appear in
// one candidate work. Quotations inside a longer section fall below that share
// and are not flagged.
func DetectReproduction(text string, works []CandidateWork) (contract.Attribution, bool) {
	words := reproductionWords(text)
	if len(words) < reproductionMinWords && len([]rune(text)) < reproductionMinRunes {
		return contract.Attribution{}, false
	}
	sectionShingles := shingleSet(words)
	if len(sectionShingles) == 0 {
		return contract.Attribution{}, false
	}
	for _, work := range works {
		workShingles := shingleSet(reproductionWords(work.Text))
		if len(workShingles) == 0 {
			continue
		}
		shared := 0
		for shingle := range sectionShingles {
			if workShingles[shingle] {
				shared++
			}
		}
		if float64(shared)/float64(len(sectionShingles)) >= reproductionContainment {
			return contract.Attribution{Work: work.Work, Authors: append([]string(nil), work.Authors...)}, true
		}
	}
	return contract.Attribution{}, false
}

func reproductionWords(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func shingleSet(words []string) map[string]bool {
	if len(words) < reproductionShingles {
		return nil
	}
	out := make(map[string]bool, len(words)-reproductionShingles+1)
	for i := 0; i+reproductionShingles <= len(words); i++ {
		out[strings.Join(words[i:i+reproductionShingles], " ")] = true
	}
	return out
}
