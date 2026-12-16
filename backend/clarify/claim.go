package clarify

import (
	"regexp"
	"strconv"
	"strings"
)

// ClaimFor returns the verified sentence that carries marker n, with citation
// markers removed. Empty when the marker does not appear in the text.
func ClaimFor(text string, n int) string {
	marker := "[" + strconv.Itoa(n) + "]"
	for _, sentence := range sentencesOf(text) {
		if !strings.Contains(sentence, marker) {
			continue
		}
		return cleanClaim(sentence)
	}
	return ""
}

var sentenceBreak = func(r rune) bool { return r == '.' || r == '!' || r == '?' || r == '\n' }

var spaceBeforeStop = regexp.MustCompile(`\s+([.,!?;:])`)

func sentencesOf(text string) []string {
	var out []string
	var b strings.Builder
	runes := []rune(text)
	for i, r := range runes {
		b.WriteRune(r)
		if !sentenceBreak(r) {
			continue
		}
		next := rune(0)
		if i+1 < len(runes) {
			next = runes[i+1]
		}
		if r == '.' && next != ' ' && next != '\n' && next != 0 && next != '\t' {
			continue
		}
		if trimmed := strings.TrimSpace(b.String()); trimmed != "" {
			out = append(out, trimmed)
		}
		b.Reset()
	}
	if trimmed := strings.TrimSpace(b.String()); trimmed != "" {
		out = append(out, trimmed)
	}
	return out
}

func cleanClaim(s string) string {
	s = bareMarkerPattern.ReplaceAllString(s, "")
	s = strings.TrimSpace(s)
	s = spaceBeforeStop.ReplaceAllString(s, "$1")
	s = strings.TrimLeft(s, "#*- ")
	s = strings.Join(strings.Fields(s), " ")
	const max = 300
	r := []rune(s)
	if len(r) > max {
		return string(r[:max]) + "…"
	}
	return s
}
