package research

import (
	"fmt"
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

// VocabularyShapeBlock describes the kind of argument a corpus argues about, without
// asking the questions to use its terms. The sample terms are marked as illustrations
// of the form so a question may use one where it sharpens a question, rather than
// copying the vocabulary into the pool.
func VocabularyShapeBlock(candidates []store.VocabularyCandidate) string {
	if len(candidates) == 0 {
		return ""
	}
	senses := 0
	kinds := make(map[string]int, len(candidates))
	for _, c := range candidates {
		if len(c.Senses) > 1 {
			senses++
		}
		kinds[c.Kind]++
	}
	var b strings.Builder
	b.WriteString("\n\nThe kind of argument this library holds:\n")
	b.WriteString("This corpus is organised around concepts that the sources themselves contest, and the vocabulary below is the operator's record of that. Write questions of that kind — ones whose answer has to distinguish a sense, trace a formulation across periods, or say which concept acts on which — without naming the vocabulary as a list. ")
	if senses > 0 {
		fmt.Fprintf(&b, "%d of these terms carry more than one sense, so a question that asks which sense a source means is the strongest kind here. ", senses)
	}
	b.WriteString("\n\nThese terms are illustrations of the form, not a word list to reproduce. Use one only where it genuinely sharpens a question:\n")
	shown := 0
	for _, c := range candidates {
		if shown >= 3 {
			break
		}
		if strings.TrimSpace(c.Term) == "" {
			continue
		}
		fmt.Fprintf(&b, "- %s (%s)\n", c.Term, c.Kind)
		shown++
	}
	return b.String()
}
