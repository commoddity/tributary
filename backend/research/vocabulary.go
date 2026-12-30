package research

import (
	"strings"

	"github.com/commoddity/tributary/backend/database/store"
)

// VocabularyBlock renders matched vocabulary candidates as optional reference
// material for the planner prompt. Empty candidates return an empty string so
// the prompt stays unchanged when the vocabulary is disabled or matches nothing.
func VocabularyBlock(candidates []store.VocabularyCandidate) string {
	if len(candidates) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\nVocabulary candidates (optional reference material):\n")
	b.WriteString("These entries were matched from the operator's vocabulary. They are candidates, not findings: copy, split a term by sense, or ignore them. ")
	b.WriteString("A vocabulary sense is a candidate, not a finding: do not invent a beneficiary cohort the question names unless a vocabulary sense or the question itself supplies it, ")
	b.WriteString("and do not copy a reported view into a concept gloss as if the cited work asserted it.\n")
	for _, c := range candidates {
		b.WriteString("- ")
		b.WriteString(c.Term)
		b.WriteString(" (")
		b.WriteString(c.Kind)
		b.WriteString(")")
		if len(c.Senses) > 0 {
			b.WriteString(":\n")
			for _, s := range c.Senses {
				b.WriteString("    - ")
				b.WriteString(s.Label)
				if s.Gloss != "" {
					b.WriteString(": ")
					b.WriteString(s.Gloss)
				}
				if s.Sense != "" {
					b.WriteString(" — ")
					b.WriteString(s.Sense)
				}
				if s.Period != "" {
					b.WriteString(" [")
					b.WriteString(s.Period)
					b.WriteString("]")
				}
				if s.Disambiguation != "" {
					b.WriteString(" (")
					b.WriteString(s.Disambiguation)
					b.WriteString(")")
				}
				b.WriteString("\n")
			}
		} else {
			b.WriteString("\n")
		}
		for _, rel := range c.Relations {
			b.WriteString("    - relation: ")
			b.WriteString(rel.From)
			b.WriteString(" ")
			b.WriteString(rel.Predicate)
			b.WriteString(" ")
			b.WriteString(rel.To)
			if rel.Why != "" {
				b.WriteString(" — ")
				b.WriteString(rel.Why)
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}
