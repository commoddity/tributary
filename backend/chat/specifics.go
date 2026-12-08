// Checking that an answer's specifics come from its passages.
//
// The failure this exists for is not invention. The model has published web text in its
// training data, including text in this corpus. When retrieval misses a document the
// model can still reproduce that document's headline and standfirst accurately, from
// memory. Nothing marks it as unsourced, and a quote check cannot see it because no
// quote is attached to a marker.
//
// The first attempt checked every proper noun and every quotation. Measured on 40
// answers it flagged 39 of them, and the flags were mostly noise: possessives
// ("Mészáros's"), sentence openings ("Separately"), and titles that were present in the
// corpus but outside the excerpt the model was given. A check that fires on everything
// is not a check.
//
// What is left is the one property that can be established with certainty from the
// evidence alone: **a number the passages do not contain**. A figure is a closed
// assertion — a year, a count, a percentage — and a passage either states the digits or
// it does not. Names and titles are open-ended, and a passage's excerpt legitimately
// omits the title of the work it is quoting. Dates and figures do not have that excuse.
package chat

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// UngroundedKind names what sort of specific an answer asserted without support.
type UngroundedKind string

const (
	// UngroundedFigure is a number, percentage or year the passages do not contain.
	UngroundedFigure UngroundedKind = "figure"
	// UngroundedQuote is a quoted span the passages do not contain.
	UngroundedQuote UngroundedKind = "quote"
)

// Ungrounded is one specific the answer asserts that its passages do not contain.
type Ungrounded struct {
	Kind  UngroundedKind
	Value string
}

// String renders one finding for a report.
func (u Ungrounded) String() string {
	return fmt.Sprintf("%s: %q", u.Kind, u.Value)
}

// maxUngroundedReported bounds the list so a pathological answer cannot produce a
// hundred findings and drown the report.
const maxUngroundedReported = 8

// minQuoteWords is the shortest quotation worth checking. A two-word quotation is
// usually a term of art the passage may spell differently, and checking it produces
// noise rather than findings.
const minQuoteWords = 8

// UngroundedSpecifics lists the assertions in an answer that its own passages do not
// support: figures the passages do not state, and long quotations the passages do not
// contain.
//
// Both are closed tests. A figure either appears in the evidence or it does not, and a
// quotation of eight words or more is specific enough that a paraphrase will not match
// it by accident. Neither can be satisfied by the model's own knowledge, which is the
// point: an answer reproducing a document it was not given will state that document's
// figures and phrases, and neither will be in the passages.
func UngroundedSpecifics(answer string, passages []Passage) []Ungrounded {
	// Whitespace is collapsed on both sides. A passage wraps across lines and a quote
	// does not, so comparing them without squashing reports a phrase as absent when the
	// only difference is where the passage broke a line.
	joined := strings.Join(textsOf(passages), " ")
	haystack := squash(joined)
	// A second, punctuation-blind comparison. An answer quoting a span mid-sentence ends
	// it with the punctuation of its own sentence — "…service of a higher unity," where
	// the source reads "…service of a higher unity." — and the words are verbatim. A
	// containment test that includes the trailing comma reports the whole quotation as
	// invented, and a reader who checks it by eye finds the passage and dismisses the
	// check. Measured on one run it was 20 of 80 quotations, which is enough noise to
	// bury the real findings.
	looseHaystack := looseText(joined)
	seen := make(map[string]bool, 8)
	out := make([]Ungrounded, 0, 4)

	add := func(kind UngroundedKind, value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		key := string(kind) + "\x00" + value
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, Ungrounded{Kind: kind, Value: value})
	}

	for _, f := range figures(answer) {
		// Years are checked because a wrong one is a factual error. A bare small number
		// is not: "two mechanisms" is prose, and requiring it would flag every answer.
		if !strings.Contains(haystack, squash(f)) {
			add(UngroundedFigure, f)
		}
	}
	for _, q := range quotedSpans(answer) {
		if strings.Count(q, " ")+1 < minQuoteWords {
			continue
		}
		if !strings.Contains(haystack, squash(q)) &&
			!strings.Contains(looseHaystack, looseText(q)) {
			add(UngroundedQuote, q)
		}
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		return out[i].Value < out[j].Value
	})
	if len(out) > maxUngroundedReported {
		out = out[:maxUngroundedReported]
	}
	return out
}

// squash normalises text for containment: case, punctuation and every run of
// whitespace, including the line breaks a passage contains and a quotation does not.
func squash(s string) string {
	return strings.Join(strings.Fields(NormalizeQuote(s)), " ")
}

// looseText reduces text to lowercase letters, digits and single spaces.
//
// It exists for the second-chance quotation test, where the only difference between a
// verbatim quote and a reported one is boundary punctuation or an apostrophe: an answer
// writes "the colonist's," for a source's "the colonists,". Removing punctuation also means
// "won't" and "wont" compare equal, which is the right trade here — this comparison can only
// ever excuse a quotation, and the strict comparison runs first.
func looseText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	space := false
	for _, r := range strings.ToLower(NormalizeQuote(s)) {
		switch {
		// An apostrophe is dropped rather than treated as a break, so "colonist's"
		// compares equal to "colonists": that difference is an extraction artefact, not a
		// different word.
		case r == '\'' || r == '\u02bc':
			continue
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			space = false
		case !space:
			b.WriteByte(' ')
			space = true
		}
	}
	return strings.TrimSpace(b.String())
}

func textsOf(passages []Passage) []string {
	out := make([]string, 0, len(passages)*2)
	for _, p := range passages {
		out = append(out, p.Title, p.Text)
	}
	return out
}

// quotePattern matches a double-quoted span. Single quotes are excluded because they
// are usually apostrophes or scare quotes around one word.
var quotePattern = regexp.MustCompile(`"([^"\n]{20,400})"`)

func quotedSpans(answer string) []string {
	out := make([]string, 0, 4)
	for _, m := range quotePattern.FindAllStringSubmatch(answer, -1) {
		q := strings.TrimSpace(m[1])
		// A quotation containing a citation marker is the answer's own stitching, not a
		// quoted span from a source.
		if strings.Contains(q, "[") {
			continue
		}
		out = append(out, q)
	}
	return out
}

// figurePattern matches years, decimals, comma-grouped counts and percentages.
//
// Four-digit numbers are included because a wrong year is a factual error. Small bare
// integers are excluded: "two mechanisms" is prose, and flagging it would make the
// check noise.
var figurePattern = regexp.MustCompile(`\b(\d{4}|\d[\d,]*\.\d+|\d{1,3}(?:,\d{3})+|\d+(?:\.\d+)?%)\b`)

func figures(answer string) []string {
	return figurePattern.FindAllString(answer, -1)
}
