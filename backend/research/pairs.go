// Pair filters: the relationships a comparison must not have. The prompt cannot police
// these because the catalogue carries no statement of how two works relate.
package research

import (
	"regexp"
	"strings"

	"github.com/commoddity/tributary/backend/search"
)

var wordsTooCommonToPair = map[string]bool{
	"the": true, "and": true, "for": true, "with": true, "from": true, "its": true,
	"volume": true, "vol": true, "part": true, "book": true, "works": true,
	"collected": true, "selected": true, "complete": true, "reader": true,
}

var companionWordsInSummary = regexp.MustCompile(`(?i)\b(synopsis|summary|introduction|companion|commentary|abridg\w*|study guide|reader'?s guide)\b`)

var numberInTitle = regexp.MustCompile(`\b(1[5-9]\d{2}|20\d{2}|\d{2,3})\b`)

func pairRejection(a, b search.Work) string {
	if sameAuthor(a, b) {
		return "same author"
	}
	if sharesTitleWord(a.Title, b.Title) {
		return "title overlap"
	}
	if isCompanionOf(a, b) || isCompanionOf(b, a) {
		return "companion"
	}
	if titledAfterAuthorOf(a, b) || titledAfterAuthorOf(b, a) {
		return "anniversary work"
	}
	return ""
}

func sameAuthor(a, b search.Work) bool {
	for _, left := range a.Authors {
		for _, right := range b.Authors {
			if left != "" && strings.EqualFold(strings.TrimSpace(left), strings.TrimSpace(right)) {
				return true
			}
		}
	}
	return false
}

func sharesTitleWord(a, b string) bool {
	right := make(map[string]bool, 8)
	for _, word := range titleRoots(b) {
		right[word] = true
	}
	for _, word := range titleRoots(a) {
		if right[word] {
			return true
		}
	}
	return false
}

func titleRoots(title string) []string {
	out := make([]string, 0, 8)
	seen := make(map[string]bool, 8)
	for _, word := range strings.FieldsFunc(strings.ToLower(title), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '\''
	}) {
		root := wordRoot(strings.ReplaceAll(word, "'", ""))
		if len(root) < 4 || wordsTooCommonToPair[root] || seen[root] {
			continue
		}
		seen[root] = true
		out = append(out, root)
	}
	return out
}

func wordRoot(word string) string {
	for _, suffix := range []string{"ism", "ist", "ization", "isation", "ness", "ity", "s"} {
		if strings.HasSuffix(word, suffix) && len(word)-len(suffix) >= 4 {
			return strings.TrimSuffix(word, suffix)
		}
	}
	return word
}

func isCompanionOf(a, b search.Work) bool {
	if !companionWordsInSummary.MatchString(a.Summary) {
		return false
	}
	lowered := strings.ToLower(a.Summary)
	for _, root := range titleRoots(b.Title) {
		if strings.Contains(lowered, root) {
			return true
		}
	}
	return false
}

func titledAfterAuthorOf(a, b search.Work) bool {
	if !numberInTitle.MatchString(a.Title) {
		return false
	}
	lowered := strings.ToLower(a.Title)
	for _, author := range b.Authors {
		surname := surnameIn(author)
		if surname != "" && strings.Contains(lowered, surname) {
			return true
		}
	}
	return false
}

func surnameIn(name string) string {
	parts := strings.Fields(strings.TrimSpace(name))
	if len(parts) == 0 {
		return ""
	}
	surname := strings.ToLower(parts[len(parts)-1])
	if len(surname) < 4 {
		return ""
	}
	return surname
}
