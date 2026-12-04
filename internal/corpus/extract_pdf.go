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
//
// The structure is an inference: the package decides a heading from text set
// larger than the body size and a paragraph break from a vertical gap. Chapter
// titles come out right; a heading level may be a step off, which is why
// callers assert titles and order, never levels.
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

// sectionsFromRichdoc turns headings into section boundaries. Text before the
// first heading becomes an opening section so nothing is lost.
func sectionsFromRichdoc(doc *richdoc.Document) []Section {
	var (
		out     []Section
		path    []string
		title   string
		body    strings.Builder
		flush   func()
		hasBody bool
	)

	flush = func() {
		text := strings.Join(strings.Fields(body.String()), " ")
		body.Reset()
		if title == "" && text == "" {
			return
		}
		if title == "" {
			title = "Opening"
			path = []string{title}
		}
		out = append(out, Section{Path: append([]string(nil), path...), Title: title, Text: text})
		hasBody = false
	}

	blocks := doc.Blocks
	for _, b := range blocks {
		// Concrete block types are VALUES, not pointers; a pointer case here
		// would silently match nothing.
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
			if hasBody {
				body.WriteByte(' ')
			}
			body.WriteString(text)
			hasBody = true
		}
	}
	flush()

	// Drop sections whose body is empty, but keep a titled chapter so its
	// heading survives.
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
