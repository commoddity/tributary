package evals

import "strings"

// Continuation reports whether a follow-up stayed on the report it continues.
type Continuation struct {
	ParentQuestion string   `json:"parent_question"`
	SharedWorks    []string `json:"shared_works,omitempty"`
	ParentWorks    int      `json:"parent_works"`
	OnSubject      bool     `json:"on_subject"`
}

// ContinuationOf compares the works two reports cited.
func ContinuationOf(parentQuestion string, parentWorks, followUpWorks []string) Continuation {
	want := make(map[string]bool, len(parentWorks))
	for _, title := range parentWorks {
		if key := titleKey(title); key != "" {
			want[key] = true
		}
	}
	out := Continuation{ParentQuestion: parentQuestion, ParentWorks: len(want)}
	seen := make(map[string]bool, len(followUpWorks))
	for _, title := range followUpWorks {
		key := titleKey(title)
		if key == "" || seen[key] || !want[key] {
			continue
		}
		seen[key] = true
		out.SharedWorks = append(out.SharedWorks, strings.TrimSpace(title))
	}
	out.OnSubject = len(out.SharedWorks) > 0
	return out
}

func titleKey(title string) string {
	return strings.ToLower(strings.Join(strings.Fields(title), " "))
}
