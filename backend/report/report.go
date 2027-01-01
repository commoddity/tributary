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
	Locator           reading.Locator
	ReproducedWork    string
	ReproducedAuthors []string
	Claim             string
	N                 int
}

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
type Block struct {
	Text      string
	Footnotes []int
}

// GlossaryEntry is one plain definition for an unfamiliar term.
type GlossaryEntry struct {
	Term       string `json:"term"`
	Definition string `json:"definition"`
}

// Section is one part of the report.
type Section struct {
	ID      string
	Title   string
	Kind    string
	Lens    string
	Blocks  []Block
	Partial bool
	// Level is the heading depth a combined document gives a section: 0 in a
	// single report, 1 for a turn's chapter and 2 for the sections under it.
	Level int
}

// Contradiction is two claims, each with the sources on its side. A claim can
// rest on more than one passage: EvidenceA/EvidenceB are the primary numbers and
// ExtraA/ExtraB carry any further passages cited for the same side.
const (
	RelationConfirmed  = "confirmed"
	RelationRefuted    = "refuted"
	RelationNotReached = "not_reached"
)

// RelationDisposition is one plan relation as the report tested it against the
// evidence: the predicate, the plan's claim, the outcome and the footnote
// numbers that carry it.
type RelationDisposition struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Predicate string `json:"predicate"`
	Why       string `json:"why,omitempty"`
	Status    string `json:"status"`
	Evidence  []int  `json:"evidence,omitempty"`
	Note      string `json:"note,omitempty"`
	// Synthesised marks a disposition the pipeline filled in because the writer
	// never answered the relation. It is not the writer saying the evidence falls
	// short, so the review's gap check must still report it.
	Synthesised bool `json:"synthesised,omitempty"`
}

// Label returns the reader-facing wording for the disposition's status.
func (d RelationDisposition) Label() string {
	if label, ok := relationStatusLabel[d.Status]; ok {
		return label
	}
	return d.Status
}

var relationStatusLabel = map[string]string{
	RelationConfirmed:  "confirmed",
	RelationRefuted:    "refuted",
	RelationNotReached: "not reached",
}

type Contradiction struct {
	ClaimA    string
	EvidenceA int
	ClaimB    string
	EvidenceB int
	ExtraA    []int
	ExtraB    []int
	Note      string
}

func sideNumbers(primary int, extra []int) []int {
	out := make([]int, 0, 1+len(extra))
	add := func(n int) {
		if n <= 0 {
			return
		}
		for _, seen := range out {
			if seen == n {
				return
			}
		}
		out = append(out, n)
	}
	add(primary)
	for _, n := range extra {
		add(n)
	}
	return out
}

// EvidenceNumbersA lists every source number on the A side.
func (c Contradiction) EvidenceNumbersA() []int { return sideNumbers(c.EvidenceA, c.ExtraA) }

// EvidenceNumbersB lists every source number on the B side.
func (c Contradiction) EvidenceNumbersB() []int { return sideNumbers(c.EvidenceB, c.ExtraB) }

func evidenceMarkers(numbers []int, open, close string) string {
	var b strings.Builder
	for _, n := range numbers {
		fmt.Fprintf(&b, "%s%d%s", open, n, close)
	}
	return b.String()
}

// citedClaim places a footnote marker before the claim's terminal punctuation.
func citedClaim(claim string, numbers []int) string {
	claim = strings.TrimSpace(claim)
	trimmed := strings.TrimRight(claim, ".!?")
	if trimmed == "" {
		trimmed = claim
	}
	if continuationMarker.MatchString(trimmed) {
		return trimmed + "."
	}
	return fmt.Sprintf("%s %s.", trimmed, evidenceMarkers(numbers, "[", "]"))
}

// Continuation links a follow-up's report to the one it carries forward.
type Continuation struct {
	Question string
	// Summary is the parent's own summary, clipped: it is a signpost, not a repeat.
	Summary string
}

// Preamble is the continuation list that marks this report as a follow-up,
// followed by the scope line, or empty when it has neither.
func (r Report) Preamble() string {
	var parts []string
	if r.Continues != nil && strings.TrimSpace(r.Continues.Question) != "" {
		var b strings.Builder
		b.WriteString("This report continues an earlier one.")
		fmt.Fprintf(&b, "\n- Original question: %s", strings.TrimSpace(r.Continues.Question))
		for _, item := range followUpAims(r.Question) {
			fmt.Fprintf(&b, "\n- %s", item)
		}
		if summary := stripMarkers(strings.TrimSpace(r.Continues.Summary)); summary != "" {
			fmt.Fprintf(&b, "\n- That report concluded: %s", clip(summary, 400))
		}
		parts = append(parts, b.String())
	}
	if line := r.ScopeLine(); line != "" {
		parts = append(parts, line)
	}
	return strings.Join(parts, "\n")
}

func followUpAims(question string) []string {
	var items []string
	var plain []string
	for _, raw := range strings.Split(strings.ReplaceAll(question, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || line == "Resolve these disagreements from the earlier report:" || line == "Please address these open questions:" {
			continue
		}
		if strings.HasPrefix(line, "- ") {
			items = append(items, strings.TrimSpace(strings.TrimPrefix(line, "- ")))
			continue
		}
		plain = append(plain, line)
	}
	if len(items) > 0 {
		return items
	}
	return plain
}

// continuationMarker matches a citation marker carried over from a parent report.
var continuationMarker = regexp.MustCompile(`\s*\[(\d{1,9})\]`)

// stripMarkers removes citation markers from prose that is quoted out of context.
func stripMarkers(text string) string {
	return strings.TrimSpace(continuationMarker.ReplaceAllString(text, ""))
}

// Heading is what a report is called: a continuation says so in its own title.
func (r Report) Heading() string {
	if r.Continues == nil {
		return r.Question
	}
	return "Continued: " + r.Question
}

// Report is the renderable form.
type Report struct {
	Question             string
	Method               string
	Summary              string
	Sections             []Section
	Synthesis            []Block
	Glossary             []GlossaryEntry
	OpenQuestions        []string
	Contradictions       []Contradiction
	RelationDispositions []RelationDisposition
	RelationsOmitted     int
	Sources              []Source
	Partial              bool
	// Continues is set on a report that answers a follow-up, and renders as the
	// preamble linking it to the report it extends.
	Continues *Continuation
	// Unanswered names the sub-questions the harvest could not fill. A report
	// that silently drops one of six questions reads as a complete answer to a
	// narrower question than the one that was asked.
	Unanswered             []string
	SearchTrail            []SearchTrailEntry
	OpenQuestionsEdited    map[string]string
	OpenQuestionsDismissed []string
	GeneratedAt            time.Time
	Scope                  *Scope
}

// SearchTrailEntry is one query a simple-retrieval answer ran and what it returned.
type SearchTrailEntry struct {
	Query  string `json:"query"`
	Hits   int    `json:"hits"`
	Kept   int    `json:"kept"`
	Source string `json:"source"`
}

// Scope is a report's statement of what was asked for, not what was measured.
// The method comes first because it is the strongest fact about the request.
type Scope struct {
	Method       string
	Works        []string
	Kinds        []string
	NewsExcluded bool
	NewsOnly     bool
	After        *time.Time
	Before       *time.Time
}

// ScopeLine is the one-sentence provenance line, or empty when the report carries
// no scope. It states intent, never a dropped-document count: a count invites
// reading coverage into a filter, and an unmarked library would make it read as
// a no-op.
func (r Report) ScopeLine() string {
	if r.Scope == nil {
		return ""
	}
	var b strings.Builder
	scope := r.Scope
	switch {
	case scope.Method == "compare-sources" && len(scope.Works) >= 2:
		b.WriteString("Compared ")
		b.WriteString(joinAnd(scope.Works))
	case scope.Method == "build-a-timeline":
		b.WriteString("Ordered by the periods the sources state")
	default:
		b.WriteString("Surveyed the range of positions the corpus holds")
	}
	var rests []string
	if len(scope.Kinds) > 0 {
		rests = append(rests, strings.Join(scope.Kinds, " and ")+" only")
	}
	if scope.NewsExcluded {
		rests = append(rests, "news outlets excluded")
	}
	if scope.NewsOnly {
		rests = append(rests, "news outlets only")
	}
	if scope.After != nil || scope.Before != nil {
		bounds := ""
		if scope.After != nil {
			bounds = scope.After.UTC().Format("2006")
		}
		if scope.Before != nil {
			if bounds != "" {
				bounds += "–"
			}
			bounds += scope.Before.UTC().Format("2006")
		}
		rests = append(rests, bounds)
	}
	if len(rests) > 0 {
		b.WriteString("; ")
		b.WriteString(strings.Join(rests, "; "))
	}
	if clause := r.scopeWeightClause(); clause != "" {
		b.WriteString("; ")
		b.WriteString(clause)
	}
	b.WriteString(".")
	return b.String()
}

// skewFactor is how many times heavier one side must be before the report says so: ten is an order of magnitude.
const skewFactor = 10

func (r Report) scopeWeightClause() string {
	if r.Scope == nil || r.Scope.Method != "compare-sources" || len(r.Scope.Works) < 2 {
		return ""
	}
	counts := make(map[string]int, len(r.Scope.Works))
	for _, section := range r.Sections {
		if section.Kind != "work" {
			continue
		}
		for _, block := range section.Blocks {
			counts[section.ID] += len(block.Footnotes)
		}
	}
	lightest, heaviest := "", 0
	for work, n := range counts {
		if lightest == "" || n < counts[lightest] {
			lightest = work
		}
		if n > heaviest {
			heaviest = n
		}
	}
	if lightest == "" || counts[lightest] == 0 || heaviest < skewFactor*counts[lightest] {
		return ""
	}
	return "one side rests on a short piece beside a full-length one, so the lighter column carries less of that work"
}

func joinAnd(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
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
		b.WriteString("> ")
		b.WriteString(strings.ReplaceAll(preamble, "\n", "\n> "))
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
		b.WriteString(headingMarkers(section.Level))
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
			fmt.Fprintf(&b, "- %s Against: %s", citedClaim(c.ClaimA, c.EvidenceNumbersA()), citedClaim(c.ClaimB, c.EvidenceNumbersB()))
			if c.Note != "" {
				fmt.Fprintf(&b, " — %s", c.Note)
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	if len(r.RelationDispositions) > 0 {
		b.WriteString("## Plan relations\n\n")
		for _, d := range r.RelationDispositions {
			fmt.Fprintf(&b, "- **%s %s %s** — %s", d.From, d.Predicate, d.To, d.Label())
			if marks := evidenceMarkers(d.Evidence, "[", "]"); marks != "" {
				b.WriteString(" " + marks)
			}
			if d.Note != "" {
				b.WriteString(" — " + d.Note)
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
	if len(r.Glossary) > 0 {
		b.WriteString("## Glossary\n\n")
		for _, entry := range r.Glossary {
			fmt.Fprintf(&b, "- **%s**: %s\n", entry.Term, entry.Definition)
		}
		b.WriteString("\n")
	}
	if len(r.Sources) > 0 {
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

func headingMarkers(level int) string {
	switch level {
	case 1:
		return "## "
	case 2:
		return "### "
	default:
		return "## "
	}
}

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
	if s.ReproducedWork != "" {
		line += " (reproducing " + s.ReproducedWork
		if len(s.ReproducedAuthors) > 0 {
			line += ", " + strings.Join(s.ReproducedAuthors, ", ")
		}
		line += ")"
	}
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
