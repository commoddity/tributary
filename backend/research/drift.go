package research

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// minSharedSubjectWords is two: one shared word is a noun any two questions can use.
const minSharedSubjectWords = 2

// minSubjectWordRunes excludes "law" and "war", which are too common to place a question.
const minSubjectWordRunes = 4

var driftStop = map[string]bool{
	"against": true, "across": true, "within": true, "without": true,
	"towards": true, "toward": true, "between": true, "among": true,
	"during": true, "including": true, "according": true, "based": true,
	"whether": true, "while": true, "since": true, "after": true,
	"before": true, "upon": true, "versus": true, "than": true,
	"also": true, "only": true, "more": true, "most": true, "less": true,
	"such": true, "both": true, "each": true, "every": true, "some": true,
	"other": true, "others": true, "same": true, "into": true, "over": true,
}

func subjectWords(text string) []string {
	out := make([]string, 0, 16)
	for _, word := range strings.Fields(strings.ToLower(text)) {
		clean := strings.Trim(word, "?,.;:!\"'()[]{}—–-")
		if utf8.RuneCountInString(clean) < minSubjectWordRunes {
			continue
		}
		if queryStop[clean] || driftStop[clean] {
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

func parentSubject(parent *Continuation) map[string]bool {
	out := make(map[string]bool, 24)
	add := func(text string) {
		for _, word := range subjectWords(text) {
			out[word] = true
		}
	}
	add(parent.Question)
	for _, title := range parent.Works {
		add(title)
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

func sharedSubjectWords(plan Plan, parent *Continuation) []string {
	want := parentSubject(parent)
	seen := make(map[string]bool, len(want))
	out := make([]string, 0, minSharedSubjectWords)
	for _, word := range planSubject(plan) {
		if !want[word] || seen[word] {
			continue
		}
		seen[word] = true
		out = append(out, word)
	}
	return out
}

func sharesQuestionSubject(plan Plan, parent *Continuation) bool {
	question := questionSubject(parent)
	for _, word := range planSubject(plan) {
		if question[word] {
			return true
		}
	}
	return false
}

func keepsParentSubject(plan Plan, parent *Continuation) bool {
	if parent == nil {
		return true
	}
	if len(parentSubject(parent)) == 0 {
		return true
	}
	if len(sharedSubjectWords(plan, parent)) < minSharedSubjectWords {
		return false
	}
	return sharesQuestionSubject(plan, parent)
}

func parentSubjectDrift(plan Plan, parent *Continuation) error {
	if keepsParentSubject(plan, parent) {
		return nil
	}
	return fmt.Errorf("%w: the plan changed the subject, and this turn continues the report on %q; "+
		"keep every sub-question, query and concept inside that subject",
		ErrPlanOffTopic, clip(strings.TrimSpace(parent.Question), 300))
}
