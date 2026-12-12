// A short review document that a reader fills in, for one answer batch.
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
	// PassageChars is how much of the cited passage to show. Zero selects
	// DefaultSpotCheckChars.
	PassageChars int
	// Dimensions are the rubric dimensions the reader scores, in order. Zero selects
	// DefaultReviewDimensions.
	Dimensions []Dimension
}

// DefaultReaderReviewLimit is how many answers one reader is asked to review.
const DefaultReaderReviewLimit = 3

// DefaultSpotCheckChars is how much of the cited passage to print.
const DefaultSpotCheckChars = 4000

// DefaultReviewDimensions is the rubric a reader scores.
func DefaultReviewDimensions() []Dimension {
	return []Dimension{
		DimComprehensiveness,
		DimContradictionIntegrity,
		DimSenseAccuracy,
		DimDialecticalStructure,
		DimCriticalReflexivity,
		DimAnalyticDepth,
	}
}

// ReaderReviewDoc renders the review document.
func ReaderReviewDoc(s ReaderReviewSettings) string {
	limit := s.Limit
	if limit <= 0 {
		limit = DefaultReaderReviewLimit
	}
	chars := s.PassageChars
	if chars <= 0 {
		chars = DefaultSpotCheckChars
	}
	dims := s.Dimensions
	if len(dims) == 0 {
		dims = DefaultReviewDimensions()
	}
	answers := readerAnswers(s.Report, limit)

	var b strings.Builder
	b.WriteString("# Was this any use?\n\n")
	b.WriteString("A few answers from the research assistant. For each one there are two jobs: ")
	b.WriteString("**pass or fail a handful of dimensions**, and **say whether the answer was any ")
	b.WriteString("use to you**. The first calibrates our automatic scorer; the second tells us what ")
	b.WriteString("to build next.\n\n")
	b.WriteString("There are no trick questions. \"No idea what it's on about\" is a useful reply; ")
	b.WriteString("\"fine\" tells us nothing. Write verdicts as `PASS` or `FAIL` **with a reason** — the ")
	b.WriteString("reason is what makes the verdict comparable with the machine's.\n\n")
	fmt.Fprintf(&b, "Answers: **%d**. About ten minutes each, and stopping early is fine.\n\n", len(answers))
	b.WriteString("**If you want to read the answers without scoring them, that is still useful.** ")
	b.WriteString("Leave the verdicts blank and answer the questions at the end; the import reports ")
	b.WriteString("which lines are unfinished rather than counting a blank as a pass.\n\n")

	b.WriteString("## The dimensions you are scoring\n\n")
	for _, d := range dims {
		fmt.Fprintf(&b, "- **%s** — %s\n", DimensionLabel(d), dimensionQuestion(d))
	}
	b.WriteString("\n---\n\n")

	for i, a := range answers {
		writeReviewAnswer(&b, s.Report, i+1, a, dims, chars)
	}

	b.WriteString("## Two questions about the whole thing\n\n")
	b.WriteString("**What would you want it to be able to do that it cannot?**\n\n")
	b.WriteString("> \n\n")
	b.WriteString("**What did you have to do by hand that you expected it to do for you?**\n\n")
	b.WriteString("> \n\n")
	return b.String()
}

// writeReviewAnswer renders one answer's section.
func writeReviewAnswer(b *strings.Builder, r Report, n int, a Answer, dims []Dimension, chars int) {
	fmt.Fprintf(b, "## %d. %s\n\n", n, a.QuestionID)
	fmt.Fprintf(b, "**Question.** %s\n\n", strings.TrimSpace(a.Question))

	q, hasQuestion := findQuestion(r, a.QuestionID)
	if hasQuestion && strings.TrimSpace(q.Notes) != "" {
		fmt.Fprintf(b, "**What a good answer has to contain.**\n\n%s\n\n", strings.TrimSpace(q.Notes))
	}

	b.WriteString("**The answer.**\n\n")
	b.WriteString(quote(a.Text))
	b.WriteString("\n")

	b.WriteString("**Your verdicts.** Judge these from the answer and the standard above.\n\n")
	for _, d := range dims {
		fmt.Fprintf(b, "- %s: PASS or FAIL — (your reason, in your own words)\n", DimensionLabel(d))
	}
	b.WriteString("\n")

	p, hasPassage := spotCheckPassage(a, chars)
	if hasPassage {
		b.WriteString("**One citation, to check by hand.** ")
		fmt.Fprintf(b, "The answer cites *%s* as **[%d]**. Here it is, from the start:\n\n", p.Title, p.Number)
		b.WriteString(quote(truncateRunes(strings.TrimSpace(p.Text), chars)))
		b.WriteString("\n")
		fmt.Fprintf(b, "Look at the claim in the answer marked **[%d]**. Does that passage support it?\n\n", p.Number)
		b.WriteString("> \n\n")
	}

	b.WriteString("**Did it answer the question you read above?**\n\n> \n\n")
	b.WriteString("**Was any of it wrong, or confidently stated without support?** ")
	b.WriteString("Quote the sentence if you can.\n\n> \n\n")
	b.WriteString("**Would you use an answer like this? What would you have needed instead?**\n\n> \n\n")
	b.WriteString("---\n\n")
}

// readerAnswers returns the answers to show, in a stable order.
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
			if !b.Baseline.ScoresAnswers() || b.Baseline.Ungrounded() {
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

// truncateRunes cuts at a rune boundary so a multi-byte character is never split, and marks
// that the passage continues.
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
