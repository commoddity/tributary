package report

import (
	"fmt"
	"strings"
)

// sourceNumber is the number a source is printed under.
//
// A compiled report carries the thread's own numbering rather than restarting at 1, so a
// marker a reader followed in one report still points at the same passage in the combined
// one. Gaps are allowed and printed: renumbering would move every marker in prose that is
// already written.
func sourceNumber(index int, src Source) int {
	if src.N > 0 {
		return src.N
	}
	return index + 1
}

// Turn is one finished report as the thread stored it.
type Turn struct {
	Question       string
	Summary        string
	Sections       []Section
	Synthesis      []Block
	OpenQuestions  []string
	Contradictions []Contradiction
	// Sources carry the thread's citation numbers in N, not their position here.
	Sources    []Source
	Partial    bool
	Unanswered []string
}

// Combine merges a thread's reports into one document.
//
// It composes rather than rewrites. Every paragraph, marker and source is the one a
// reader already saw, so the combined report cannot disagree with the reports it is made
// of, and it costs no model call. The work it does do is the ordering (the thread's
// order), the headings (each report's own question) and one source list shared by every
// turn.
func Combine(turns []Turn) Report {
	if len(turns) == 0 {
		return Report{}
	}
	out := Report{Question: "Every report in this thread"}
	// One source per passage number. The thread numbers citations once, so the same
	// passage cited in two reports is the same number twice, not two entries.
	seen := make(map[int]bool)
	for i, part := range turns {
		heading := fmt.Sprintf("Turn %d — %s", i+1, strings.TrimSpace(part.Question))
		if body := strings.TrimSpace(part.Summary); body != "" {
			// The summary is the turn's own judgement and cites like any paragraph. A
			// compiled report that dropped it would lose exactly what each turn
			// concluded.
			out.Sections = append(out.Sections, Section{Title: heading, Blocks: []Block{{Text: body}}})
		}
		for _, section := range part.Sections {
			out.Sections = append(out.Sections, Section{
				Title:  fmt.Sprintf("Turn %d · %s", i+1, section.Title),
				Blocks: section.Blocks,
			})
		}
		if len(part.Synthesis) > 0 {
			out.Sections = append(out.Sections, Section{
				Title:  fmt.Sprintf("Turn %d · Synthesis", i+1),
				Blocks: part.Synthesis,
			})
		}
		for _, src := range part.Sources {
			n := sourceNumber(len(out.Sources), src)
			if seen[n] {
				continue
			}
			seen[n] = true
			src.N = n
			out.Sources = append(out.Sources, src)
		}
		out.Contradictions = append(out.Contradictions, part.Contradictions...)
		out.OpenQuestions = appendUnique(out.OpenQuestions, part.OpenQuestions...)
		out.Unanswered = appendUnique(out.Unanswered, part.Unanswered...)
		if part.Partial {
			out.Partial = true
		}
	}
	out.Summary = combineSummary(len(turns))
	return out
}

// combineSummary says what the document is made of, in one paragraph.
func combineSummary(turns int) string {
	if turns == 1 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "This is every report in this thread, compiled in the order it was written: %d turns sharing one source list. ", turns)
	b.WriteString("Nothing here is new. Each turn's findings and citations are the ones it reported, and a question a turn could not settle stays open below.")
	return b.String()
}

// appendUnique appends the strings not already present, keeping first-seen order.
func appendUnique(dst []string, items ...string) []string {
	seen := make(map[string]bool, len(dst)+len(items))
	for _, item := range dst {
		seen[item] = true
	}
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		dst = append(dst, trimmed)
	}
	return dst
}
