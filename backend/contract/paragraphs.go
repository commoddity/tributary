package contract

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// NormalizedText returns the stored prose form of section or segment text:
// NFC, one space inside a paragraph, blank-line paragraph breaks kept.
func NormalizedText(s string) string { return prose(s) }

// ParagraphStartsWithHeadings computes paragraph boundaries plus the subset
// that are headings. Each normalized paragraph is located in text in order; text
// between two paragraphs (tables, figures, captions) is absorbed into the
// preceding paragraph's span rather than failing the whole section.
// headingIdx indexes paragraphs entries.
func ParagraphStartsWithHeadings(text string, paragraphs []string, headingIdx []int) (starts, headingStarts []int, ok bool) {
	if len(paragraphs) < 2 {
		return nil, nil, false
	}
	headings := make(map[int]bool, len(headingIdx))
	for _, idx := range headingIdx {
		headings[idx] = true
	}
	type para struct {
		text    string
		heading bool
	}
	normalized := make([]para, 0, len(paragraphs))
	for i, p := range paragraphs {
		if q := prose(p); q != "" {
			normalized = append(normalized, para{text: q, heading: headings[i]})
		}
	}
	if len(normalized) < 2 {
		return nil, nil, false
	}
	textOf := func(p para) string { return p.text }
	isHeading := func(p para) bool { return p.heading }
	return alignParagraphs(text, normalized, textOf, isHeading)
}

func alignParagraphs[T any](text string, items []T, textOf func(T) string, isHeading func(T) bool) (starts, headingStarts []int, ok bool) {
	runes := []rune(text)
	if len(runes) == 0 {
		return nil, nil, false
	}
	starts = make([]int, 0, len(items))
	cursor := 0
	for i, item := range items {
		p := textOf(item)
		at, end := findParagraph(runes, cursor, p)
		if at < 0 {
			return nil, nil, false
		}
		start := at
		if i == 0 {
			start = 0
		}
		starts = append(starts, start)
		if isHeading(item) {
			headingStarts = append(headingStarts, start)
		}
		cursor = end
	}
	if len(starts) < 2 || starts[0] != 0 {
		return nil, nil, false
	}
	return starts, headingStarts, true
}

func findParagraph(runes []rune, from int, p string) (start, end int) {
	if from < 0 {
		from = 0
	}
	if at := indexRunes(runes, from, p); at >= 0 {
		return at, at + runeLen(p)
	}
	if cp := canonicalParagraph(p); cp != p {
		if at := indexRunes(runes, from, cp); at >= 0 {
			return at, at + runeLen(cp)
		}
	}
	pn := punctuationRunes(p)
	if len(pn) < 3 {
		return -1, -1
	}
	for i := from; i < len(runes); i++ {
		if i > 0 && !isBoundaryRune(runes[i-1]) {
			continue
		}
		j := i
		k := 0
		for j < len(runes) && k < len(pn) {
			if runeMatchesPunct(runes[j], pn[k]) {
				j++
				k++
				continue
			}
			if k > 0 && j+1 < len(runes) && runeMatchesPunct(runes[j+1], pn[k]) {
				j++
				continue
			}
			break
		}
		if k == len(pn) && (j >= len(runes) || isBoundaryRune(runes[j])) {
			return i, j
		}
	}
	return -1, -1
}

func runeMatchesPunct(r rune, want rune) bool {
	if unicode.IsLetter(r) || unicode.IsDigit(r) {
		return unicode.ToLower(r) == want
	}
	return false
}

func canonicalParagraph(s string) string {
	s = strings.ReplaceAll(s, "’", "'")
	s = strings.ReplaceAll(s, "‘", "'")
	s = strings.ReplaceAll(s, "“", "\"")
	s = strings.ReplaceAll(s, "”", "\"")
	s = strings.ReplaceAll(s, "\u00a0", " ")
	var b strings.Builder
	space := false
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			space = false
			b.WriteRune(unicode.ToLower(r))
		case unicode.IsSpace(r):
			space = true
		}
	}
	return b.String()
}

func punctuationRunes(s string) []rune {
	var out []rune
	for _, r := range canonicalParagraph(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			out = append(out, r)
		}
	}
	return out
}

func indexRunes(runes []rune, from int, needle string) int {
	if needle == "" || from > len(runes) {
		return -1
	}
	n := []rune(needle)
	for i := from; i+len(n) <= len(runes); i++ {
		if i > 0 && !isBoundaryRune(runes[i-1]) {
			continue
		}
		end := i + len(n)
		if end < len(runes) && !isBoundaryRune(runes[end]) {
			continue
		}
		match := true
		for j := range n {
			if runes[i+j] != n[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

func isBoundaryRune(r rune) bool {
	return r == ' ' || r == '\n' || r == '\t' || r == '"' || r == '(' || r == '[' || r == '—' || r == '–'
}

// ParagraphStarts returns rune offsets into text where each paragraph begins.
// A section with fewer than two paragraphs returns nil. Paragraph breaks are
// blank lines in text, as prose() emits.
func ParagraphStarts(text string) []int {
	paragraphs := paragraphTexts(text)
	if len(paragraphs) < 2 {
		return nil
	}
	starts := make([]int, 0, len(paragraphs))
	cursor := 0
	for i, p := range paragraphs {
		if i > 0 {
			cursor += len("\n\n")
		}
		starts = append(starts, cursor)
		cursor += runeLen(p)
	}
	return starts
}

// ParagraphStartsFromParagraphs computes rune offsets where each paragraph
// begins in the normalized text, starting at 0. Paragraphs are located in order
// and text between them is absorbed into the preceding paragraph's span; nil is
// returned when the first paragraph is not at offset 0 or a paragraph cannot be
// found.
func ParagraphStartsFromParagraphs(text string, paragraphs []string) []int {
	if len(paragraphs) < 2 {
		return nil
	}
	type para struct{ text string }
	normalized := make([]para, 0, len(paragraphs))
	for _, p := range paragraphs {
		if q := prose(p); q != "" {
			normalized = append(normalized, para{text: q})
		}
	}
	if len(normalized) < 2 {
		return nil
	}
	textOf := func(p para) string { return p.text }
	isHeading := func(para) bool { return false }
	starts, _, ok := alignParagraphs(text, normalized, textOf, isHeading)
	if !ok {
		return nil
	}
	return starts
}

// ValidateParagraphStarts returns starts when they are strictly increasing
// rune offsets beginning at 0 and below text's rune length, else nil. A
// single-paragraph text has no boundaries and returns nil.
func ValidateParagraphStarts(text string, starts []int) []int {
	return paragraphStartsFor(starts, runeLen(text))
}

func paragraphStartsFor(starts []int, textLen int) []int {
	if len(starts) < 2 || textLen == 0 || starts[0] != 0 {
		return nil
	}
	out := make([]int, 0, len(starts))
	prev := 0
	for i, n := range starts {
		if n < 0 || n >= textLen || (i > 0 && n <= prev) {
			return nil
		}
		prev = n
		out = append(out, n)
	}
	return out
}

func paragraphTexts(text string) []string {
	text = replaceNewlines(text)
	var out []string
	var current []string
	flush := func() {
		if p := joinFields(current); p != "" {
			out = append(out, p)
		}
		current = current[:0]
	}
	for _, line := range splitLines(text) {
		if trimSpace(line) == "" {
			flush()
			continue
		}
		current = append(current, line)
	}
	flush()
	return out
}

func runeLen(s string) int { return utf8.RuneCountInString(s) }
