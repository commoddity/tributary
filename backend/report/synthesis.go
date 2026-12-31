package report

import (
	"fmt"
	"strings"
)

// sourceNumber is the number a source is printed under.
func sourceNumber(index int, src Source) int {
	if src.N > 0 {
		return src.N
	}
	return index + 1
}

// Turn is one finished report as the thread stored it.
type Turn struct {
	Question             string
	Summary              string
	Sections             []Section
	Synthesis            []Block
	Glossary             []GlossaryEntry
	OpenQuestions        []string
	Contradictions       []Contradiction
	RelationDispositions []RelationDisposition
	// Sources carry the thread's citation numbers in N, not their position here.
	Sources    []Source
	Partial    bool
	Unanswered []string
}

// Combine merges a thread's reports into one document.
func Combine(turns []Turn) Report {
	if len(turns) == 0 {
		return Report{}
	}
	out := Report{Question: "Compiled report"}
	seen := make(map[int]bool)
	for i, part := range turns {
		heading := strings.TrimSpace(part.Question)
		if heading == "" {
			heading = fmt.Sprintf("Question %d", i+1)
		}
		chapter := Section{Title: heading, Level: 1}
		if body := strings.TrimSpace(part.Summary); body != "" {
			chapter.Blocks = []Block{{Text: body}}
		}
		out.Sections = append(out.Sections, chapter)
		for _, section := range part.Sections {
			out.Sections = append(out.Sections, Section{
				ID:     section.ID,
				Kind:   section.Kind,
				Title:  section.Title,
				Lens:   section.Lens,
				Blocks: section.Blocks,
				Level:  2,
			})
		}
		if len(part.Synthesis) > 0 {
			out.Sections = append(out.Sections, Section{
				Title:  "Synthesis",
				Blocks: part.Synthesis,
				Level:  2,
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
		out.RelationDispositions = append(out.RelationDispositions, part.RelationDispositions...)
		out.OpenQuestions = appendUnique(out.OpenQuestions, part.OpenQuestions...)
		out.Unanswered = appendUnique(out.Unanswered, part.Unanswered...)
		out.Glossary = appendUniqueGlossary(out.Glossary, part.Glossary...)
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
	fmt.Fprintf(&b, "This document collects %d answers written one after another, in the order they were produced, under one shared source list. ", turns)
	b.WriteString("Nothing here is new: every finding and citation is the one its own answer reported, and a question an answer could not settle stays open at the end.")
	return b.String()
}

// appendUnique appends the strings not already present, keeping first-seen order.
// appendUniqueGlossary appends glossary entries whose term is not already present,
// keeping first-seen order and ignoring case.
func appendUniqueGlossary(dst []GlossaryEntry, items ...GlossaryEntry) []GlossaryEntry {
	seen := make(map[string]bool, len(dst)+len(items))
	for _, entry := range dst {
		seen[strings.ToLower(strings.TrimSpace(entry.Term))] = true
	}
	for _, entry := range items {
		term := strings.TrimSpace(entry.Term)
		def := strings.TrimSpace(entry.Definition)
		if term == "" || def == "" {
			continue
		}
		key := strings.ToLower(term)
		if seen[key] {
			continue
		}
		seen[key] = true
		dst = append(dst, GlossaryEntry{Term: term, Definition: def})
	}
	return dst
}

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
