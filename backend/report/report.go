// Package report is the research report model and its renderings. Every format
// renders one model, so footnote numbers cannot drift between Markdown, the
// print page and the EPUB.
package report

import (
	"fmt"
	"regexp"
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
	// N is the number the source is printed under. Zero means its position in the
	// list, which is what a single report always uses.
	//
	// A compiled report carries a thread's conversation-wide numbers instead, and
	// those have gaps: renumbering would move every marker in prose already written.
	N int
}

// numberAt is the number the source at index i is printed under.
func (r Report) numberAt(i int) int {
	if src := r.Sources[i]; src.N > 0 {
		return src.N
	}
	return i + 1
}

// Numbers are the source numbers in list order, for a consumer that renders the
// endnotes itself.
func (r Report) Numbers() []int {
	out := make([]int, len(r.Sources))
	for i := range r.Sources {
		out[i] = r.numberAt(i)
	}
	return out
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

// Continuation links a follow-up's report to the one it carries forward.
//
// A thread can hold several reports, and a reader who opens the second one has no way to
// see that it answers a narrower or later question than the first. Naming the parent's
// question and its conclusion is the link; it is composed from what the parent actually
// reported, never written by the model, so the two cannot disagree.
type Continuation struct {
	Question string
	// Summary is the parent's own summary, clipped: it is a signpost, not a repeat.
	Summary string
}

// Preamble is the sentence that marks this report as a continuation, or empty.
//
// One function for every renderer, so the thread, the print page and the EPUB say the
// same thing about what the report extends.
//
// The parent's markers are dropped: they were numbered in the parent's own report, and
// this document's source list does not carry that numbering. A signpost citing a number
// the page does not print is worse than a signpost with no marker at all.
func (r Report) Preamble() string {
	if r.Continues == nil || strings.TrimSpace(r.Continues.Question) == "" {
		return ""
	}
	var b strings.Builder
	b.WriteString("This report continues an earlier one on: ")
	b.WriteString(strings.TrimSpace(r.Continues.Question))
	b.WriteString(". ")
	if summary := stripMarkers(strings.TrimSpace(r.Continues.Summary)); summary != "" {
		b.WriteString("That report concluded: ")
		b.WriteString(clip(summary, 400))
	}
	return strings.TrimSpace(b.String())
}

// continuationMarker matches a citation marker carried over from a parent report.
var continuationMarker = regexp.MustCompile(`\s*\[(\d{1,9})\]`)

// stripMarkers removes citation markers from prose that is quoted out of context.
func stripMarkers(text string) string {
	return strings.TrimSpace(continuationMarker.ReplaceAllString(text, ""))
}

// Heading is what a report is called: a continuation says so in its own title.
//
// The prose preamble alone was not enough: scrolled to the top of a long thread, two
// reports begin with a section heading and look like two answers to the same question.
func (r Report) Heading() string {
	if r.Continues == nil {
		return r.Question
	}
	return "Continuation: " + r.Question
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
	// Continues is set on a report that answers a follow-up, and renders as the
	// preamble linking it to the report it extends.
	Continues *Continuation
	// Unanswered names the sub-questions the harvest could not fill. A report
	// that silently drops one of six questions reads as a complete answer to a
	// narrower question than the one that was asked.
	Unanswered  []string
	GeneratedAt time.Time
}

// FootnoteOf returns the source for a footnote number, or false.
//
// It looks the number up rather than indexing the list: a compiled report carries the
// thread's numbering, which has gaps, so position and number are not the same thing.
func (r Report) FootnoteOf(n int) (Source, bool) {
	if n < 1 {
		return Source{}, false
	}
	for i := range r.Sources {
		if r.numberAt(i) == n {
			return r.Sources[i], true
		}
	}
	return Source{}, false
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

// gapped is true when the source numbers are not 1..N in list order.
//
// A compiled report carries the thread's numbering, which has gaps. A Markdown or HTML
// ordered list renumbers itself from 1, so rendering a gapped list as one silently
// renumbers every source while the markers in the prose keep their old numbers.
func (r Report) gapped() bool {
	for i := range r.Sources {
		if r.numberAt(i) != i+1 {
			return true
		}
	}
	return false
}

// Markdown renders the report with [^n] markers and one definition each.
func (r Report) Markdown() string {
	var b strings.Builder
	b.WriteString("# ")
	b.WriteString(r.Heading())
	b.WriteString("\n\n")
	if preamble := r.Preamble(); preamble != "" {
		// Before the summary, not after: a reader opening a continuation needs to know
		// what it extends before they start reading what it argues.
		b.WriteString("> ")
		b.WriteString(preamble)
		b.WriteString("\n\n")
	}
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
		//
		// A compiled report's numbers are the thread's and have gaps, and a Markdown
		// renderer renumbers an <ol> from 1 — so those are written out instead, which
		// is the only way the list can agree with the markers above it.
		b.WriteString("## Sources\n\n")
		gapped := r.gapped()
		for i, src := range r.Sources {
			if gapped {
				fmt.Fprintf(&b, "**%d.** %s\n\n", r.numberAt(i), src.Definition())
				continue
			}
			fmt.Fprintf(&b, "%d. %s\n", r.numberAt(i), src.Definition())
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
