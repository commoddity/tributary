package corpus

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/go-pdfkit/reader"
	"github.com/go-richdoc/richdoc"
)

// extractPDF reads a PDF back as a document and maps its blocks to sections.
func extractPDF(ctx context.Context, item Item, ref string, opts Options) (Body, error) {
	raw, err := readRef(ctx, item, ref, opts)
	if err != nil {
		return Body{}, err
	}
	if err := ctx.Err(); err != nil {
		return Body{}, err
	}

	doc, err := reader.Open(raw)
	if err != nil {
		return Body{}, fmt.Errorf("open pdf %s: %w", display(ref), err)
	}

	pages := pdfPages(doc)
	cleaned := cleanPDFPages(pages)
	sections := sectionsFromRichdoc(cleaned)
	sections = dropPDFApparatus(sections)
	sections = dropDebrisSections(sections)
	if len(sections) == 0 {
		return Body{}, &ScannedPDFError{Item: display(ref)}
	}
	return Body{Sections: sections}, nil
}

// maxSectionTitleRunes is the contract's section title limit.
const maxSectionTitleRunes = 256

// clampTitle shortens a heading to the contract limit at a word boundary, so a
// collapsed table of contents becomes a readable title rather than a rejected
// document.
func clampTitle(s string) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) <= maxSectionTitleRunes {
		return s
	}
	cut := string(r[:maxSectionTitleRunes])
	if i := strings.LastIndex(cut, " "); i > 0 {
		cut = cut[:i]
	}
	return strings.TrimSpace(cut) + "…"
}

// pdfHeadingIsProse reports a heading block that is actually body prose.
//
// A PDF frequently marks a wrapped body line as a low heading level when a
// font change or bold word starts a paragraph. The line then ends mid-sentence
// (lowercase start, trailing comma/colon/dash/hyphen, or a following body
// paragraph that starts lowercase), or it is simply too long to be a title.
// It can also read as the continuation of the previous body line, which is
// the common case when a wrapped line contains a period but no space after it
// (an abbreviation or sentence boundary inside a line), so the next line begins
// lowercase and the whole line is styled as a heading. Keeping those as
// headings splits a single paragraph into dozens of tiny chapters, so they are
// treated as a paragraph instead.
func pdfHeadingIsProse(text string, level int, prev, next string) bool {
	if isPDFContentsHeading(text) {
		return false
	}
	r := []rune(text)
	if len(r) > 160 {
		return true
	}
	if level < 4 {
		return false
	}
	if len(r) > 60 && strings.ContainsAny(text, ".!?") {
		return true
	}
	last := r[len(r)-1]
	if last == '-' || last == ',' || last == ';' || last == ':' || last == '—' || last == '–' {
		return true
	}
	if startsLowercase(text) || startsLowercase(next) {
		return true
	}
	if prev != "" && !pdfEndsSentence(prev) && len([]rune(prev)) > 40 {
		return true
	}
	if isWrappedTail(text) {
		return true
	}
	return false
}

// isWrappedTail reports a heading that reads as a sentence fragment cut at a
// line break: its last word is a preposition, article or conjunction.
func pdfNumberedHeading(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	if strings.HasPrefix(lower, "chapter") || strings.HasPrefix(lower, "part") ||
		strings.HasPrefix(lower, "book") {
		return true
	}
	i := 0
	for i < len(lower) && lower[i] >= '0' && lower[i] <= '9' {
		i++
	}
	if i == 0 || i >= len(lower) {
		return false
	}
	return lower[i] == '.' && i+1 < len(lower) && lower[i+1] == ' '
}

func isWrappedTail(text string) bool {
	fields := strings.Fields(strings.ToLower(text))
	if len(fields) == 0 {
		return false
	}
	switch strings.Trim(fields[len(fields)-1], `.,;:"'“”‘’()[]`) {
	case "the", "a", "an", "of", "to", "in", "on", "at", "by", "for", "with",
		"from", "and", "or", "but", "as", "that", "which", "who", "whom",
		"whose", "where", "when", "into", "onto", "upon", "than", "between",
		"among", "through", "under", "over", "against", "within", "without",
		"their", "its", "his", "her", "our", "your", "this", "these", "those":
		return true
	}
	return false
}

func pdfEndsSentence(s string) bool {
	r := []rune(strings.TrimSpace(s))
	for i := len(r) - 1; i >= 0; i-- {
		c := r[i]
		if unicode.IsSpace(c) {
			continue
		}
		switch c {
		case '.', '!', '?', '"', '”', '’', ')':
			return true
		}
		return false
	}
	return false
}

func startsLowercase(s string) bool {
	for _, r := range strings.TrimSpace(s) {
		if unicode.IsLetter(r) {
			return unicode.IsLower(r)
		}
		if unicode.IsDigit(r) {
			return false
		}
		if !strings.ContainsRune(`"'“”‘’([{—–-*•·`, r) && !unicode.IsSpace(r) {
			return false
		}
	}
	return false
}

type headingChoice struct {
	text  string
	level int
}

func (h *headingChoice) offer(text string, level int) {
	if text == "" {
		return
	}
	if h.text == "" || level < h.level || (level == h.level && len([]rune(text)) > len([]rune(h.text))) {
		h.text = text
		h.level = level
	}
}

func (h *headingChoice) reset() {
	h.text = ""
	h.level = 0
}

func sectionsFromRichdoc(doc *richdoc.Document) []Section {
	var (
		out     []Section
		title   headingChoice
		started bool
		paras   []string
	)
	flush := func() {
		text := strings.Join(paras, " ")
		if !started && text == "" {
			return
		}
		t := title.text
		if t == "" {
			t = "Opening"
		}
		t = clampTitle(t)
		out = append(out, Section{
			Path:       []string{t},
			Title:      t,
			Text:       text,
			Paragraphs: append([]string(nil), paras...),
		})
		title.reset()
		started = false
		paras = nil
	}

	skipNext := false
	for i, b := range doc.Blocks {
		if skipNext {
			skipNext = false
			continue
		}
		switch v := b.(type) {
		case richdoc.Heading:
			h := strings.Join(strings.Fields(plainTextOf(v)), " ")
			if h == "" {
				continue
			}
			nextForCheck := nextBlockText(doc.Blocks, i)
			mergedNumeral := false
			if isBareNumeralHeading(h) && i+1 < len(doc.Blocks) {
				switch nextB := doc.Blocks[i+1].(type) {
				case richdoc.Heading:
					nt := strings.Join(strings.Fields(plainTextOf(nextB)), " ")
					if nt != "" && !pdfHeadingIsProse(nt, nextB.Level, prevBlockText(doc.Blocks, i), nextBlockText(doc.Blocks, i+1)) {
						h = mergeNumeralHeading(h, nt)
						skipNext = true
						mergedNumeral = true
						nextForCheck = nextBlockText(doc.Blocks, i+2)
					}
				case richdoc.Paragraph:
					nt := strings.Join(strings.Fields(plainTextOf(nextB)), " ")
					if looksLikeSmallCapsTitle(nt) {
						h = mergeNumeralHeading(h, nt)
						skipNext = true
						mergedNumeral = true
						nextForCheck = nextBlockText(doc.Blocks, i+2)
					}
				}
			}
			if mergedNumeral {
				if len(paras) > 0 {
					flush()
				}
				title.offer(h, v.Level)
				started = true
				continue
			}
			if pdfHeadingIsProse(h, v.Level, prevBlockText(doc.Blocks, i), nextForCheck) {
				started = true
				paras = append(paras, h)
				continue
			}
			if len(paras) > 0 {
				flush()
			}
			if title.text != "" && len(paras) == 0 && v.Level <= title.level {
				l := strings.ToLower(title.text)
				numbered := pdfNumberedHeading(title.text)
				compatible := !numbered || v.Level >= title.level
				if compatible &&
					!strings.Contains(l, strings.ToLower(h)) &&
					!strings.Contains(strings.ToLower(h), l) &&
					(numbered || len([]rune(title.text)) < len([]rune(h))) {
					joined := title.text + " " + h
					if len([]rune(joined)) <= maxSectionTitleRunes {
						title.text = joined
						started = true
						continue
					}
				}
			}
			title.offer(h, v.Level)
			started = true
		default:
			text := strings.Join(strings.Fields(plainTextOf(b)), " ")
			if text == "" {
				continue
			}
			started = true
			paras = append(paras, text)
		}
	}
	flush()

	kept := make([]Section, 0, len(out))
	for i, s := range out {
		if s.Text == "" {
			if i+1 < len(out) {
				next := out[i+1]
				lead := strings.TrimSpace(s.Title)
				if lead != "" && !strings.EqualFold(lead, next.Title) {
					next.Text = strings.TrimSpace(lead + " " + next.Text)
					next.Paragraphs = append([]string{lead}, next.Paragraphs...)
				}
				out[i+1] = next
			}
			continue
		}
		kept = append(kept, s)
	}
	return kept
}

func plainTextOf(b richdoc.Block) string {
	return richdoc.PlainText(&richdoc.Document{Blocks: []richdoc.Block{b}})
}

var bareNumeral = regexp.MustCompile(`^[0-9]{1,3}\.?$`)

func isBareNumeralHeading(text string) bool {
	t := strings.TrimSpace(text)
	return bareNumeral.MatchString(t)
}

func mergeNumeralHeading(numeral, title string) string {
	numeral = strings.TrimRight(strings.TrimSpace(numeral), ".")
	return numeral + ". " + strings.TrimSpace(title)
}

func looksLikeSmallCapsTitle(text string) bool {
	t := strings.TrimSpace(text)
	if t == "" {
		return false
	}
	r := []rune(t)
	if len(r) > 120 {
		return false
	}
	last := r[len(r)-1]
	switch last {
	case '.', ',', ';', ':', '-', '—', '–':
		return false
	}
	return !isWrappedTail(t)
}

func nextBlockText(blocks []richdoc.Block, i int) string {
	if i+1 >= len(blocks) {
		return ""
	}
	if _, ok := blocks[i+1].(richdoc.Heading); ok {
		return ""
	}
	return strings.Join(strings.Fields(plainTextOf(blocks[i+1])), " ")
}

func prevBlockText(blocks []richdoc.Block, i int) string {
	if i <= 0 {
		return ""
	}
	if _, ok := blocks[i-1].(richdoc.Heading); ok {
		return ""
	}
	return strings.Join(strings.Fields(plainTextOf(blocks[i-1])), " ")
}
