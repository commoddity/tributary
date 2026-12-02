package search

// PageText returns the Unicode code-point page of text and the next offset.
// The next offset is nil when the page reaches the end.
func PageText(text string, offset, maxChars int) (string, *int) {
	runes := []rune(text)
	if offset >= len(runes) {
		return "", nil
	}
	end := offset + maxChars
	if end >= len(runes) {
		return string(runes[offset:]), nil
	}
	next := end
	return string(runes[offset:end]), &next
}
