// A short review document for one reader, not a calibration sheet.
//
// The labelling sheet exists to measure whether the automatic judge agrees with a
// person, and it needs several raters, a rubric held in mind across many answers, and a
// companion file held back so the verdicts stay independent. That is the right instrument
// for calibrating a judge and the wrong one for the question a single reader can answer:
// was this answer any use to me?
//
// So this doc asks three plain questions per answer, offers one citation to spot-check,
// and shows no rubric, no verdicts, and no pass rate. A reader who disagrees with the
// system's own scoring is exactly the signal we want, and a rubric would push them into
// our vocabulary instead.
package evals

import (
	"fmt"
	"sort"
	"strings"
)

// ReaderReviewSettings chooses what the review document covers.
type ReaderReviewSettings struct {
	Report Report
	// Limit is how many answers to show. Zero selects DefaultReaderReviewLimit,
	// which is deliberately small: a reader who is tired by the fifth answer gives
	// worse judgements than one who stops at three.
	Limit int
	// PassageChars is how much of each cited passage to show inline for the
	// spot-check. Zero selects DefaultSpotCheckChars.
	PassageChars int
}

// DefaultReaderReviewLimit is how many answers one reader is asked to review.
//
// Three, not thirty. The value of this document is a careful reading of a few answers,
// and a reader's attention does not survive a longer batch.
const DefaultReaderReviewLimit = 3

// DefaultSpotCheckChars is how much of a cited passage to print for the spot-check.
//
// Enough to see whether the passage says what the answer claims, and short enough that
// checking one costs a minute rather than an hour. The full text is in the report for a
// reader who wants it.
const DefaultSpotCheckChars = 900

// ReaderReviewDoc renders the short review document.
//
// One answer per section, its question, the three questions no rubric can answer, and one
// citation to verify by hand. It carries no dimension names and no machine verdict,
// because a reader's job here is not to agree with the judge.
func ReaderReviewDoc(s ReaderReviewSettings) string {
	limit := s.Limit
	if limit <= 0 {
		limit = DefaultReaderReviewLimit
	}
	chars := s.PassageChars
	if chars <= 0 {
		chars = DefaultSpotCheckChars
	}
	answers := readerAnswers(s.Report, limit)

	var b strings.Builder
	b.WriteString("# Was this any use?\n\n")
	b.WriteString("Three answers from the research assistant, and a few questions about each. ")
	b.WriteString("There are no right answers here and nothing is being scored — we want to know ")
	b.WriteString("whether this would help you do your own work.\n\n")
	b.WriteString("Answer in whatever words suit you. \"No idea what it's on about\" is a useful ")
	b.WriteString("reply; \"fine\" tells us nothing.\n\n")
	fmt.Fprintf(&b, "Answers: **%d**. About ten minutes each, and stopping early is fine.\n\n", len(answers))
	b.WriteString("---\n\n")

	for i, a := range answers {
		fmt.Fprintf(&b, "## %d. %s\n\n", i+1, strings.TrimSpace(a.Question))
		if q, ok := findQuestion(s.Report, a.QuestionID); ok && strings.TrimSpace(q.Notes) != "" {
			fmt.Fprintf(&b, "*What we said a good answer needs:* %s\n\n", firstSentence(q.Notes))
		}
		b.WriteString("### The answer\n\n")
		b.WriteString(quote(a.Text))
		b.WriteString("\n### What do you make of it?\n\n")
		b.WriteString("**Did it answer the question you read above?**\n\n")
		b.WriteString("> \n\n")
		b.WriteString("**Was any of it wrong, or confidently stated without support?** ")
		b.WriteString("Quote the sentence if you can.\n\n> \n\n")
		b.WriteString("**Could you follow it back to a source and check it yourself?**\n\n")
		b.WriteString("> \n\n")
		b.WriteString("**Would you use an answer like this? What would you have needed instead?**\n\n")
		b.WriteString("> \n\n")

		if p, ok := spotCheckPassage(a, chars); ok {
			b.WriteString("### One citation to check by hand\n\n")
			fmt.Fprintf(&b, "The answer cites **%s**. Here is the start of that passage:\n\n", p.Title)
			b.WriteString(quote(truncateRunes(strings.TrimSpace(p.Text), chars)))
			fmt.Fprintf(&b, "\n**Does that passage support the claim the answer used it for?** ")
			b.WriteString("(yes / partly / no, and why)\n\n> \n\n")
		}
		b.WriteString("---\n\n")
	}

	b.WriteString("## Two questions about the whole thing\n\n")
	b.WriteString("**What would you want it to be able to do that it cannot?**\n\n")
	b.WriteString("> \n\n")
	b.WriteString("**What did you have to do by hand that you expected it to do for you?**\n\n")
	b.WriteString("> \n\n")
	return b.String()
}

// readerAnswers returns the answers to show, in a stable order.
//
// A comparison run keeps its answers under the baseline that produced them, so both shapes
// are read. The grounded arm is preferred when both are present: the review is about what a
// reader would actually receive, and the plain arm exists only as a comparison.
func readerAnswers(r Report, limit int) []Answer {
	out := make([]Answer, 0, len(r.Questions))
	for _, a := range r.Questions {
		if a.Err != "" || strings.TrimSpace(a.Text) == "" {
			continue
		}
		out = append(out, a)
	}
	if len(out) == 0 && r.Comparison != nil {
		for _, b := range r.Comparison.Baselines {
			if b.Baseline != BaselineGrounded {
				continue
			}
			for _, a := range b.Answers {
				if a.Err != "" || strings.TrimSpace(a.Text) == "" {
					continue
				}
				out = append(out, a)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].QuestionID < out[j].QuestionID })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// spotCheckPassage returns the passage cited first by the answer.
//
// The first citation is the one a reader would click, and checking it is the cheapest test
// of whether the whole citation apparatus is honest. A passage with no text is skipped
// rather than printed empty.
func spotCheckPassage(a Answer, chars int) (Passage, bool) {
	first := 0
	for _, p := range a.Passages {
		if strings.TrimSpace(p.Text) == "" {
			continue
		}
		if first == 0 || p.Number < first {
			first = p.Number
		}
	}
	if first == 0 {
		return Passage{}, false
	}
	for _, p := range a.Passages {
		if p.Number == first {
			return p, true
		}
	}
	return Passage{}, false
}

// quote renders text as a Markdown blockquote, one line per line.
func quote(text string) string {
	var b strings.Builder
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		b.WriteString("> ")
		b.WriteString(line)
		b.WriteString("\n")
	}
	return b.String()
}

// truncateRunes cuts at a rune boundary so a multi-byte character is never split, and
// marks that the passage continues.
func truncateRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	count := 0
	for i := range s {
		if count == n {
			return s[:i] + " …"
		}
		count++
	}
	return s
}

// firstSentence returns the opening sentence of a standard, for a one-line reminder of
// what the answer was meant to do.
func firstSentence(s string) string {
	s = strings.TrimSpace(s)
	for i, r := range s {
		if r == '.' && i+1 < len(s) && (s[i+1] == ' ' || s[i+1] == '\n') {
			return s[:i+1]
		}
	}
	return s
}
