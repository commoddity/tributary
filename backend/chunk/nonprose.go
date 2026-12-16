package chunk

import (
	"sort"
	"strings"
)

var nonProseTitles = map[string]bool{
	"index":                    true,
	"contents":                 true,
	"table of contents":        true,
	"guide to further reading": true,
	"further reading":          true,
	"bibliography":             true,
	"works cited":              true,
	"references":               true,
	"notes":                    true,
	"endnotes":                 true,
	"footnotes":                true,
	"glossary":                 true,
	"abbreviations":            true,
	"list of abbreviations":    true,
	"list of figures":          true,
	"list of tables":           true,
	"list of plates":           true,
	"acknowledgements":         true,
	"acknowledgments":          true,
	"copyright":                true,
	"colophon":                 true,
}

// maxApparatusPrefixRunes bounds the prefix before an apparatus word: a short
// heading may end in one ("5 Index", "APPENDIX — NOTES") while a full article
// title that happens to end in "Notes" is prose.
const maxApparatusPrefixRunes = 12

// NonProseTitles is the apparatus list in the form a query needs.
func NonProseTitles() []string {
	out := make([]string, 0, len(nonProseTitles))
	for title := range nonProseTitles {
		out = append(out, title)
	}
	sort.Strings(out)
	return out
}

// IsNonProse reports whether a section is navigational apparatus.
func IsNonProse(path []string) bool {
	if len(path) == 0 {
		return false
	}
	last := strings.ToLower(strings.TrimSpace(path[len(path)-1]))
	if last == "" {
		return false
	}
	last = strings.Trim(last, " .:;,-—–")
	last = strings.TrimSpace(last)
	if nonProseTitles[last] {
		return true
	}
	if i := strings.LastIndexAny(last, "—-: "); i > 0 && i+1 < len(last) {
		tail := strings.TrimSpace(last[i+1:])
		if !strings.Contains(tail, " ") && nonProseTitles[tail] {
			prefix := strings.TrimSpace(last[:i])
			if len([]rune(prefix)) <= maxApparatusPrefixRunes {
				return true
			}
		}
	}
	return false
}

// MinProseChars is the length below which a chunk is treated as an artifact.
const MinProseChars = 120

func IsProseChunk(path []string, textLen int) bool {
	if IsNonProse(path) {
		return false
	}
	return textLen >= MinProseChars
}
