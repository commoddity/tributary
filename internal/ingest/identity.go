package ingest

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var providerPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func validProvider(slug string) bool {
	if slug == "" || utf8.RuneCountInString(slug) > 64 {
		return false
	}
	return providerPattern.MatchString(slug)
}

func validExternalID(id string) bool {
	if id == "" || utf8.RuneCountInString(id) > 512 {
		return false
	}
	if id != strings.TrimSpace(id) {
		return false
	}
	for _, r := range id {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}
