// Package policy decides how much verbatim passage text may leave the process.
package policy

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Mode is one display.full_text value.
type Mode string

const (
	// QuotesOnly limits verbatim output to a quote plus a deep link.
	QuotesOnly Mode = "quotes_only"
	// NoExternalOriginal returns full text only when canonical_url is blank.
	NoExternalOriginal Mode = "no_external_original"
	// All returns the passage text unchanged.
	All Mode = "all"

	// MinQuoteWords is the smallest display.quote_words value.
	MinQuoteWords = 1
	// MaxQuoteWords is the largest display.quote_words value.
	MaxQuoteWords = 200
	// DefaultQuoteWords is the shipped quote length.
	DefaultQuoteWords = 60
)

// Settings is the display policy for one process.
type Settings struct {
	FullText   Mode
	QuoteWords int
}

// Passage is the text Present trims, plus the signals that choose the trim.
type Passage struct {
	Text, CanonicalURL, DeepLink string
	HitStart, HitEnd             *int
}

// Text is outbound verbatim text. Present is the only constructor.
type Text struct {
	body      string
	deepLink  string
	truncated bool
}

// Body returns the verbatim text a caller may send.
func (t Text) Body() string { return t.body }

// DeepLink returns the link stored with that text.
func (t Text) DeepLink() string { return t.deepLink }

// Truncated reports whether Body is a shortened quote.
func (t Text) Truncated() bool { return t.truncated }

// ParseMode accepts only the three display modes.
func ParseMode(s string) (Mode, error) {
	switch Mode(s) {
	case QuotesOnly, NoExternalOriginal, All:
		return Mode(s), nil
	default:
		return "", fmt.Errorf("policy: invalid full_text")
	}
}

// CountWords counts maximal runs that unicode.IsSpace does not split.
func CountWords(s string) int { return len(scanWords(s)) }

// Present builds the outbound text for one passage.
func Present(s Settings, p Passage) (Text, error) {
	mode, err := ParseMode(string(s.FullText))
	if err != nil {
		return Text{}, err
	}
	if s.QuoteWords < MinQuoteWords || s.QuoteWords > MaxQuoteWords {
		return Text{}, fmt.Errorf("policy: invalid quote_words")
	}
	if err := validateSpan(p.Text, p.HitStart, p.HitEnd); err != nil {
		return Text{}, err
	}
	if quoting(mode, p.CanonicalURL) {
		if strings.TrimSpace(p.DeepLink) == "" {
			return Text{}, fmt.Errorf("policy: missing deep link")
		}
		body, truncated := quote(p.Text, s.QuoteWords, p.HitStart, p.HitEnd)
		return Text{body: body, deepLink: p.DeepLink, truncated: truncated}, nil
	}
	return Text{body: p.Text, deepLink: p.DeepLink, truncated: false}, nil
}

func quoting(mode Mode, canonicalURL string) bool {
	switch mode {
	case QuotesOnly:
		return true
	case NoExternalOriginal:
		return strings.TrimSpace(canonicalURL) != ""
	default:
		return false
	}
}

func validateSpan(text string, start, end *int) error {
	if start == nil && end == nil {
		return nil
	}
	if start == nil || end == nil || *start < 0 || *end <= *start || *end > utf8.RuneCountInString(text) {
		return fmt.Errorf("policy: invalid hit span")
	}
	return nil
}

type word struct {
	startByte int
	endByte   int
}

func scanWords(s string) []word {
	var out []word
	byteI := 0
	startByte := -1
	for byteI < len(s) {
		r, size := utf8.DecodeRuneInString(s[byteI:])
		if unicode.IsSpace(r) {
			if startByte >= 0 {
				out = append(out, word{startByte, byteI})
				startByte = -1
			}
		} else if startByte < 0 {
			startByte = byteI
		}
		byteI += size
	}
	if startByte >= 0 {
		out = append(out, word{startByte, byteI})
	}
	return out
}

func quote(text string, n int, hitStart, hitEnd *int) (string, bool) {
	words := scanWords(text)
	if len(words) <= n {
		return text, false
	}
	start := 0
	if hitStart != nil {
		start = windowStart(text, words, *hitStart, *hitEnd, n)
	}
	first := words[start]
	last := words[start+n-1]
	return text[first.startByte:last.endByte], true
}

func windowStart(text string, words []word, hitStart, hitEnd, n int) int {
	b0 := runeToByte(text, hitStart)
	b1 := runeToByte(text, hitEnd)
	found := -1
	for i, w := range words {
		if w.startByte < b1 && w.endByte > b0 {
			found = i
			break
		}
	}
	if found < 0 {
		return 0
	}
	if found+n > len(words) {
		return len(words) - n
	}
	return found
}

func runeToByte(s string, runeIndex int) int {
	byteI := 0
	for i := 0; i < runeIndex; i++ {
		_, size := utf8.DecodeRuneInString(s[byteI:])
		byteI += size
	}
	return byteI
}
