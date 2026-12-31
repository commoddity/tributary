package clarify

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/commoddity/tributary/backend/reading"
)

// CitationRef is one citation parsed from an answer.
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
		p, found := byN[ref.N]
		if !found {
			bad = append(bad, DroppedCitation{Ref: ref, Reason: "unknown_passage"})
			continue
		}
		if ref.Quoted() && !reading.QuoteAppears(ref.Quote, p.Text) {
			bad = append(bad, DroppedCitation{Ref: ref, Reason: "quote_not_found"})
			continue
		}
		ok = append(ok, VerifiedCitation{Ref: ref, PassageN: ref.N})
	}
	return ok, bad
}

func closesQuote(line string, start, _ int) bool {
	runes := []rune(line)
	at := len([]rune(line[:start]))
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

func denseCitations(draft string, passages []Passage, ok []VerifiedCitation) (string, map[int]int) {
	if len(ok) == 0 {
		return draft, map[int]int{}
	}
	verified := make(map[int]bool, len(ok))
	for _, v := range ok {
		verified[v.PassageN] = true
	}
	dense := make(map[int]int, len(ok))
	var dropped bool
	out := bareMarkerPattern.ReplaceAllStringFunc(draft, func(match string) string {
		slot := atoi(match[1 : len(match)-1])
		if !verified[slot] {
			dropped = true
			return ""
		}
		n, seen := dense[slot]
		if !seen {
			n = len(dense) + 1
			dense[slot] = n
		}
		return "[" + strconv.Itoa(n) + "]"
	})
	if dropped {
		out = tidyDroppedMarkers(out)
	}
	return out, dense
}

// tidyDroppedMarkers repairs the punctuation a removed marker leaves behind, so
// "ignored [1], ." reads "ignored." rather than "ignored , .".
var (
	emptyParens      = regexp.MustCompile(`\s*\(\s*(?:see|cf\.?|e\.g\.?)?\s*\)`)
	commaBeforeStop  = regexp.MustCompile(`,\s*([.;:!?])`)
	doubledStop      = regexp.MustCompile(`([.;:!?])\s*([.;:!?])`)
	doubledComma     = regexp.MustCompile(`,\s*,`)
	stopAfterSpace   = regexp.MustCompile(`\s+([.,;:!?])`)
	markerDoubledGap = regexp.MustCompile(`[ \t]{2,}`)
)

func tidyDroppedMarkers(text string) string {
	out := emptyParens.ReplaceAllString(text, "")
	out = doubledComma.ReplaceAllString(out, ",")
	out = commaBeforeStop.ReplaceAllString(out, "$1")
	out = doubledStop.ReplaceAllString(out, "$2")
	out = stopAfterSpace.ReplaceAllString(out, "$1")
	out = markerDoubledGap.ReplaceAllString(out, " ")
	return out
}

// bareMarkerPattern matches a bracketed number in answer prose.
var bareMarkerPattern = regexp.MustCompile(`\[(\d{1,9})\]`)
