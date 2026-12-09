// Quote comparison, for checking that a model's quotation of a source is real.
//
// Three paths need the same answer: research deciding whether harvested evidence quotes
// its chunk, the evaluation checking a claim's quoted support, and the answer path
// verifying a citation. Two of them had grown their own comparison and disagreed about
// punctuation, so the same quotation passed in one and failed in the other.
package reading

import "strings"

// NormalizeQuote folds case, whitespace, quote variants and line-break hyphenation, so two
// renderings of the same sentence compare equal.
//
// The hyphenation fold is not cosmetic. PDF extraction keeps the hyphen on a word broken
// across a line ("liv-ing"), and a model tidying a quotation writes "living", so a
// substring test rejected correct quotations and dropped the citations. Folding "x-y" to
// "xy" on both sides makes the check about words rather than extraction. It only ever
// joins, never splits, so it cannot make two different words equal.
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

// QuoteAppears reports whether a quotation genuinely appears in a passage.
//
// Two tests, in order: exact after normalisation, then punctuation-blind. The second
// exists because an answer quoting a span mid-sentence ends it with its own punctuation —
// `…higher unity,` where the source reads `…higher unity.` — and a comparison that counts
// the comma reports a verbatim quotation as invented. It runs second and still requires
// every word in order, so it can only excuse a quotation, never invent one.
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
//
// An apostrophe is dropped rather than treated as a break, so "colonist's" compares equal to
// "colonists": that difference is an extraction artefact, not a different word. Removing all
// punctuation also means "won't" and "wont" compare equal, which is the right trade here
// because this comparison exists to excuse representation differences, not to accept
// different words.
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

// foldLineBreakHyphens removes a hyphen that joins two letters, which covers the PDF
// line-break case and genuine compounds alike. It runs after lowercasing and before
// whitespace collapsing, so a hyphen next to a newline is handled the same way as one inside
// a word.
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
		// Keep a leading or trailing dash, and a dash between non-letters such as a number
		// range: only a letter-dash-letter join is a broken word.
		var prev, next rune
		if i > 0 {
			prev = runes[i-1]
		}
		if i+1 < len(runes) {
			next = runes[i+1]
		}
		// The next rune may be a newline in the extracted text; look past it for the
		// decision, but let whitespace collapsing deal with the break.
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
