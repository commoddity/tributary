package corpus

import (
	"context"
	"fmt"
	"strings"

	"github.com/go-pdfkit/document"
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

	parsed := document.Parse(doc)
	sections := sectionsFromRichdoc(parsed)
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

// sectionsFromRichdoc turns headings into section boundaries. Text before the
// first heading becomes an opening section so nothing is lost.
func sectionsFromRichdoc(doc *richdoc.Document) []Section {
	var (
		out     []Section
		path    []string
		title   string
		body    strings.Builder
		paras   []string
		flush   func()
		hasBody bool
	)

	flush = func() {
		text := strings.Join(paras, " ")
		body.Reset()
		if title == "" && text == "" {
			return
		}
		if title == "" {
			title = "Opening"
			path = []string{title}
		}
		if strings.TrimSpace(title) == "" {
			title = "Untitled section"
		}
		title = clampTitle(title)
		path = []string{title}
		out = append(out, Section{Path: append([]string(nil), path...), Title: title, Text: text, Paragraphs: append([]string(nil), paras...)})
		paras = nil
		hasBody = false
	}

	blocks := doc.Blocks
	for _, b := range blocks {
		switch v := b.(type) {
		case richdoc.Heading:
			flush()
			title = strings.Join(strings.Fields(plainTextOf(v)), " ")
			if title == "" {
				title = "Untitled section"
			}
			path = []string{title}
		default:
			text := strings.Join(strings.Fields(plainTextOf(b)), " ")
			if text == "" {
				continue
			}
			paras = append(paras, text)
			if hasBody {
				body.WriteByte(' ')
			}
			body.WriteString(text)
			hasBody = true
		}
	}
	flush()

	kept := out[:0]
	for _, s := range out {
		if s.Text != "" || s.Title != "Opening" {
			kept = append(kept, s)
		}
	}
	return kept
}

// plainTextOf renders any richdoc block as text.
func plainTextOf(b richdoc.Block) string {
	return richdoc.PlainText(&richdoc.Document{Blocks: []richdoc.Block{b}})
}
