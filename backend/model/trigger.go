package model

import (
	"strings"
	"unicode"
)

// TriggerHit reports whether question carries any term from the operator's list.
//
// A term matches only as a whole token sequence: `labour` does not match
// `labourers`, and a phrase matches only where its words are adjacent. Matching
// folds case and treats any non-letter, non-digit character as a boundary, so a
// comma or a hyphen bounds a word without being part of it.
func TriggerHit(terms []string, question string) bool {
	text := tokenize(question)
	if len(text) == 0 {
		return false
	}
	for _, term := range terms {
		want := tokenize(term)
		if len(want) == 0 {
			continue
		}
		if containsSequence(text, want) {
			return true
		}
	}
	return false
}

func tokenize(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func containsSequence(text, want []string) bool {
	if len(want) > len(text) {
		return false
	}
	for i := 0; i+len(want) <= len(text); i++ {
		match := true
		for j := range want {
			if text[i+j] != want[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
