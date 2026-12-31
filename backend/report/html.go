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
	b.WriteString(sheetCSS())
	b.WriteString("</style>\n</head>\n<body>\n")
	b.WriteString(paginateInBrowserScript)
	b.WriteString("<main>\n")
	b.WriteString(r.buildFrontMatter().html())
	if preamble := r.Preamble(); preamble != "" {
		b.WriteString(preambleHTML(preamble))
	}
	if r.Partial {
		b.WriteString("<p class=\"partial\">Partial report: the job reached its budget before every section was finished.</p>\n")
	}
	if len(r.Unanswered) > 0 {
		fmt.Fprintf(&b, "<p class=\"partial\">The corpus did not yield a usable passage for: %s.</p>\n",
			html.EscapeString(strings.Join(r.Unanswered, "; ")))
	}
	for _, section := range r.Sections {
		id := ""
		if section.Level <= 1 {
			id = fmt.Sprintf(" id=\"%s\"", html.EscapeString(sectionAnchor(section.Title)))
		}
		fmt.Fprintf(&b, "<section%s>\n<%s>%s</%s>\n", id, headingTag(section.Level), html.EscapeString(section.Title), headingTag(section.Level))
		writeHTMLBlocks(&b, section.Blocks)
		b.WriteString("</section>\n")
	}
	if len(r.Synthesis) > 0 {
		b.WriteString("<section id=\"synthesis\">\n<h2>Synthesis</h2>\n")
		writeHTMLBlocks(&b, r.Synthesis)
		b.WriteString("</section>\n")
	}
	if len(r.Contradictions) > 0 {
		b.WriteString("<section id=\"contradictions\">\n<h2>Where the sources disagree</h2>\n<ul>\n")
		for _, c := range r.Contradictions {
			fmt.Fprintf(&b, "<li>%s Against: %s", citedHTMLClaim(c.ClaimA, c.EvidenceNumbersA()), citedHTMLClaim(c.ClaimB, c.EvidenceNumbersB()))
			if c.Note != "" {
				fmt.Fprintf(&b, " — %s", html.EscapeString(c.Note))
			}
			b.WriteString("</li>\n")
		}
		b.WriteString("</ul>\n</section>\n")
	}
	if len(r.RelationDispositions) > 0 {
		b.WriteString("<section id=\"plan-relations\">\n<h2>Plan relations</h2>\n<ul>\n")
		for _, d := range r.RelationDispositions {
			fmt.Fprintf(&b, "<li><strong>%s %s %s</strong> — %s", html.EscapeString(d.From), html.EscapeString(d.Predicate), html.EscapeString(d.To), html.EscapeString(d.Label()))
			if len(d.Evidence) > 0 {
				fmt.Fprintf(&b, " %s", html.EscapeString(evidenceMarkers(d.Evidence, "[", "]")))
			}
			if d.Note != "" {
				fmt.Fprintf(&b, " — %s", html.EscapeString(d.Note))
			}
			b.WriteString("</li>\n")
		}
		b.WriteString("</ul>\n</section>\n")
	}
	if len(r.OpenQuestions) > 0 {
		b.WriteString("<section id=\"open-questions\">\n<h2>Open questions</h2>\n<ul>\n")
		for _, q := range r.OpenQuestions {
			fmt.Fprintf(&b, "<li>%s</li>\n", html.EscapeString(q))
		}
		b.WriteString("</ul>\n</section>\n")
	}
	if len(r.Glossary) > 0 {
		b.WriteString("<section id=\"glossary\">\n<h2>Glossary</h2>\n<ul>\n")
		for _, entry := range r.Glossary {
			fmt.Fprintf(&b, "<li><strong>%s</strong>: %s</li>\n", html.EscapeString(entry.Term), html.EscapeString(entry.Definition))
		}
		b.WriteString("</ul>\n</section>\n")
	}
	if len(r.Sources) > 0 {
		tag, attr := "ol", ""
		gapped := r.gapped()
		if gapped {
			tag, attr = "ul", ` class="numbered"`
		}
		fmt.Fprintf(&b, "<section class=\"endnotes\" id=\"sources\">\n<h2>Sources</h2>\n<%s%s>\n", tag, attr)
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
body { font-family: Georgia, "Times New Roman", serif; font-size: 13pt; line-height: 1.65; margin: 0; color: #111; }
main { max-width: 42rem; margin: 0 auto; padding: 2rem 1.25rem 4rem; }
h1 { font-size: 2rem; line-height: 1.2; margin: 0 0 1.2rem; break-after: avoid; page-break-after: avoid; }
h2 { font-size: 1.35rem; line-height: 1.3; margin: 2.1rem 0 0.7rem; break-after: avoid; page-break-after: avoid; }
h3 { font-size: 1.12rem; line-height: 1.35; margin: 1.5rem 0 0.55rem; break-after: avoid; page-break-after: avoid; }
p { margin: 0 0 1rem; orphans: 3; widows: 3; }
li { orphans: 3; widows: 3; }
a { color: inherit; }
.mark { vertical-align: super; font-size: 0.72em; line-height: 0; text-decoration: none; color: #111; break-after: avoid; }
.partial { border: 1px solid #b00; color: #b00; padding: 0.5rem 0.75rem; break-inside: avoid; }
.continues { border-left: 2px solid #999; padding-left: 0.75rem; font-style: italic; break-inside: avoid; }
.summary { break-inside: avoid; }
.cover { break-inside: avoid; margin-bottom: 1.5rem; }
.kicker { font-size: 0.7rem; letter-spacing: 0.18em; text-transform: uppercase; color: #555; margin: 0 0 0.5rem; }
.cover-title { font-family: Aboreto, Georgia, serif; font-size: 1.9rem; line-height: 1.15; margin: 0 0 0.6rem; }
.cover-method { font-size: 0.95rem; margin: 0 0 0.4rem; }
.cover-meta { font-size: 0.85rem; color: #444; margin: 0; }
.abstract { break-inside: avoid; }
.contents { break-after: page; page-break-after: always; }
.contents ol { list-style: none; padding-left: 0; }
.contents li { margin: 0.25rem 0; }
.contents a { text-decoration: none; color: #111; }
.endnotes { break-before: page; page-break-before: always; }
.endnotes ol, .endnotes ul { padding-left: 1.5rem; font-size: 0.92rem; }
.endnotes ul.numbered { list-style: none; padding-left: 0; }
.endnotes .num { font-weight: 600; }
.endnotes li { margin-bottom: 0.75rem; break-inside: avoid; page-break-inside: avoid; }
@page {
  margin: 0;
  size: A4;
}
@page {
  @bottom-center { content: counter(page); font-family: Georgia, "Times New Roman", serif; font-size: 9pt; color: #444; }
}
@media print {
  main { max-width: none; padding: 0; margin: 0 auto; }
  body { margin: 0; }
  .sheet { margin: 0 auto; }
  a { text-decoration: none; }
  .partial { border-color: #000; color: #000; }
  .endnotes a { overflow-wrap: anywhere; }
}
`

func headingTag(level int) string {
	switch level {
	case 1:
		return "h2"
	case 2:
		return "h3"
	default:
		return "h2"
	}
}

// writeHTMLBlocks renders paragraphs whose markers are already in the prose.
func writeHTMLBlocks(b *strings.Builder, blocks []Block) {
	for _, block := range blocks {
		b.WriteString("<p>")
		b.WriteString(markersToAnchors(html.EscapeString(block.Text)))
		b.WriteString("</p>\n")
	}
}

// inlineMarker matches a rendered citation marker in prose.
var inlineMarker = regexp.MustCompile(`\[(\d{1,9})\]`)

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
func preambleHTML(preamble string) string {
	var b strings.Builder
	b.WriteString("<div class=\"continues\">\n")
	for _, line := range strings.Split(preamble, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "- ") {
			fmt.Fprintf(&b, "<p>%s</p>\n", html.EscapeString(strings.TrimPrefix(line, "- ")))
			continue
		}
		fmt.Fprintf(&b, "<p>%s</p>\n", html.EscapeString(line))
	}
	b.WriteString("</div>\n")
	return b.String()
}

func marker(n int) string {
	return fmt.Sprintf(`<a class="mark" href="#footnote-%d">[%d]</a>`, n, n)
}

// citedHTMLClaim places the footnote anchors before the claim's terminal punctuation,
// matching the Markdown renderer and the prose.
func citedHTMLClaim(claim string, numbers []int) string {
	claim = strings.TrimSpace(claim)
	trimmed := strings.TrimRight(claim, ".!?")
	if trimmed == "" {
		trimmed = claim
	}
	var anchors strings.Builder
	for _, n := range numbers {
		anchors.WriteString(marker(n))
	}
	return fmt.Sprintf("%s %s.", html.EscapeString(trimmed), anchors.String())
}
