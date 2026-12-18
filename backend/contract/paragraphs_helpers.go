package contract

import (
	"strings"
	"unicode"
)

func replaceNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

func splitLines(s string) []string { return strings.Split(s, "\n") }

func joinFields(lines []string) string {
	return strings.Join(strings.Fields(strings.Join(lines, " ")), " ")
}

func trimSpace(s string) string { return strings.TrimFunc(s, unicode.IsSpace) }
