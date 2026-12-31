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
	answered := make(map[string]report.RelationDisposition, len(rep.RelationDispositions))
	for _, d := range rep.RelationDispositions {
		key := strings.ToLower(strings.TrimSpace(d.From)) + "|" + strings.ToLower(strings.TrimSpace(d.Predicate)) + "|" + strings.ToLower(strings.TrimSpace(d.To))
		answered[key] = d
	}
	out := make([]string, 0, len(plan.Relations))
	for _, rel := range plan.Relations {
		from, okFrom := byID[rel.From]
		to, okTo := byID[rel.To]
		if !okFrom || !okTo {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(from.Term)) + "|" + strings.ToLower(strings.TrimSpace(rel.Relation)) + "|" + strings.ToLower(strings.TrimSpace(to.Term))
		idKey := strings.ToLower(strings.TrimSpace(rel.From)) + "|" + strings.ToLower(strings.TrimSpace(rel.Relation)) + "|" + strings.ToLower(strings.TrimSpace(rel.To))
		if d, ok := answered[key]; ok && isKnownRelationStatus(d.Status) && !d.Synthesised {
			continue
		}
		if d, ok := answered[idKey]; ok && isKnownRelationStatus(d.Status) && !d.Synthesised {
			continue
		}
		out = append(out, fmt.Sprintf(
			"The plan says %s %s %s, and the report gave it no disposition (confirmed, refuted or not_reached) with evidence ids: %s",
			from.Term, rel.Relation, to.Term, rel.Why))
	}
	return out
}
