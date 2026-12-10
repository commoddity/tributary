// Package report is the research report model and its renderings. Every format
// renders one model, so footnote numbers cannot drift between Markdown, the
// print page and the EPUB.
package report

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/commoddity/tributary/backend/reading"
)

// Source is one footnote's work. It is rendered from the stored evidence row,
// never composed by the model.
type Source struct {
	ChunkID int64
	// DocumentID identifies the work, so a report citation opens the same reader
	// panel a chat citation does. Without it the payload had no document and
	// "Show in context" silently did nothing on every report.
	DocumentID  int64
	Title       string
	Kind        string
	Authors     []string
	SourceName  string
	PublishedAt *time.Time
	SectionPath []string
	DeepLink    string
	SourceLink  string
	Quote       string
	Truncated   bool
	// Locator is carried through so a report's source becomes the same
	// citation payload a chat answer uses.
	Locator reading.Locator
}

// Block is one paragraph of prose plus the numbers it cites.
//
// The markers are already inside Text, placed after the claim they support.
// Footnotes is the paragraph's manifest — the distinct numbers in order — and
// exists so a renderer or an export can answer "which sources does this claim
// rest on" without re-parsing the prose.
type Block struct {
	Text      string
	Footnotes []int
}

// Section is one part of the report.
type Section struct {
	ID      string
	Title   string
	Blocks  []Block
	Partial bool
}

// Contradiction is two claims with a source on each side.
type Contradiction struct {
	ClaimA    string
	EvidenceA int
	ClaimB    string
	EvidenceB int
	Note      string
}

// Report is the renderable form.
type Report struct {
	Question       string
	Method         string
	Summary        string
	Sections       []Section
	Synthesis      []Block
	OpenQuestions  []string
	Contradictions []Contradiction
	Sources        []Source
	Partial        bool
	// Unanswered names the sub-questions the harvest could not fill. A report
	// that silently drops one of six questions reads as a complete answer to a
	// narrower question than the one that was asked.
	Unanswered  []string
	GeneratedAt time.Time
}

// FootnoteOf returns the source for a footnote number, or false.
func (r Report) FootnoteOf(n int) (Source, bool) {
	if n < 1 || n > len(r.Sources) {
		return Source{}, false
	}
	return r.Sources[n-1], true
}

// citedClaim places a footnote marker before the claim's terminal punctuation.
//
// "- It rose. [1] Against: …" reads as a sentence that opens with a number, and it
// leaves ambiguous whether the citation supports the claim or the clause after it.
// The marker belongs inside the sentence it supports, the same shape the prose uses.
func citedClaim(claim string, n int) string {
	claim = strings.TrimSpace(claim)
	trimmed := strings.TrimRight(claim, ".!?")
	if trimmed == "" {
		// Punctuation only, or empty: keeping the marker is still better than dropping
		// the citation, so it goes after whatever text there is.
		trimmed = claim
	}
	return fmt.Sprintf("%s [%d].", trimmed, n)
}

// Markdown renders the report with [^n] markers and one definition each.
func (r Report) Markdown() string {
	var b strings.Builder
	b.WriteString("# ")
	b.WriteString(r.Question)
	b.WriteString("\n\n")
	if r.Partial {
		b.WriteString("> Partial report: the job reached its budget before every section was finished.\n\n")
	}
	if len(r.Unanswered) > 0 {
		b.WriteString("> The corpus did not yield a usable passage for: ")
		b.WriteString(strings.Join(r.Unanswered, "; "))
		b.WriteString(".\n\n")
	}
	if r.Summary != "" {
		b.WriteString(r.Summary)
		b.WriteString("\n\n")
	}
	for _, section := range r.Sections {
		b.WriteString("## ")
		b.WriteString(section.Title)
		b.WriteString("\n\n")
		writeBlocks(&b, section.Blocks)
	}
	if len(r.Synthesis) > 0 {
		b.WriteString("## Synthesis\n\n")
		writeBlocks(&b, r.Synthesis)
	}
	if len(r.Contradictions) > 0 {
		b.WriteString("## Contradictions\n\n")
		for _, c := range r.Contradictions {
			fmt.Fprintf(&b, "- %s Against: %s", citedClaim(c.ClaimA, c.EvidenceA), citedClaim(c.ClaimB, c.EvidenceB))
			if c.Note != "" {
				fmt.Fprintf(&b, " — %s", c.Note)
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	if len(r.OpenQuestions) > 0 {
		b.WriteString("## Open questions\n\n")
		for _, q := range r.OpenQuestions {
			b.WriteString("- ")
			b.WriteString(q)
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	if len(r.Sources) > 0 {
		// A numbered list, not footnote definitions: the markers in the prose are
		// plain [n] after the claim, and a [^n] definition with no [^n] reference
		// is a footnote a Markdown renderer silently drops.
		b.WriteString("## Sources\n\n")
		for i, src := range r.Sources {
			fmt.Fprintf(&b, "%d. %s\n", i+1, src.Definition())
		}
	}
	return b.String()
}

// writeBlocks renders paragraphs whose markers are already in the prose.
//
// It used to append every number in Block.Footnotes after the paragraph, which
// is what put "…in the contemporary sense. [1] [3] [4] [6]" at the end of a
// paragraph making three separate claims: the citations were a pile at the foot
// of the paragraph rather than a pointer from the sentence they support.
func writeBlocks(b *strings.Builder, blocks []Block) {
	for _, block := range blocks {
		b.WriteString(block.Text)
		b.WriteString("\n\n")
	}
}

// Definition is the footnote line: author, title, date, section, link.
func (s Source) Definition() string {
	parts := make([]string, 0, 5)
	if len(s.Authors) > 0 {
		parts = append(parts, strings.Join(s.Authors, ", "))
	}
	if s.Title != "" {
		parts = append(parts, "«"+s.Title+"»")
	}
	if s.PublishedAt != nil {
		parts = append(parts, s.PublishedAt.UTC().Format("2006-01-02"))
	}
	if len(s.SectionPath) > 0 {
		parts = append(parts, strings.Join(s.SectionPath, " › "))
	}
	if s.SourceName != "" {
		parts = append(parts, s.SourceName)
	}
	line := strings.Join(parts, ", ")
	if s.Truncated {
		line += " (section supplied in part)"
	}
	if s.DeepLink != "" {
		line += " — " + s.DeepLink
	}
	if s.Quote != "" {
		line += " — “" + clip(s.Quote, 240) + "”"
	}
	return line
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// SortedNumbers returns footnote numbers in ascending order.
func SortedNumbers(m map[int]bool) []int {
	out := make([]int, 0, len(m))
	for n := range m {
		out = append(out, n)
	}
	sort.Ints(out)
	return out
}
