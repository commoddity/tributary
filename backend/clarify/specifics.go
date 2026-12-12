// Checking that an answer's specifics come from its passages.
package clarify

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/commoddity/tributary/backend/reading"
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

func UngroundedSpecifics(answer string, passages []Passage) []Ungrounded {
	joined := strings.Join(textsOf(passages), " ")
	haystack := squash(joined)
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
		if !strings.Contains(haystack, squash(f)) {
			add(UngroundedFigure, f)
		}
	}
	for _, q := range quotedSpans(answer) {
		if strings.Count(q, " ")+1 < minQuoteWords {
			continue
		}
		if !reading.QuoteAppears(q, joined) {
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

// squash normalises text for containment: case, punctuation and every run of whitespace,
// including the line breaks a passage contains and a quotation does not.
func squash(s string) string {
	return strings.Join(strings.Fields(reading.NormalizeQuote(s)), " ")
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
		if strings.Contains(q, "[") {
			continue
		}
		out = append(out, q)
	}
	return out
}

// figurePattern matches years, decimals, comma-grouped counts and percentages.
var figurePattern = regexp.MustCompile(`\b(\d{4}|\d[\d,]*\.\d+|\d{1,3}(?:,\d{3})+|\d+(?:\.\d+)?%)\b`)

func figures(answer string) []string {
	return figurePattern.FindAllString(answer, -1)
}
