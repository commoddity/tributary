package report

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

// PrintHTML renders a standalone print page. Every model-produced string is
// escaped, so a passage that contains markup is shown, not parsed.
func (r Report) PrintHTML() string {
	var b strings.Builder
	b.WriteString("<!doctype html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n<title>")
	b.WriteString(html.EscapeString(r.Question))
	b.WriteString("</title>\n<style>")
	b.WriteString(printCSS)
	b.WriteString("</style>\n</head>\n<body>\n<main>\n<h1>")
	b.WriteString(html.EscapeString(r.Heading()))
	b.WriteString("</h1>\n")
	if preamble := r.Preamble(); preamble != "" {
		// Before the summary: a reader opening a continuation needs to know what it
		// extends before reading what it argues.
		fmt.Fprintf(&b, "<p class=\"continues\">%s</p>\n", html.EscapeString(preamble))
	}
	if r.Partial {
		b.WriteString("<p class=\"partial\">Partial report: the job reached its budget before every section was finished.</p>\n")
	}
	if len(r.Unanswered) > 0 {
		fmt.Fprintf(&b, "<p class=\"partial\">The corpus did not yield a usable passage for: %s.</p>\n",
			html.EscapeString(strings.Join(r.Unanswered, "; ")))
	}
	if r.Summary != "" {
		fmt.Fprintf(&b, "<p class=\"summary\">%s</p>\n", html.EscapeString(r.Summary))
	}
	for _, section := range r.Sections {
		fmt.Fprintf(&b, "<section>\n<h2>%s</h2>\n", html.EscapeString(section.Title))
		writeHTMLBlocks(&b, section.Blocks)
		b.WriteString("</section>\n")
	}
	if len(r.Synthesis) > 0 {
		b.WriteString("<section>\n<h2>Synthesis</h2>\n")
		writeHTMLBlocks(&b, r.Synthesis)
		b.WriteString("</section>\n")
	}
	if len(r.Contradictions) > 0 {
		b.WriteString("<section>\n<h2>Contradictions</h2>\n<ul>\n")
		for _, c := range r.Contradictions {
			// The marker goes inside the sentence, before the full stop: the same shape
			// the prose uses, and unambiguous about which claim it supports.
			fmt.Fprintf(&b, "<li>%s Against: %s", citedHTMLClaim(c.ClaimA, c.EvidenceA), citedHTMLClaim(c.ClaimB, c.EvidenceB))
			if c.Note != "" {
				fmt.Fprintf(&b, " — %s", html.EscapeString(c.Note))
			}
			b.WriteString("</li>\n")
		}
		b.WriteString("</ul>\n</section>\n")
	}
	if len(r.OpenQuestions) > 0 {
		b.WriteString("<section>\n<h2>Open questions</h2>\n<ul>\n")
		for _, q := range r.OpenQuestions {
			fmt.Fprintf(&b, "<li>%s</li>\n", html.EscapeString(q))
		}
		b.WriteString("</ul>\n</section>\n")
	}
	if len(r.Sources) > 0 {
		// Each number is written out when the numbering has gaps, which a compiled
		// report's does: an <ol> counts from 1 and would disagree with the prose above it.
		tag, attr := "ol", ""
		gapped := r.gapped()
		if gapped {
			tag, attr = "ul", ` class="numbered"`
		}
		fmt.Fprintf(&b, "<section class=\"endnotes\">\n<h2>Sources</h2>\n<%s%s>\n", tag, attr)
		for i, src := range r.Sources {
			n := r.numberAt(i)
			if gapped {
				fmt.Fprintf(&b, "<li id=\"footnote-%d\"><span class=\"num\">[%d]</span> %s", n, n, html.EscapeString(src.Definition()))
			} else {
				fmt.Fprintf(&b, "<li id=\"footnote-%d\">%s", n, html.EscapeString(src.Definition()))
			}
			if src.DeepLink != "" {
				fmt.Fprintf(&b, ` <a href="%s">Read</a>`, html.EscapeString(src.DeepLink))
			}
			b.WriteString("</li>\n")
		}
		fmt.Fprintf(&b, "</%s>\n</section>\n", tag)
	}
	b.WriteString("</main>\n</body>\n</html>\n")
	return b.String()
}

const printCSS = `
:root { color-scheme: light; }
body { font-family: Georgia, "Times New Roman", serif; line-height: 1.5; margin: 0; color: #111; }
main { max-width: 42rem; margin: 0 auto; padding: 2rem 1.25rem 4rem; }
h1 { font-size: 1.6rem; line-height: 1.25; margin: 0 0 1rem; }
h2 { font-size: 1.15rem; margin: 1.75rem 0 0.5rem; }
p { margin: 0 0 0.9rem; }
a { color: inherit; }
.mark { vertical-align: super; font-size: 0.7em; text-decoration: none; }
.partial { border: 1px solid #b00; color: #b00; padding: 0.5rem 0.75rem; }
.continues { border-left: 2px solid #999; padding-left: 0.75rem; font-style: italic; }
.endnotes ol, .endnotes ul { padding-left: 1.25rem; font-size: 0.9rem; }
.endnotes ul.numbered { list-style: none; padding-left: 0; }
.endnotes .num { font-weight: 600; }
.endnotes li { margin-bottom: 0.75rem; }
@media print {
  main { max-width: none; padding: 0; }
  a { text-decoration: none; }
  .partial { border-color: #000; color: #000; }
}
`

// writeHTMLBlocks renders paragraphs whose markers are already in the prose.
//
// The markers are [n] in the block text, so they are converted to the page's own
// endnote anchors in place. Nothing is appended: the citations sit after the
// claim they support, which is where the writer put them.
func writeHTMLBlocks(b *strings.Builder, blocks []Block) {
	for _, block := range blocks {
		b.WriteString("<p>")
		b.WriteString(markersToAnchors(html.EscapeString(block.Text)))
		b.WriteString("</p>\n")
	}
}

// inlineMarker matches a rendered citation marker in prose.
var inlineMarker = regexp.MustCompile(`\[(\d{1,9})\]`)

// markersToAnchors turns each [n] in already-escaped prose into its endnote
// anchor. It runs on escaped text, so the only brackets it can see are the
// citation markers the writer produced.
//
// The space before the marker is part of the replacement, not of `marker`, so a
// marker written flush against a word ("relation[1]") does not gain a stray gap
// and an anchor inside a list item does not double it.
func markersToAnchors(text string) string {
	return inlineMarker.ReplaceAllStringFunc(text, func(match string) string {
		n, err := strconv.Atoi(match[1 : len(match)-1])
		if err != nil || n <= 0 {
			return match
		}
		return marker(n)
	})
}

// marker renders one endnote anchor. It carries no surrounding space: the
// paragraph's own text supplies whatever gap the writer wrote.
func marker(n int) string {
	return fmt.Sprintf(`<a class="mark" href="#footnote-%d">[%d]</a>`, n, n)
}

// citedHTMLClaim places the footnote anchor before the claim's terminal punctuation,
// matching the Markdown renderer and the prose.
func citedHTMLClaim(claim string, n int) string {
	claim = strings.TrimSpace(claim)
	trimmed := strings.TrimRight(claim, ".!?")
	if trimmed == "" {
		// Punctuation only, or empty: keeping the marker is still better than dropping
		// the citation, so it goes after whatever text there is.
		trimmed = claim
	}
	return fmt.Sprintf("%s %s.", html.EscapeString(trimmed), marker(n))
}
