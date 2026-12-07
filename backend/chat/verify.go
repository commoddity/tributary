package chat

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// CitationRef is one citation parsed from an answer.
//
// An empty Quote is a bare pointer: the model asserted a claim in its own
// words and named the passage that supports it. That is the normal citation
// form for synthesis, and treating it as unsupported forced every sentence to
// carry a verbatim span — which is what made answers read as a list of quotes
// joined by nothing.
type CitationRef struct {
	N     int
	Quote string
}

// Quoted reports whether the citation carries a verbatim span.
func (r CitationRef) Quoted() bool { return strings.TrimSpace(r.Quote) != "" }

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

// An answer cites a passage in any of three forms, and a real answer mixes them:
//
//	[1] "quoted span"     marker, then the evidence
//	"quoted span" [1]     evidence, then the marker
//	[1]                   a bare pointer
//
// All three name the same passage. Recognising only the first order silently
// dropped every citation in an answer written the second way — a measured
// synthesis had 57 markers and verified zero of them, so the UI rendered the
// markers as grey unlinked text. The third form is what synthesis needs: a
// claim in the model's own words, checked against a passage, without the
// passage being reprinted. The model has no reason to prefer one order or one
// form, so the parser must accept what it writes rather than what we expected.
var (
	citeMarkerFirst = regexp.MustCompile(`\[(\d+)\]\s+(?:"|“)(.*?)(?:"|”)`)
	citeQuoteFirst  = regexp.MustCompile(`(?:"|“)(.*?)(?:"|”)\s*\[(\d+)\]`)
	citeBareMarker  = regexp.MustCompile(`\[(\d+)\]`)
)

// positioned is one parsed citation and the byte span it occupied, so a bare
// marker can be tested against the quoted forms already found.
type positioned struct {
	start, end int
	ref        CitationRef
}

// citationRefs returns the citations on one line in the order they appear.
//
// The quoted forms run first so their spans are known: a bare marker inside a
// quoted span is part of the quotation, not a second citation. Results are
// sorted by position, so a line mixing the forms yields its citations left to
// right.
func citationRefs(line string) []CitationRef {
	var found []positioned
	for _, m := range citeMarkerFirst.FindAllStringSubmatchIndex(line, -1) {
		n := atoi(line[m[2]:m[3]])
		if n <= 0 {
			continue
		}
		found = append(found, positioned{start: m[0], end: m[1], ref: CitationRef{N: n, Quote: line[m[4]:m[5]]}})
	}
	for _, m := range citeQuoteFirst.FindAllStringSubmatchIndex(line, -1) {
		n := atoi(line[m[4]:m[5]])
		if n <= 0 {
			continue
		}
		found = append(found, positioned{start: m[0], end: m[1], ref: CitationRef{N: n, Quote: line[m[2]:m[3]]}})
	}
	for _, m := range citeBareMarker.FindAllStringSubmatchIndex(line, -1) {
		if overlaps(found, m[0], m[1]) {
			continue
		}
		// `[1](https://…)` is a markdown link, not a citation.
		if strings.HasPrefix(line[m[1]:], "(") {
			continue
		}
		n := atoi(line[m[2]:m[3]])
		if n <= 0 {
			continue
		}
		found = append(found, positioned{start: m[0], end: m[1], ref: CitationRef{N: n}})
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].start < found[j].start })
	out := make([]CitationRef, len(found))
	for i, f := range found {
		out[i] = f.ref
	}
	return out
}

// overlaps reports whether [start, end) falls inside an already-parsed citation.
func overlaps(found []positioned, start, end int) bool {
	for _, f := range found {
		if start < f.end && end > f.start {
			return true
		}
	}
	return false
}

// NormalizeQuote folds case, whitespace, quote variants and line-break
// hyphenation for substring checks.
//
// The hyphenation fold is not cosmetic. Books in the corpus were extracted from
// PDFs, where a word broken across a line keeps the hyphen: "liv-ing",
// "ob-jectification". A model tidying a quotation writes "living", and the
// substring test then rejected a correct quotation and dropped the citation.
// One answer lost every one of its quotes this way. Folding "x-y" to "xy" on
// both sides makes the check about the words rather than about the extraction.
//
// A genuine hyphen ("use-value") is folded to the same place on both sides, so a
// correctly copied compound still matches; the fold only ever joins, never
// splits, so it cannot make two different words equal.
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

// foldLineBreakHyphens removes a hyphen that joins two letters, which covers the
// PDF line-break case and genuine compounds alike. It runs after lowercasing and
// before whitespace collapsing, so a hyphen next to a newline is handled the same
// way as one inside a word.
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
		// Keep a leading or trailing dash, and a dash between non-letters such as
		// a number range: only a letter-dash-letter join is a broken word.
		var prev, next rune
		if i > 0 {
			prev = runes[i-1]
		}
		if i+1 < len(runes) {
			next = runes[i+1]
		}
		// The next rune may be a newline in the extracted text; look past it for
		// the decision, but let whitespace collapsing deal with the break.
		j := i + 1
		for j < len(runes) && (runes[j] == '\n' || runes[j] == '\r') {
			j++
		}
		if j < len(runes) {
			next = runes[j]
		}
		if isLetter(prev) && isLetter(next) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func isLetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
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
//
// A bare marker survives on its passage number alone: the model named a
// passage it was given, and reprinting that passage to prove it is the
// behaviour this check used to force. A quoted span is still held to the
// strict test — it must appear in the cited passage character for character —
// because a wrong quotation is a fabricated fact, whereas a bare marker is an
// attributive claim the reader can check in one click.
func Verify(answer string, passages []Passage) (ok []VerifiedCitation, bad []DroppedCitation) {
	byN := map[int]Passage{}
	for _, p := range passages {
		byN[p.Number] = p
	}
	for _, ref := range ParseCitations(answer) {
		p, found := byN[ref.N]
		if !found {
			bad = append(bad, DroppedCitation{Ref: ref, Reason: "unknown_passage"})
			continue
		}
		if ref.Quoted() && !strings.Contains(NormalizeQuote(p.Text), NormalizeQuote(ref.Quote)) {
			bad = append(bad, DroppedCitation{Ref: ref, Reason: "quote_not_found"})
			continue
		}
		ok = append(ok, VerifiedCitation{Ref: ref, PassageN: ref.N})
	}
	return ok, bad
}

// closesQuote reports whether a marker closes a quotation rather than following a
// sentence of the answer's own prose.
//
// The punctuation that ends a quotation sits inside the closing quote
// (`… point!" [10]`), so the closing mark comes *after* the sentence terminator.
// A marker that follows it is the quote-then-marker citation form, which is
// correct; one that follows prose punctuation is a marker opening a sentence.
func closesQuote(line string, start, _ int) bool {
	runes := []rune(line)
	at := len([]rune(line[:start]))
	// The terminator itself. Look immediately after it for a closing quote.
	for at < len(runes) {
		switch runes[at] {
		case '!', '?', '.', ')', ' ':
			at++
			continue
		case '"', '\'', '”', '’':
			return true
		default:
			return false
		}
	}
	return false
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

// denseCitations renumbers an answer's markers in reading order, returning the
// rewritten answer and the passage-slot to answer-number map.
//
// The model is given passages 1..n and cites whichever ones it needs, so a real
// answer reads "[1] [3] [4] [6]" with 2 and 5 belonging to passages it never
// used. A reader has no way to follow that: the numbers are an internal
// vocabulary, not a sequence. Here the first passage the answer actually cites
// becomes [1], the next becomes [2], and so on.
//
// Only references that passed verification are renumbered. A marker whose quote
// could not be found in the passage it named has no source behind it, so it is
// **removed** from the prose.
//
// Leaving it was the old behaviour and it was wrong. A marker that is dropped from
// the citation list but kept in the text points at nothing: a reader sees "[9]" beside
// a list that ends at [7], and a judge asked whether the answer reads its sources
// faithfully reports the answer as citing passages that do not support it. Measured on
// a 40-question set: 27 of 40 answers failed faithfulness, and in the case inspected
// the judge's stated reason was exactly this. A claim whose only citation was
// unsupported becomes an uncited claim, which is honest and visible; a claim attached
// to a phantom number is neither.
func denseCitations(draft string, passages []Passage, ok []VerifiedCitation) (string, map[int]int) {
	if len(ok) == 0 {
		return draft, map[int]int{}
	}
	verified := make(map[int]bool, len(ok))
	for _, v := range ok {
		verified[v.PassageN] = true
	}
	dense := make(map[int]int, len(ok))
	out := bareMarkerPattern.ReplaceAllStringFunc(draft, func(match string) string {
		slot := atoi(match[1 : len(match)-1])
		if !verified[slot] {
			// Drop the marker, and any space that would be left doubled.
			return ""
		}
		n, seen := dense[slot]
		if !seen {
			n = len(dense) + 1
			dense[slot] = n
		}
		return "[" + strconv.Itoa(n) + "]"
	})
	return out, dense
}

// bareMarkerPattern matches a bracketed number in answer prose.
var bareMarkerPattern = regexp.MustCompile(`\[(\d{1,9})\]`)
