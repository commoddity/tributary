// Quote comparison, for checking that a model's quotation of a source is real.
//
// This lives here rather than in a caller because three separate paths need the same
// answer: a research job deciding whether harvested evidence quotes its chunk, an
// evaluation checking a claim's quoted support, and the answer path verifying a citation.
// Two of them had grown their own comparison and disagreed about punctuation, so the
// same quotation was accepted by one and rejected by the other.
package reading

import "strings"

// NormalizeQuote folds case, whitespace, quote variants and line-break hyphenation, so two
// renderings of the same sentence compare equal.
//
// The hyphenation fold is not cosmetic. Books in a corpus were extracted from PDFs, where a
// word broken across a line keeps the hyphen: "liv-ing", "ob-jectification". A model tidying
// a quotation writes "living", and the substring test then rejected a correct quotation and
// dropped the citation. One answer lost every one of its quotes this way. Folding "x-y" to
// "xy" on both sides makes the check about the words rather than about the extraction.
//
// A genuine hyphen ("use-value") is folded to the same place on both sides, so a correctly
// copied compound still matches; the fold only ever joins, never splits, so it cannot make
// two different words equal.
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
// Two tests, in order. The first is exact after normalisation. The second ignores
// punctuation and apostrophes entirely, because an answer quoting a span mid-sentence ends it
// with the punctuation of its own sentence — `…service of a higher unity,` where the source
// reads `…service of a higher unity.` — and the words are verbatim. A comparison that
// includes the trailing comma reports the whole quotation as invented, and a reader who
// checks it by eye finds the passage and dismisses the check.
//
// The loose test can only ever excuse a quotation, never invent one: it runs second, and it
// still requires every word in order.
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
