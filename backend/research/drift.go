// Whether a follow-up plan is about the same subject as the report it continues.
// Nothing here retrieves or generates: it decides one question, so DraftPlan can
// refuse a plan that replaced the subject rather than write a report about it.

package research

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// minSubjectWordRunes excludes "law" and "war", which are too common to place a question.
const minSubjectWordRunes = 4

// minSharedSubjectWords is two: one bare shared noun is a word any two questions can use.
const minSharedSubjectWords = 2

// closedClassWords are English function words that name nothing on their own.
// They are separated from queryStop because a harvest query keeps them
// ("against" narrows a phrase) while a subject comparison must drop them.
var closedClassWords = map[string]bool{
	"against": true, "across": true, "within": true, "without": true,
	"towards": true, "toward": true, "between": true, "among": true,
	"during": true, "including": true, "according": true, "based": true,
	"whether": true, "while": true, "since": true, "after": true,
	"before": true, "upon": true, "versus": true, "than": true,
	"also": true, "only": true, "more": true, "most": true, "less": true,
	"such": true, "both": true, "each": true, "every": true, "some": true,
	"other": true, "others": true, "same": true, "over": true,
}

func subjectWords(text string) []string {
	out := make([]string, 0, 16)
	for _, word := range strings.Fields(strings.ToLower(text)) {
		clean := strings.Trim(word, "?,.;:!\"'()[]{}—–-")
		if utf8.RuneCountInString(clean) < minSubjectWordRunes {
			continue
		}
		if queryStop[clean] || closedClassWords[clean] {
			continue
		}
		out = append(out, clean)
	}
	return out
}

func questionSubject(parent *Continuation) map[string]bool {
	out := make(map[string]bool, 16)
	for _, word := range subjectWords(parent.Question) {
		out[word] = true
	}
	return out
}

func planSubject(plan Plan) []string {
	var out []string
	for _, concept := range plan.Concepts {
		out = append(out, subjectWords(concept.Term)...)
		out = append(out, subjectWords(concept.Sense)...)
	}
	for _, sub := range plan.SubQuestions {
		out = append(out, subjectWords(sub.Text)...)
		for _, query := range sub.Queries {
			out = append(out, subjectWords(query)...)
		}
	}
	return out
}

func sharedQuestionWords(plan Plan, parent *Continuation) []string {
	want := questionSubject(parent)
	seen := make(map[string]bool, len(want))
	out := make([]string, 0, 8)
	for _, word := range planSubject(plan) {
		if !want[word] || seen[word] {
			continue
		}
		seen[word] = true
		out = append(out, word)
	}
	return out
}

func isCompound(word string) bool {
	return strings.ContainsAny(word, "-")
}

func keepsParentSubject(plan Plan, parent *Continuation) bool {
	if parent == nil {
		return true
	}
	if len(questionSubject(parent)) == 0 {
		return true
	}
	shared := sharedQuestionWords(plan, parent)
	if len(shared) >= minSharedSubjectWords {
		return true
	}
	for _, word := range shared {
		if isCompound(word) {
			return true
		}
	}
	return false
}

func parentSubjectDrift(plan Plan, parent *Continuation) error {
	if keepsParentSubject(plan, parent) {
		return nil
	}
	return fmt.Errorf("%w: the plan changed the subject, and this turn continues the report on %q; "+
		"keep every sub-question, query and concept inside that subject",
		ErrPlanOffTopic, clip(strings.TrimSpace(parent.Question), 300))
}
