package reading

import (
	"fmt"
	"time"

	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/contract"
)

// Budget is one answer's total reading allowance in tokens.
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
