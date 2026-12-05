package reading

import (
	"fmt"
	"time"

	"github.com/commoddity/tributary/internal/chunk"
	"github.com/commoddity/tributary/internal/contract"
)

// Budget is one answer's total reading allowance in tokens.
//
// A per-passage cap makes spend grow with the number of passages: twelve
// passages at a 4,000-token cap can cost 48,000 tokens of prompt, and raising
// the cap to stop clipping a chapter multiplies that by the same factor. A budget
// inverts the relation. Spend is bounded by construction, and the number of
// passages falls out of how much each one costs, so a corpus of short sections
// costs less than one of long ones instead of more.
type Budget struct {
	// Tokens is the total allowance for all passages in one answer. Zero means
	// unlimited, which only tests want.
	Tokens int
	// MinPassages is the floor: the first N passages are included even when the
	// budget is spent, because an answer with no context is worse than an
	// overspent one. Zero is treated as DefaultMinPassages.
	MinPassages int
}

// DefaultMinPassages is the floor when a Budget states none.
//
// Three is the smallest number that lets an answer show a relation rather than
// restate one passage: a claim, its qualification, and a second text that
// disagrees or extends it.
const DefaultMinPassages = 3

// Allowance is what one caller may spend.
func (b Budget) Allowance() int {
	if b.Tokens <= 0 {
		return 0
	}
	return b.Tokens
}

// Floor is the number of passages included regardless of spend.
func (b Budget) Floor() int {
	if b.MinPassages <= 0 {
		return DefaultMinPassages
	}
	return b.MinPassages
}

// Used is running spend against a budget.
type Used struct {
	Budget  Budget
	Tokens  int
	Count   int
	omitted int
}

// Take reports whether a passage of n tokens fits, and records it if so.
//
// The first Floor() passages are always taken. After that a passage is taken
// only when it fits the remaining allowance, so the order callers pass passages
// in is the order that decides what a reader sees: rank order, not length order.
// A passage that does not fit is counted as omitted rather than ending the loop,
// because a shorter passage further down the ranking may still fit and is worth
// more than nothing.
func (u *Used) Take(n int) bool {
	if u.Count < u.Budget.Floor() {
		u.Tokens += n
		u.Count++
		return true
	}
	if allowance := u.Budget.Allowance(); allowance > 0 && u.Tokens+n > allowance {
		u.omitted++
		return false
	}
	u.Tokens += n
	u.Count++
	return true
}

// Omitted is how many passages were considered and left out.
func (u *Used) Omitted() int { return u.omitted }

// Full reports whether the allowance is spent.
func (u *Used) Full() bool {
	allowance := u.Budget.Allowance()
	return allowance > 0 && u.Tokens >= allowance
}

// SelectWhole returns a unit's text as a single passage when it fits the
// remaining budget, and a paragraph window when the section alone exceeds the
// whole allowance.
//
// This is the "whole sections in rank order" rule. Truncation survives only for
// a section that cannot fit any budget at all — the corpus holds book sections of
// 200,000 tokens — and only then is a window returned, marked truncated.
func SelectWhole(doc contract.Document, ch chunk.Chunk, pad time.Duration, chapter *Chapter, remaining int) (string, Span, bool, error) {
	if remaining > 0 {
		whole, span, err := selectComplete(doc, ch, pad, chapter)
		if err != nil {
			return "", Span{}, false, err
		}
		n, err := countTokens(whole)
		if err != nil {
			return "", Span{}, false, err
		}
		if n <= remaining {
			return whole, span, false, nil
		}
	}
	return Select(doc, ch, pad, chapter)
}

// selectComplete returns the entire parent unit for a chunk: the whole article,
// the whole book section, or the transcript window with its pad.
//
// It never clips, so its caller must decide whether the result is affordable.
func selectComplete(doc contract.Document, ch chunk.Chunk, pad time.Duration, chapter *Chapter) (string, Span, error) {
	if doc.Sections != nil && doc.Segments != nil {
		return "", Span{}, fmt.Errorf("reading: document has both sections and segments")
	}
	if doc.Segments != nil {
		text, span, _, err := selectTranscript(doc, ch, pad, chapter)
		return text, span, err
	}
	if doc.Sections == nil {
		return "", Span{}, fmt.Errorf("reading: chunk locator incomplete")
	}
	if doc.Kind == contract.KindArticle {
		parts := make([]string, len(doc.Sections))
		nonEmpty := 0
		var only []string
		for i, sec := range doc.Sections {
			parts[i] = sec.Text
			if sec.Text == "" {
				continue
			}
			nonEmpty++
			only = sec.Path
		}
		whole := joinSections(parts)
		var path []string
		if nonEmpty == 1 {
			path = copyPath(only)
		}
		first := doc.Sections[0]
		last := doc.Sections[len(doc.Sections)-1]
		return whole, charSpan(path, first.StartChar, last.EndChar), nil
	}
	sec, err := sectionAt(doc, ch)
	if err != nil {
		return "", Span{}, err
	}
	return sec.Text, charSpan(copyPath(sec.Path), sec.StartChar, sec.EndChar), nil
}

// SectionTokens reports the size of the section holding a chunk.
//
// Callers use it to decide whether a passage can be afforded before paying to
// load it, which is why it reads the stored token counts rather than re-counting
// the text.
func SectionTokens(total int) int {
	if total < 0 {
		return 0
	}
	return total
}

func joinSections(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += "\n\n"
		}
		out += p
	}
	return out
}
