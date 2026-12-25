package research

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/commoddity/tributary/backend/report"
)

func skeletonGaps(plan Plan, rep report.Report) []string {
	if len(plan.Relations) == 0 {
		return nil
	}
	byID := make(map[string]Concept, len(plan.Concepts))
	for _, concept := range plan.Concepts {
		byID[concept.ID] = concept
	}
	words, folded := proseIndex(reportProse(rep))
	out := make([]string, 0, len(plan.Relations))
	for _, rel := range plan.Relations {
		from, okFrom := byID[rel.From]
		to, okTo := byID[rel.To]
		if !okFrom || !okTo {
			continue
		}
		if mentionsLoosely(folded, words, from.Term) && mentionsLoosely(folded, words, to.Term) {
			continue
		}
		out = append(out, fmt.Sprintf(
			"The plan says %s %s %s, and the report never addresses both terms: %s",
			from.Term, rel.Relation, to.Term, rel.Why))
	}
	return out
}

func reportProse(rep report.Report) string {
	var b strings.Builder
	for _, section := range rep.Sections {
		for _, block := range section.Blocks {
			b.WriteString(block.Text)
			b.WriteByte('\n')
		}
	}
	for _, block := range rep.Synthesis {
		b.WriteString(block.Text)
		b.WriteByte('\n')
	}
	return b.String()
}

func proseIndex(prose string) (map[string]bool, string) {
	folded := strings.ToLower(prose)
	words := make(map[string]bool)
	for _, field := range strings.FieldsFunc(folded, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if field != "" {
			words[field] = true
		}
	}
	return words, folded
}

func mentionsLoosely(foldedProse string, words map[string]bool, term string) bool {
	want := strings.ToLower(strings.TrimSpace(term))
	if want == "" {
		return false
	}
	if strings.Contains(foldedProse, want) {
		return true
	}
	tokens := strings.FieldsFunc(want, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if len(tokens) == 0 {
		return false
	}
	for _, token := range tokens {
		if !hasStem(words, token) {
			return false
		}
	}
	return true
}

func hasStem(words map[string]bool, token string) bool {
	if words[token] {
		return true
	}
	if len(token) < 4 {
		return false
	}
	stem := stemToken(token)
	for word := range words {
		if len(word) >= 4 && stemToken(word) == stem {
			return true
		}
	}
	return false
}

func stemToken(token string) string {
	for _, suffix := range []string{"ing", "ed", "es", "s"} {
		if strings.HasSuffix(token, suffix) && utf8.RuneCountInString(token)-len(suffix) >= 3 {
			return strings.TrimSuffix(token, suffix)
		}
	}
	return token
}
