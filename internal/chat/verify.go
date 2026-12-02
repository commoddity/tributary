package chat

import (
	"regexp"
	"strings"
	"unicode"
)

// CitationRef is one [n] "quote" pair parsed from an answer.
type CitationRef struct {
	N     int
	Quote string
}

// VerifiedCitation passed substring checks.
type VerifiedCitation struct {
	Ref      CitationRef
	PassageN int
}

// DroppedCitation failed verification with a short reason code.
type DroppedCitation struct {
	Ref    CitationRef
	Reason string
}

var citeLine = regexp.MustCompile(`\[(\d+)\]\s+(?:"|“)(.*?)(?:"|”)`)

// NormalizeQuote folds case, whitespace and quote variants for substring checks.
func NormalizeQuote(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Map(func(r rune) rune {
		switch r {
		case '"', '\u2018', '\u2019', '\u201c', '\u201d':
			return -1
		case '\u00a0':
			return ' '
		}
		return r
	}, s)
	s = strings.ToLower(s)
	return strings.Join(strings.Fields(s), " ")
}

// ParseCitations finds [n] "quote" patterns outside fenced code blocks.
func ParseCitations(answer string) []CitationRef {
	var out []CitationRef
	inFence := false
	for _, line := range strings.Split(answer, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		for _, m := range citeLine.FindAllStringSubmatch(line, -1) {
			n := atoi(m[1])
			if n <= 0 {
				continue
			}
			out = append(out, CitationRef{N: n, Quote: m[2]})
		}
	}
	return out
}

// Verify returns surviving citations and drops invalid ones.
func Verify(answer string, passages []Passage) (ok []VerifiedCitation, bad []DroppedCitation) {
	byN := map[int]Passage{}
	for _, p := range passages {
		byN[p.Number] = p
	}
	for _, ref := range ParseCitations(answer) {
		if strings.TrimSpace(ref.Quote) == "" {
			bad = append(bad, DroppedCitation{Ref: ref, Reason: "empty_quote"})
			continue
		}
		p, found := byN[ref.N]
		if !found {
			bad = append(bad, DroppedCitation{Ref: ref, Reason: "unknown_passage"})
			continue
		}
		if !strings.Contains(NormalizeQuote(p.Text), NormalizeQuote(ref.Quote)) {
			bad = append(bad, DroppedCitation{Ref: ref, Reason: "quote_not_found"})
			continue
		}
		ok = append(ok, VerifiedCitation{Ref: ref, PassageN: ref.N})
	}
	return ok, bad
}

func atoi(s string) int {
	n := 0
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return 0
		}
		n = n*10 + int(r-'0')
	}
	return n
}
