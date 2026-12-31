package research

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/report"
)

var relationDispositionStatuses = map[string]string{
	"confirmed":    report.RelationConfirmed,
	"supports":     report.RelationConfirmed,
	"supported":    report.RelationConfirmed,
	"refuted":      report.RelationRefuted,
	"refutes":      report.RelationRefuted,
	"contradicted": report.RelationRefuted,
	"not_reached":  report.RelationNotReached,
	"not reached":  report.RelationNotReached,
	"unreached":    report.RelationNotReached,
	"open":         report.RelationNotReached,
}

func normalizedRelationStatus(status string) string {
	return relationDispositionStatuses[strings.ToLower(strings.TrimSpace(status))]
}

func isKnownRelationStatus(status string) bool {
	_, ok := relationDispositionStatuses[strings.ToLower(strings.TrimSpace(status))]
	return ok
}

var reportedViewPhrase = regexp.MustCompile(`(?i)\b(according to|in .+?'s view|as .+? (?:argues|writes|puts it|reports|notes|reads it)|holds? that|reports? that|reported that)\b`)

func reportedSpeechWhy(why string, authors []string) bool {
	trimmed := strings.TrimSpace(why)
	if trimmed == "" {
		return false
	}
	if reportedViewPhrase.MatchString(trimmed) {
		return true
	}
	return clarify.ReportedContradictionClaim(trimmed, authors)
}

func relationKey(from, to string) string {
	return from + "->" + to
}

func relationDispositions(plan Plan, draft writeDraft, c *citer) ([]report.RelationDisposition, []string) {
	if len(plan.Relations) == 0 {
		return nil, nil
	}
	idForTerm := make(map[string]string, len(plan.Concepts))
	for _, concept := range plan.Concepts {
		if term := strings.ToLower(strings.TrimSpace(concept.Term)); term != "" {
			idForTerm[term] = concept.ID
		}
	}
	resolve := func(endpoint string) string {
		trimmed := strings.TrimSpace(endpoint)
		if id, ok := idForTerm[strings.ToLower(trimmed)]; ok {
			return id
		}
		return trimmed
	}
	answered := make(map[string]draftRelation, len(draft.Relations))
	for _, rel := range draft.Relations {
		predicate := strings.TrimSpace(rel.Predicate)
		if predicate == "" {
			predicate = strings.TrimSpace(rel.Relation)
		}
		key := relationKey(resolve(rel.From), resolve(rel.To))
		if predicate != "" {
			answered[key+"|"+predicate] = rel
		}
		answered[key] = rel
	}
	concepts := make(map[string]Concept, len(plan.Concepts))
	for _, concept := range plan.Concepts {
		concepts[concept.ID] = concept
	}
	rows := make(map[int64]report.Source, len(c.rows))
	for id := range c.rows {
		rows[id] = c.rows[id]
	}
	var out []report.RelationDisposition
	var openQuestions []string
	for _, rel := range plan.Relations {
		from, okFrom := concepts[rel.From]
		to, okTo := concepts[rel.To]
		if !okFrom || !okTo {
			out = append(out, report.RelationDisposition{
				Predicate: rel.Relation, Why: rel.Why, Status: report.RelationNotReached,
				Note: "The plan names a term this report's concepts do not hold.", Synthesised: true,
			})
			continue
		}
		key := relationKey(rel.From, rel.To)
		answer, ok := answered[key+"|"+rel.Relation]
		if !ok {
			answer, ok = answered[key]
		}
		if !ok {
			out = append(out, report.RelationDisposition{
				From: from.Term, To: to.Term, Predicate: rel.Relation, Why: rel.Why,
				Status: report.RelationNotReached,
				Note:   "The report did not address this relation.", Synthesised: true,
			})
			continue
		}
		status := normalizedRelationStatus(answer.Status)
		if status == "" {
			out = append(out, report.RelationDisposition{
				From: from.Term, To: to.Term, Predicate: rel.Relation, Why: rel.Why,
				Status: report.RelationNotReached,
				Note:   "The report gave this relation a status the reader cannot act on.", Synthesised: true,
			})
			answered[key] = answer
			continue
		}
		answer.Status = status
		answered[key+rel.Relation] = answer
		answered[key] = answer
		evidenceIDs := validEvidenceIDs([]int64(answer.Evidence), c)
		authors := make([]string, 0, len(evidenceIDs))
		for _, id := range evidenceIDs {
			if src, exists := rows[id]; exists {
				authors = append(authors, src.Authors...)
			}
		}
		if status == report.RelationConfirmed && reportedSpeechWhy(rel.Why, authors) && !predicateStatedInEvidence(rel, evidenceIDs, rows) {
			status = report.RelationNotReached
		}
		evidence := c.numberIDs(evidenceIDs)
		note := strings.TrimSpace(answer.Note)
		answer.Status = status
		answer.Note = note
		answered[key+"|"+rel.Relation] = answer
		answered[key] = answer
		out = append(out, report.RelationDisposition{
			From: from.Term, To: to.Term, Predicate: rel.Relation, Why: rel.Why,
			Status: status, Evidence: evidence, Note: note,
		})
		if status == report.RelationNotReached {
			openQuestions = append(openQuestions, unreachedRelationQuestion(from.Term, rel, to.Term, note))
		}
	}
	return out, openQuestions
}

func predicateStatedInEvidence(rel Relation, evidenceIDs []int64, rows map[int64]report.Source) bool {
	predicate := strings.ToLower(strings.TrimSpace(rel.Relation))
	if predicate == "" {
		return false
	}
	for _, id := range evidenceIDs {
		src, ok := rows[id]
		if !ok {
			continue
		}
		if strings.Contains(strings.ToLower(src.Quote), predicate) {
			return true
		}
	}
	return false
}

func unreachedRelationQuestion(from string, rel Relation, to string, note string) string {
	question := fmt.Sprintf("The evidence does not reach the plan's claim that %s %s %s. What passage would state that relation?", from, rel.Relation, to)
	if note != "" {
		question += " " + note
	}
	return question
}
