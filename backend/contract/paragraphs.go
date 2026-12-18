package contract

import "unicode/utf8"

// NormalizedText returns the stored prose form of section or segment text:
// NFC, one space inside a paragraph, blank-line paragraph breaks kept.
func NormalizedText(s string) string { return prose(s) }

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
// begins in the normalized text, starting at 0. Each source paragraph is
// normalized with prose(); nil is returned unless joining them with single
// spaces reproduces text exactly.
func ParagraphStartsFromParagraphs(text string, paragraphs []string) []int {
	if len(paragraphs) < 2 {
		return nil
	}
	normalized := make([]string, 0, len(paragraphs))
	for _, p := range paragraphs {
		if q := prose(p); q != "" {
			normalized = append(normalized, q)
		}
	}
	if len(normalized) < 2 {
		return nil
	}
	joined := ""
	starts := make([]int, 0, len(normalized))
	cursor := 0
	for i, p := range normalized {
		if i > 0 {
			joined += " "
			cursor++
		}
		starts = append(starts, cursor)
		joined += p
		cursor += runeLen(p)
	}
	if joined != text {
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
