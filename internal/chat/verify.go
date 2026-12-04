package chat

import (
	"regexp"
	"sort"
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
