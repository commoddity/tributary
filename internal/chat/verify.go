package chat

import (
	"regexp"
	"sort"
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

// An answer cites a passage in one of two orders, and a real answer mixes them:
//
//	[1] "quoted span"     marker first
//	"quoted span" [1]     quote first
//
// Both name the same passage. Recognising only the first order silently dropped
// every citation in an answer written the second way — a measured synthesis had
// 57 markers and verified zero of them, so the UI rendered the markers as grey
// unlinked text. The model has no reason to prefer one order, so the parser must
// accept what it writes rather than what we expected it to write.
var (
	citeMarkerFirst = regexp.MustCompile(`\[(\d+)\]\s+(?:"|“)(.*?)(?:"|”)`)
	citeQuoteFirst  = regexp.MustCompile(`(?:"|“)(.*?)(?:"|”)\s*\[(\d+)\]`)
)

// citationRefs returns the citations on one line in the order they appear.
//
// Both patterns run on the same line and the results are sorted by position, so
// a line mixing the two orders yields its citations left to right. A span must
// not be counted twice: a line can match neither, either, or both, and the two
// patterns cannot overlap because one requires the marker before the quote and
// the other after it.
func citationRefs(line string) []CitationRef {
	type positioned struct {
		at  int
		ref CitationRef
	}
	var found []positioned
	for _, m := range citeMarkerFirst.FindAllStringSubmatchIndex(line, -1) {
		n := atoi(line[m[2]:m[3]])
		if n <= 0 {
			continue
		}
		found = append(found, positioned{at: m[0], ref: CitationRef{N: n, Quote: line[m[4]:m[5]]}})
	}
	for _, m := range citeQuoteFirst.FindAllStringSubmatchIndex(line, -1) {
		n := atoi(line[m[4]:m[5]])
		if n <= 0 {
			continue
		}
		found = append(found, positioned{at: m[0], ref: CitationRef{N: n, Quote: line[m[2]:m[3]]}})
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].at < found[j].at })
	out := make([]CitationRef, len(found))
	for i, f := range found {
		out[i] = f.ref
	}
	return out
}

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

// ParseCitations finds citation spans outside fenced code blocks, in either
// order: marker-then-quote or quote-then-marker.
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
		out = append(out, citationRefs(line)...)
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
