// Importing questions written by a person into a runnable set.
//
// The brief asks people for their own questions and the standard a good answer would have to
// meet. What comes back is prose in a markdown file, and without this step the workflow stops
// short: somebody has to hand-write YAML before the questions can be run, which is where a
// question gets mistyped and a standard gets dropped.
//
// Two decisions shape the result.
//
// First, the set is judging-only. A person's "where I would look" is a guess made before
// seeing the corpus, and turning a guess into gold would decide in advance that the answer
// must be found there. Gold is a retrieval-scoring convenience; a question written to find
// out whether the system is any use is scored on how the answer reads.
//
// Second, the person's words are kept whole. The question becomes the question and the
// standard becomes the notes, because the notes are what the judge scores against — a
// paraphrase of somebody's standard is no longer their standard.
package evals

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// IntakeQuestion is one question as a person wrote it.
type IntakeQuestion struct {
	Question string
	// Standard is what a good answer would have to contain, in the author's words.
	Standard string
	// Where is the author's guess at which works bear on it. Recorded but never gold.
	Where string
	// Else carries anything the author added outside the numbered questions.
	Else string
	// Author is who wrote it, when the sheet says. A question written by a person is
	// worth more than one written by whoever built the system, so the provenance is
	// recorded rather than discarded — the set's description names every author.
	Author string
}

// intakeHeadingPattern matches a field label in the intake sheet, with or without markdown
// emphasis, and captures text after it on the same line.
//
// The trailing \b matters: without it the phrase "Your questions will be used only to
// develop…" in the sheet's prose matches "your question" and the rest of the sentence is
// imported as a question.
var intakeHeadingPattern = regexp.MustCompile(`(?i)^[\s*_#]*(your question|what a good answer would have to contain|where you would look|anything else)\b[\s*_]*[:.]?[\s*_]*(.*)$`)

// intakeFromPattern matches the attribution line the web form writes: "From: A Name".
var intakeFromPattern = regexp.MustCompile(`(?i)^[\s*_#]*from\s*[:]\s*(.+?)[\s*_]*$`)

// fencePattern matches a fenced block delimiter.
var fencePattern = regexp.MustCompile("^\\s*(?:```|~~~)")

// intakeField collects one field's content.
//
// Fenced text and unfenced prose are kept apart because the shipped template puts its
// instructions in prose ("**What a good answer would have to contain** for you to come away
// satisfied") while the answer belongs in the fence. Preferring the fence means the template's
// own words never end up in a question or a standard, and falling back to prose keeps an
// emailed reply usable, where there are no fences at all.
type intakeField struct {
	fenced []string
	prose  []string
}

// text returns the field's content, preferring fenced text when there is any.
func (f intakeField) text() string {
	if len(f.fenced) > 0 {
		return strings.TrimSpace(strings.Join(f.fenced, "\n"))
	}
	return strings.TrimSpace(strings.Join(f.prose, "\n"))
}

// ParseQuestionIntake reads a filled-in intake sheet.
//
// It is deliberately forgiving about everything except two things: a numbered question with
// no question text is reported, and a question with no standard is reported as a problem
// rather than imported with empty notes. A standard is what the judge scores against, so a
// question without one would be scored against nothing and pass by default.
func ParseQuestionIntake(sheet string) ([]IntakeQuestion, []string, error) {
	var out []IntakeQuestion
	var problems []string

	var current *IntakeQuestion
	// author is the sheet's "From:" line, applied to every question it contains.
	author := ""
	fields := map[string]*intakeField{
		"question": {}, "standard": {}, "where": {}, "else": {},
	}
	field := "question"
	inFence := false
	var fenced []string

	reset := func() {
		fields = map[string]*intakeField{
			"question": {}, "standard": {}, "where": {}, "else": {},
		}
		field = "question"
	}

	flushQuestion := func() {
		if current == nil {
			return
		}
		cur := *current
		cur.Question = fields["question"].text()
		cur.Standard = fields["standard"].text()
		cur.Where = fields["where"].text()
		cur.Else = fields["else"].text()
		cur.Author = author
		out = append(out, cur)
		current = nil
		reset()
	}

	for _, line := range strings.Split(sheet, "\n") {
		if fencePattern.MatchString(line) {
			if inFence {
				if f := fields[field]; f != nil {
					f.fenced = append(f.fenced, strings.Join(fenced, "\n"))
				}
				fenced = nil
				inFence = false
				continue
			}
			inFence = true
			continue
		}
		if inFence {
			fenced = append(fenced, line)
			continue
		}
		if m := intakeFromPattern.FindStringSubmatch(line); m != nil {
			author = strings.TrimSpace(m[1])
			continue
		}
		if m := intakeHeadingPattern.FindStringSubmatch(line); m != nil {
			label := strings.ToLower(m[1])
			if label == "anything else" {
				flushQuestion()
				current = &IntakeQuestion{}
				field = "else"
			} else {
				switch {
				case strings.HasPrefix(label, "your question"):
					// A second "your question" for the same slot starts a new question only
					// if the previous one already has a question of its own.
					if current != nil && fields["question"].text() != "" {
						flushQuestion()
					}
					if current == nil {
						current = &IntakeQuestion{}
					}
					field = "question"
				case strings.HasPrefix(label, "what a good answer"):
					if current == nil {
						current = &IntakeQuestion{}
					}
					field = "standard"
				case strings.HasPrefix(label, "where you would look"):
					if current == nil {
						current = &IntakeQuestion{}
					}
					field = "where"
				}
			}
			// Text after the label is instruction in the shipped template, so it goes to the
			// prose slot, which a fence overrides.
			if rest := strings.TrimSpace(m[2]); rest != "" {
				if f := fields[field]; f != nil {
					f.prose = append(f.prose, rest)
				}
			}
			continue
		}
		// Prose between fenced blocks belongs to the current field in its weak slot.
		if current != nil {
			if f := fields[field]; f != nil {
				f.prose = append(f.prose, line)
			}
		}
	}
	flushQuestion()

	// Keep only entries that carry a question; an "anything else" block with no question is
	// a note rather than a question.
	kept := make([]IntakeQuestion, 0, len(out))
	for _, q := range out {
		if strings.TrimSpace(q.Question) == "" {
			// An "anything else" block carries no question of its own. Attaching it to the
			// last real question keeps the author's note instead of discarding it, since the
			// note is often the clearest statement of what the tool cannot do.
			if extra := strings.TrimSpace(q.Else); extra != "" && len(kept) > 0 {
				last := &kept[len(kept)-1]
				if last.Else != "" {
					last.Else += "\n\n" + extra
				} else {
					last.Else = extra
				}
			}
			continue
		}
		if strings.TrimSpace(q.Standard) == "" {
			problems = append(problems, fmt.Sprintf("%q: no standard recorded", truncateQuestion(q.Question)))
		}
		kept = append(kept, q)
	}
	if len(kept) == 0 {
		return nil, problems, fmt.Errorf("evals: no questions found; the sheet may be empty or in an unexpected shape")
	}
	sort.Strings(problems)
	return kept, problems, nil
}

// IntakeToSet turns imported questions into a judging-only set.
//
// kind is assigned rather than inferred, because a person writing a question does not think
// in our taxonomy and guessing would put a wrong label on the report. The rubric depends on
// class and mode, not kind, so nothing is scored differently for it.
//
// An "anything else" note is carried into the description rather than dropped. It is often
// the most direct statement of what a person wanted that the tool cannot do, and the fields
// above have nowhere to put it.
func IntakeToSet(name string, questions []IntakeQuestion) Set {
	description := "Questions written by a reader before seeing the corpus, with the standard " +
		"a good answer would have to meet. Judging-only: no gold, because the point is how " +
		"an answer reads rather than whether a named document was found."
	var notes []string
	var authors []string
	seenAuthor := make(map[string]bool, 4)
	for _, in := range questions {
		if extra := strings.TrimSpace(in.Else); extra != "" {
			notes = append(notes, extra)
		}
		if name := strings.TrimSpace(in.Author); name != "" && !seenAuthor[name] {
			seenAuthor[name] = true
			authors = append(authors, name)
		}
	}
	if len(authors) > 0 {
		// Provenance survives because a question written by a person is worth more than one
		// written by whoever built the system, and a report that cannot say who wrote them
		// cannot make that distinction later.
		description += "\n\nWritten by: " + strings.Join(authors, ", ") + "."
	}
	if len(notes) > 0 {
		description += "\n\nWhat the author added alongside the questions:\n\n" +
			strings.Join(notes, "\n\n")
	}
	set := Set{
		Name:        name,
		Description: description,
		JudgingOnly: true,
		Questions:   make([]Question, 0, len(questions)),
	}
	used := make(map[string]bool, len(questions))
	for i, in := range questions {
		// A question with no standard is skipped rather than imported with empty notes. The
		// set contract rejects empty notes for a good reason — the judge would score it
		// against nothing and it would pass by default — and importing it anyway would fail
		// the whole set because one respondent left one field blank. The parser has already
		// reported it, so it is chased up rather than silently dropped.
		if strings.TrimSpace(in.Standard) == "" {
			continue
		}
		id := questionSlug(in.Question, i+1)
		for used[id] {
			id = id + "-x"
		}
		used[id] = true

		notes := in.Standard
		if strings.TrimSpace(in.Where) != "" {
			notes += "\n\nThe author expected this to bear on the question, which is a guess " +
				"rather than gold: " + strings.TrimSpace(in.Where)
		}
		set.Questions = append(set.Questions, Question{
			ID:       id,
			Question: strings.TrimSpace(in.Question),
			Kind:     KindTheory,
			Class:    ClassGeneral,
			Mode:     ModeResearch,
			Notes:    notes,
		})
	}
	return set
}

// questionSlug builds a stable id from the opening words of a question.
//
// Readable ids matter because a person will see them again in a review document, and a
// question is easier to find by its own words than by a number.
func questionSlug(question string, fallback int) string {
	words := regexp.MustCompile(`[^a-z0-9]+`).Split(strings.ToLower(question), -1)
	kept := make([]string, 0, 5)
	for _, w := range words {
		if w == "" || stopSlugWords[w] {
			continue
		}
		kept = append(kept, w)
		if len(kept) == 5 {
			break
		}
	}
	if len(kept) == 0 {
		return fmt.Sprintf("q%02d", fallback)
	}
	return strings.Join(kept, "-")
}

// stopSlugWords are words that carry no identifying weight in an id.
var stopSlugWords = map[string]bool{
	"the": true, "a": true, "an": true, "is": true, "are": true, "was": true, "were": true,
	"what": true, "why": true, "how": true, "does": true, "do": true, "did": true,
	"and": true, "of": true, "in": true, "to": true, "for": true, "on": true, "that": true,
	"it": true, "its": true, "there": true, "which": true, "who": true, "when": true,
}

// truncateQuestion shortens a question for use in an error message.
func truncateQuestion(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) <= 60 {
		return s
	}
	return s[:60] + "…"
}
