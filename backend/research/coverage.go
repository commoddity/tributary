package research

import (
	"fmt"
	"strings"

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
	prose := strings.ToLower(reportProse(rep))
	out := make([]string, 0, len(plan.Relations))
	for _, rel := range plan.Relations {
		from, okFrom := byID[rel.From]
		to, okTo := byID[rel.To]
		if !okFrom || !okTo {
			continue
		}
		if mentionsLoosely(prose, from.Term) && mentionsLoosely(prose, to.Term) {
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

func mentionsLoosely(foldedProse, term string) bool {
	want := strings.ToLower(strings.TrimSpace(term))
	return want != "" && strings.Contains(foldedProse, want)
}
