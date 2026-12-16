// Whether a cited chunk is about what a follow-up asks. Nothing here retrieves:
// it orders the report's own citations so the ones the question names reach the
// budget first, and leaves the order untouched when the question names nothing.

package clarify

import (
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/commoddity/tributary/backend/report"
)

// minQuestionTermRunes excludes "the", "war" and every word too common to place a question.
const minQuestionTermRunes = 4

// questionStopWords drops a function word, where minQuestionTermRunes drops a short one.
var questionStopWords = map[string]bool{
	"about": true, "after": true, "again": true, "against": true, "also": true,
	"another": true, "answer": true, "before": true, "being": true, "between": true,
	"could": true, "detail": true, "does": true, "done": true, "during": true,
	"each": true, "every": true, "from": true, "further": true, "have": true,
	"into": true, "many": true, "more": true, "most": true, "much": true,
	"other": true, "over": true, "passage": true, "please": true, "report": true,
	"same": true, "say": true, "says": true, "should": true, "some": true,
	"such": true, "than": true, "that": true, "their": true, "them": true,
	"then": true, "there": true, "these": true, "they": true, "this": true,
	"those": true, "through": true, "under": true, "what": true, "when": true,
	"where": true, "which": true, "while": true, "with": true, "within": true,
	"would": true, "your": true,
}

func rankCited(question string, cited []report.Source, texts map[int64]string) []report.Source {
	terms := questionTerms(question)
	if len(terms) == 0 {
		return cited
	}
	type scored struct {
		src   report.Source
		score int
	}
	ranked := make([]scored, len(cited))
	for i, src := range cited {
		body := texts[src.ChunkID]
		haystack := strings.ToLower(strings.Join(append([]string{src.Title}, src.SectionPath...), "\n") + "\n" + body)
		n := 0
		for term := range terms {
			if strings.Contains(haystack, term) {
				n++
			}
		}
		ranked[i] = scored{src: src, score: n}
	}
	sort.SliceStable(ranked, func(i, j int) bool { return ranked[i].score > ranked[j].score })
	out := make([]report.Source, len(ranked))
	for i, r := range ranked {
		out[i] = r.src
	}
	return out
}

func questionTerms(question string) map[string]struct{} {
	out := map[string]struct{}{}
	for _, word := range strings.Fields(strings.ToLower(question)) {
		clean := strings.Trim(word, "?,.;:!\"'()[]{}—–-")
		if utf8.RuneCountInString(clean) < minQuestionTermRunes {
			continue
		}
		if questionStopWords[clean] {
			continue
		}
		out[clean] = struct{}{}
	}
	return out
}
