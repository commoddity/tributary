package report

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"strconv"
	"strings"
	"time"
)

// EPUB returns a valid EPUB 3 package as bytes. The mimetype entry is first and
// stored uncompressed, endnotes link both ways, and nothing is fetched remotely.
func (r Report) EPUB() ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	mt, err := zw.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	if err != nil {
		return nil, err
	}
	if _, err := mt.Write([]byte("application/epub+zip")); err != nil {
		return nil, err
	}
	files := []struct{ name, body string }{
		{"META-INF/container.xml", containerXML},
		{"OEBPS/content.opf", r.opf()},
		{"OEBPS/nav.xhtml", r.navXHTML()},
		{"OEBPS/report.xhtml", r.reportXHTML()},
		{"OEBPS/style.css", epubCSS},
	}
	for _, file := range files {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: file.name, Method: zip.Deflate})
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(file.body)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

const containerXML = `<?xml version="1.0" encoding="UTF-8"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
  <rootfiles>
    <rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/>
  </rootfiles>
</container>
`

const epubCSS = `body{font-family:Georgia,serif;line-height:1.65;margin:1rem;font-size:1em}
h1{font-size:1.6em;line-height:1.2}h2{font-size:1.3em;line-height:1.3;margin-top:1.8em}h3{font-size:1.1em;line-height:1.35;margin-top:1.4em}
.mark{vertical-align:super;font-size:.7em;text-decoration:none}
.partial{color:#b00}
.continues{border-left:2px solid #999;padding-left:.75em;font-style:italic}
ul.numbered{list-style:none;padding-left:0} ul.numbered .mark{vertical-align:baseline;font-weight:600}
`

// Identifier is a stable urn:uuid for the report. It uses the finish time and
// the question so two runs of the same job differ only when the report does.
func (r Report) Identifier() string {
	sum := sha256Sum(r.Question + r.GeneratedAt.UTC().Format(time.RFC3339) + r.Markdown())
	return fmt.Sprintf("urn:uuid:%s-%s-%s-%s-%s",
		sum[0:8], sum[8:12], sum[12:16], sum[16:20], sum[20:32])
}

func (r Report) modified() string {
	return r.GeneratedAt.UTC().Format("2006-01-02T15:04:05Z")
}

func (r Report) opf() string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="bookid">` + "\n")
	b.WriteString(`  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">` + "\n")
	fmt.Fprintf(&b, "    <dc:identifier id=\"bookid\">%s</dc:identifier>\n", r.Identifier())
	fmt.Fprintf(&b, "    <dc:title>%s</dc:title>\n", html.EscapeString(r.Question))
	b.WriteString("    <dc:language>en</dc:language>\n")
	fmt.Fprintf(&b, "    <meta property=\"dcterms:modified\">%s</meta>\n", r.modified())
	b.WriteString("  </metadata>\n  <manifest>\n")
	b.WriteString("    <item id=\"nav\" href=\"nav.xhtml\" media-type=\"application/xhtml+xml\" properties=\"nav\"/>\n")
	b.WriteString("    <item id=\"report\" href=\"report.xhtml\" media-type=\"application/xhtml+xml\"/>\n")
	b.WriteString("    <item id=\"css\" href=\"style.css\" media-type=\"text/css\"/>\n")
	b.WriteString("  </manifest>\n  <spine>\n")
	b.WriteString("    <itemref idref=\"report\"/>\n")
	b.WriteString("  </spine>\n</package>\n")
	return b.String()
}

func (r Report) navXHTML() string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops" lang="en">
<head><title>Contents</title><link rel="stylesheet" href="style.css" type="text/css"/></head>
<body><nav epub:type="toc" id="toc"><h1>Contents</h1><ol>
<li><a href="report.xhtml">Report</a></li>
<li><a href="report.xhtml#endnotes">Sources</a></li>
</ol></nav></body></html>
`
}

func (r Report) reportXHTML() string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops" lang="en">` + "\n<head><title>")
	b.WriteString(html.EscapeString(r.Question))
	b.WriteString(`</title><link rel="stylesheet" href="style.css" type="text/css"/></head>` + "\n<body>\n")
	fmt.Fprintf(&b, "<h1>%s</h1>\n", html.EscapeString(r.Heading()))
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
	if r.Summary != "" {
		fmt.Fprintf(&b, "<p>%s</p>\n", html.EscapeString(r.Summary))
	}
	for _, section := range r.Sections {
		fmt.Fprintf(&b, "<h2>%s</h2>\n", html.EscapeString(section.Title))
		for _, block := range section.Blocks {
			fmt.Fprintf(&b, "<p>%s</p>\n", endnoteAnchors(html.EscapeString(block.Text)))
		}
	}
	if len(r.Synthesis) > 0 {
		b.WriteString("<h2>Synthesis</h2>\n")
		for _, block := range r.Synthesis {
			fmt.Fprintf(&b, "<p>%s</p>\n", endnoteAnchors(html.EscapeString(block.Text)))
		}
	}
	if len(r.RelationDispositions) > 0 {
		b.WriteString("<h2>Plan relations</h2>\n<ul>\n")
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
		b.WriteString("</ul>\n")
	}
	if len(r.OpenQuestions) > 0 {
		b.WriteString("<h2>Open questions</h2>\n<ul>\n")
		for _, q := range r.OpenQuestions {
			fmt.Fprintf(&b, "<li>%s</li>\n", html.EscapeString(q))
		}
		b.WriteString("</ul>\n")
	}
	if len(r.Glossary) > 0 {
		b.WriteString("<h2>Glossary</h2>\n<ul>\n")
		for _, entry := range r.Glossary {
			fmt.Fprintf(&b, "<li><strong>%s</strong>: %s</li>\n", html.EscapeString(entry.Term), html.EscapeString(entry.Definition))
		}
		b.WriteString("</ul>\n")
	}
	if len(r.Sources) > 0 {
		tag := "ol"
		if r.gapped() {
			tag = "ul"
		}
		fmt.Fprintf(&b, `<section epub:type="endnotes" role="doc-endnotes" id="endnotes">`+"\n<h2>Sources</h2>\n<%s", tag)
		if r.gapped() {
			b.WriteString(` class="numbered"`)
		}
		b.WriteString(">\n")
		for i, src := range r.Sources {
			n := r.numberAt(i)
			if r.gapped() {
				fmt.Fprintf(&b, `<li id="note-%d"><span class="mark">[%d]</span> %s <a epub:type="backlink" role="doc-backlink" href="#ref-%d">Back</a></li>`+"\n",
					n, n, html.EscapeString(src.Definition()), n)
				continue
			}
			fmt.Fprintf(&b, `<li id="note-%d">%s <a epub:type="backlink" role="doc-backlink" href="#ref-%d">Back</a></li>`+"\n",
				n, html.EscapeString(src.Definition()), n)
		}
		fmt.Fprintf(&b, "</%s>\n</section>\n", tag)
	}
	b.WriteString("</body>\n</html>\n")
	return b.String()
}

func endnoteRef(n int) string {
	return fmt.Sprintf(`<a epub:type="noteref" role="doc-noteref" id="ref-%d" href="#note-%d" class="mark">[%d]</a>`, n, n, n)
}

// endnoteAnchors turns the inline [n] markers in escaped prose into the EPUB's
// own noteref links, in place. The marker stays where the writer put it, after
// the claim.
func endnoteAnchors(text string) string {
	return inlineMarker.ReplaceAllStringFunc(text, func(match string) string {
		n, err := strconv.Atoi(match[1 : len(match)-1])
		if err != nil || n <= 0 {
			return match
		}
		return endnoteRef(n)
	})
}

// wellFormed reports whether a document parses as XML.
func wellFormed(doc string) error {
	dec := xml.NewDecoder(strings.NewReader(doc))
	for {
		if _, err := dec.Token(); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}
