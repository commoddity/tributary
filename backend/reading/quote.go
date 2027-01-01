// Quote comparison, for checking that a model's quotation of a source is real.
package reading

import (
	"strings"
	"unicode/utf8"
)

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
	s = foldLineBreakHyphens(s)
	return strings.Join(strings.Fields(s), " ")
}

// QuoteSpan finds quote inside text and returns its rune offsets.
func QuoteSpan(text, quote string) (int, int, bool) {
	q := strings.TrimSpace(quote)
	if text == "" || q == "" {
		return 0, 0, false
	}
	if idx := strings.Index(text, q); idx >= 0 {
		start := utf8.RuneCountInString(text[:idx])
		end := start + utf8.RuneCountInString(q)
		return start, end, true
	}
	return 0, 0, false
}

// QuoteAppears reports whether a quotation genuinely appears in a passage.
func QuoteAppears(quote, passage string) bool {
	q := NormalizeQuote(quote)
	if q == "" {
		return false
	}
	if strings.Contains(NormalizeQuote(passage), q) {
		return true
	}
	return strings.Contains(looseQuoteText(passage), looseQuoteText(quote))
}

// looseQuoteText reduces text to lowercase letters, digits and single spaces.
func looseQuoteText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	space := false
	for _, r := range strings.ToLower(NormalizeQuote(s)) {
		switch {
		case r == '\'' || r == '\u02bc':
			continue
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			space = false
		case !space:
			b.WriteByte(' ')
			space = true
		}
	}
	return strings.TrimSpace(b.String())
}

func foldLineBreakHyphens(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r != '-' {
			b.WriteRune(r)
			continue
		}
		var prev, next rune
		if i > 0 {
			prev = runes[i-1]
		}
		if i+1 < len(runes) {
			next = runes[i+1]
		}
		j := i + 1
		for j < len(runes) && (runes[j] == '\n' || runes[j] == '\r') {
			j++
		}
		if j < len(runes) {
			next = runes[j]
		}
		if isASCIILetter(prev) && isASCIILetter(next) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// isASCIILetter reports whether r is a plain ASCII letter.
//
// ASCII only on purpose: foldLineBreakHyphens decides whether a hyphen joins two letters of
// an English word, and an accented letter in the corpus is not evidence either way.
func isASCIILetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}
