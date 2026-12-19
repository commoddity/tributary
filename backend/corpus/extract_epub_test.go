package corpus

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/contract"
)

const longPara = "This paragraph carries enough prose to count as the body beneath a chapter title. It runs on for well over four hundred characters so that a heading is not mistaken for a footnote. It keeps going with ordinary sentences that describe what the chapter discusses, why the argument matters, and how the next part follows from it. This paragraph carries enough prose to count as the body beneath a chapter title. It runs on for well over four hundred characters so that a heading is not mistaken for a footnote. It keeps going with ordinary sentences that describe what the chapter discusses, why the argument matters, and how the next part follows from it."

func writeEPUB(t *testing.T, files map[string]string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "book.epub")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func baseEPUBFiles(manifest, spine string, extra map[string]string) map[string]string {
	files := map[string]string{
		"mimetype":               "application/epub+zip",
		"META-INF/container.xml": `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container" version="1.0"><rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`,
		"OEBPS/content.opf": `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="id">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Book</dc:title><dc:identifier id="id">x</dc:identifier></metadata>
  <manifest>` + manifest + `</manifest>
  <spine>` + spine + `</spine>
</package>`,
	}
	for k, v := range extra {
		files[k] = v
	}
	return files
}

func extractFixture(t *testing.T, files map[string]string) Body {
	t.Helper()
	path := writeEPUB(t, files)
	item := Item{Line: 1, Kind: contract.KindBook, Locator: LocatorFile, File: path, Title: "Book"}
	body, err := Extract(context.Background(), item, Options{})
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	return body
}

func TestExtractEPUB_readsDCDate(t *testing.T) {
	opfDay := `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>B</dc:title><dc:date>1867-01-31</dc:date></metadata><manifest><item id="c" href="c.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c"/></spine></package>`
	path := writeEPUB(t, baseEPUBFiles("", "", map[string]string{
		"OEBPS/content.opf": opfDay,
		"OEBPS/c.xhtml":     `<html><body><p>text</p></body></html>`,
	}))
	body, err := Extract(context.Background(), Item{Line: 1, Kind: contract.KindBook, Locator: LocatorFile, File: path}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if body.Meta.PublishedAt != "1867-01-31" {
		t.Fatalf("dc:date = %q", body.Meta.PublishedAt)
	}
	pt, prec := parsePublished(body.Meta.PublishedAt, "")
	if pt == nil || prec != contract.PrecisionDay || pt.Year() != 1867 || pt.Month() != 1 || pt.Day() != 31 {
		t.Fatalf("parsed = %v %s", pt, prec)
	}
	opfYear := strings.ReplaceAll(opfDay, "1867-01-31", "1867")
	path2 := writeEPUB(t, baseEPUBFiles("", "", map[string]string{
		"OEBPS/content.opf": opfYear,
		"OEBPS/c.xhtml":     `<html><body><p>text</p></body></html>`,
	}))
	body2, err := Extract(context.Background(), Item{Line: 1, Kind: contract.KindBook, Locator: LocatorFile, File: path2}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	pt2, prec2 := parsePublished(body2.Meta.PublishedAt, "")
	if pt2 == nil || prec2 != contract.PrecisionYear || pt2.Year() != 1867 {
		t.Fatalf("parsed = %v %s", pt2, prec2)
	}
	body3 := extractFixture(t, baseEPUBFiles(`<item id="c" href="c.xhtml" media-type="application/xhtml+xml"/>`, `<itemref idref="c"/>`, map[string]string{
		"OEBPS/c.xhtml": `<html><body><p>text</p></body></html>`,
	}))
	if body3.Meta.PublishedAt != "" {
		t.Fatalf("no dc:date yielded %q", body3.Meta.PublishedAt)
	}
}

func TestExtractEPUB_paragraphsMatchSectionText(t *testing.T) {
	body := extractFixture(t, baseEPUBFiles(
		`<item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c1"/>`,
		map[string]string{
			"OEBPS/c1.xhtml": `<html><body><h3>Heading</h3><p>First <em>paragraph</em> here.</p><p>Second paragraph there.</p></body></html>`,
		},
	))
	if len(body.Sections) != 1 {
		t.Fatalf("sections = %+v", body.Sections)
	}
	s := body.Sections[0]
	starts := contract.ParagraphStartsFromParagraphs(contract.NormalizedText(s.Text), s.Paragraphs)
	if len(starts) != 3 || starts[0] != 0 {
		t.Fatalf("starts = %v (paragraphs=%q)", starts, s.Paragraphs)
	}
}

func TestExtractEPUB_nestedTitleDoesNotDuplicateHeading(t *testing.T) {
	body := extractFixture(t, baseEPUBFiles(
		`<item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c1"/>`,
		map[string]string{
			"OEBPS/c1.xhtml": `<?xml version="1.0" encoding="UTF-8"?>
<html xmlns="http://www.w3.org/1999/xhtml">
<head><title>Preface</title></head>
<body><html><head><title>Preface</title></head><body><h1>Preface</h1><p>First paragraph here.</p><p>Second paragraph there.</p></body></html></body>
</html>`,
		},
	))
	if len(body.Sections) != 1 {
		t.Fatalf("sections = %+v", body.Sections)
	}
	s := body.Sections[0]
	if strings.HasPrefix(s.Text, "Preface Preface") {
		t.Fatalf("nested title duplicated heading: %q", s.Text)
	}
	if starts := contract.ParagraphStartsFromParagraphs(contract.NormalizedText(s.Text), s.Paragraphs); len(starts) != 3 || starts[0] != 0 {
		t.Fatalf("starts = %v (paragraphs=%q)", starts, s.Paragraphs)
	}
}

func TestExtractEPUB_navTitles(t *testing.T) {
	body := extractFixture(t, baseEPUBFiles(
		`<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/><item id="c2" href="c2.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c1"/><itemref idref="c2"/>`,
		map[string]string{
			"OEBPS/nav.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml"><body><nav epub:type="toc" xmlns:epub="http://www.idpf.org/2007/ops"><ol><li><a href="c1.xhtml">The Orchard</a></li><li><a href="c2.xhtml">The Mill</a></li></ol></nav></body></html>`,
			"OEBPS/c1.xhtml":  `<html><body><p>Orchard text.</p></body></html>`,
			"OEBPS/c2.xhtml":  `<html><body><p>Mill text.</p></body></html>`,
		}))
	if len(body.Sections) != 2 || body.Sections[0].Title != "The Orchard" || body.Sections[1].Title != "The Mill" {
		t.Fatalf("sections = %+v", body.Sections)
	}
}

func TestExtractEPUB_ncxTitles(t *testing.T) {
	body := extractFixture(t, map[string]string{
		"mimetype":               "application/epub+zip",
		"META-INF/container.xml": `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container" version="1.0"><rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`,
		"OEBPS/content.opf":      `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="2.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>B</dc:title></metadata><manifest><item id="ncx" href="toc.ncx" media-type="application/x-dtbncx+xml"/><item id="a" href="a.xhtml" media-type="application/xhtml+xml"/><item id="b" href="b.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="a"/><itemref idref="b"/></spine></package>`,
		"OEBPS/toc.ncx":          `<?xml version="1.0"?><ncx xmlns="http://www.daisy.org/z3986/2005/ncx/" version="2005-1"><navMap><navPoint id="n1"><navLabel><text>First Light</text></navLabel><content src="a.xhtml"/></navPoint><navPoint id="n2"><navLabel><text>Second Wind</text></navLabel><content src="b.xhtml"/></navPoint></navMap></ncx>`,
		"OEBPS/a.xhtml":          `<html><body><p>First text.</p></body></html>`,
		"OEBPS/b.xhtml":          `<html><body><p>Second text.</p></body></html>`,
	})
	if len(body.Sections) != 2 || body.Sections[0].Title != "First Light" || body.Sections[1].Title != "Second Wind" {
		t.Fatalf("sections = %+v", body.Sections)
	}
}

func TestExtractEPUB_navRelativeHrefs(t *testing.T) {
	body := extractFixture(t, baseEPUBFiles(
		`<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c1"/>`,
		map[string]string{
			"OEBPS/nav.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml"><body><nav epub:type="toc" xmlns:epub="http://www.idpf.org/2007/ops"><ol><li><a href="c1.xhtml#top">Top</a></li></ol></nav></body></html>`,
			"OEBPS/c1.xhtml":  `<html><body><p id="top">text</p></body></html>`,
		}))
	if len(body.Sections) != 1 || body.Sections[0].Title != "Top" {
		t.Fatalf("sections = %+v", body.Sections)
	}
	body2 := extractFixture(t, baseEPUBFiles(
		`<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/><item id="c1" href="c%201.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c1"/>`,
		map[string]string{
			"OEBPS/nav.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml"><body><nav epub:type="toc" xmlns:epub="http://www.idpf.org/2007/ops"><ol><li><a href="c%201.xhtml">Encoded</a></li></ol></nav></body></html>`,
			"OEBPS/c 1.xhtml": `<html><body><p>text</p></body></html>`,
		}))
	if len(body2.Sections) != 1 || body2.Sections[0].Title != "Encoded" {
		t.Fatalf("sections = %+v", body2.Sections)
	}
}

func TestExtractEPUB_tocFragmentSplitsWithinDocument(t *testing.T) {
	body := extractFixture(t, baseEPUBFiles(
		`<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c1"/>`,
		map[string]string{
			"OEBPS/nav.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml"><body><nav epub:type="toc" xmlns:epub="http://www.idpf.org/2007/ops"><ol><li><a href="c1.xhtml#a">Alpha</a></li><li><a href="c1.xhtml#b">Beta</a></li><li><a href="c1.xhtml#c">Gamma</a></li></ol></nav></body></html>`,
			"OEBPS/c1.xhtml":  `<html><body><p id="a">one</p><p id="b">two</p><p id="c">three</p></body></html>`,
		}))
	if len(body.Sections) != 3 || body.Sections[0].Title != "Alpha" || body.Sections[1].Title != "Beta" || body.Sections[2].Title != "Gamma" {
		t.Fatalf("sections = %+v", body.Sections)
	}
}

func TestExtractEPUB_unresolvedFragmentFallsBackToTitle(t *testing.T) {
	body := extractFixture(t, baseEPUBFiles(
		`<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c1"/>`,
		map[string]string{
			"OEBPS/nav.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml"><body><nav epub:type="toc" xmlns:epub="http://www.idpf.org/2007/ops"><ol><li><a href="c1.xhtml#missing">Missing</a></li></ol></nav></body></html>`,
			"OEBPS/c1.xhtml":  `<html><body><h1>Fallback Title</h1><p>text</p></body></html>`,
		}))
	if len(body.Sections) != 1 || body.Sections[0].Title != "Fallback Title" {
		t.Fatalf("sections = %+v", body.Sections)
	}
	if len(body.Warnings) == 0 {
		t.Fatalf("expected unresolved fragment warning, got %+v", body.Warnings)
	}
}

func TestExtractEPUB_tocRangeMergeForUnnamedSpineDocument(t *testing.T) {
	body := extractFixture(t, baseEPUBFiles(
		`<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/><item id="c2" href="c2.xhtml" media-type="application/xhtml+xml"/><item id="c3" href="c3.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c1"/><itemref idref="c2"/><itemref idref="c3"/>`,
		map[string]string{
			"OEBPS/nav.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml"><body><nav epub:type="toc" xmlns:epub="http://www.idpf.org/2007/ops"><ol><li><a href="c1.xhtml">One</a></li><li><a href="c3.xhtml">Three</a></li></ol></nav></body></html>`,
			"OEBPS/c1.xhtml":  `<html><body><p>First chapter body.</p></body></html>`,
			"OEBPS/c2.xhtml":  `<html><body><p>Continuation inside chapter one.</p></body></html>`,
			"OEBPS/c3.xhtml":  `<html><body><p>Second named chapter body.</p></body></html>`,
		}))
	if len(body.Sections) != 2 {
		t.Fatalf("sections = %+v", body.Sections)
	}
	if body.Sections[0].Title != "One" || !strings.Contains(body.Sections[0].Text, "Continuation inside chapter one.") {
		t.Fatalf("merged section = %+v", body.Sections[0])
	}
	if body.Sections[1].Title != "Three" {
		t.Fatalf("second section = %+v", body.Sections[1])
	}
}

func TestExtractEPUB_frontMatterExcluded(t *testing.T) {
	body := extractFixture(t, baseEPUBFiles(
		`<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/><item id="c2" href="c2.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c1"/><itemref idref="c2"/>`,
		map[string]string{
			"OEBPS/nav.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml"><body><nav epub:type="toc" xmlns:epub="http://www.idpf.org/2007/ops"><ol><li><a href="c1.xhtml">Contents</a></li><li><a href="c2.xhtml">The Argument</a></li></ol></nav></body></html>`,
			"OEBPS/c1.xhtml":  `<html><body><p>Contents list here.</p></body></html>`,
			"OEBPS/c2.xhtml":  `<html><body><p>Argument body.</p></body></html>`,
		}))
	if len(body.Sections) != 1 || body.Sections[0].Title != "The Argument" {
		t.Fatalf("sections = %+v", body.Sections)
	}
}

func TestExtractEPUB_noTOCNoHeading(t *testing.T) {
	body := extractFixture(t, baseEPUBFiles(
		`<item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/><item id="c2" href="c2.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c1"/><itemref idref="c2"/>`,
		map[string]string{
			"OEBPS/c1.xhtml": `<html><body><p>First body.</p></body></html>`,
			"OEBPS/c2.xhtml": `<html><body><p>Second body.</p></body></html>`,
		}))
	if len(body.Sections) != 2 {
		t.Fatalf("sections = %+v", body.Sections)
	}
}

func TestExtractEPUB_singleDocumentSplitByHeadings(t *testing.T) {
	body := extractFixture(t, baseEPUBFiles(
		`<item id="c" href="body.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c"/>`,
		map[string]string{
			"OEBPS/body.xhtml": `<html><body><h1>One</h1><p>` + longPara + `</p><h2>Two</h2><p>` + longPara + `</p><h2>Three</h2><p>` + longPara + `</p></body></html>`,
		}))
	if len(body.Sections) != 3 {
		t.Fatalf("sections = %d (%+v)", len(body.Sections), body.Sections)
	}
}

func TestExtractEPUB_singleDocumentSplitByTOCAnchors(t *testing.T) {
	body := extractFixture(t, baseEPUBFiles(
		`<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/><item id="c" href="body.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c"/>`,
		map[string]string{
			"OEBPS/nav.xhtml":  `<html xmlns="http://www.w3.org/1999/xhtml"><body><nav epub:type="toc" xmlns:epub="http://www.idpf.org/2007/ops"><ol><li><a href="body.xhtml#one">One</a></li><li><a href="body.xhtml#two">Two</a></li></ol></nav></body></html>`,
			"OEBPS/body.xhtml": `<html><body><p id="one">` + longPara + `</p><p id="two">` + longPara + `</p></body></html>`,
		}))
	if len(body.Sections) != 2 || body.Sections[0].Title != "One" || body.Sections[1].Title != "Two" {
		t.Fatalf("sections = %+v", body.Sections)
	}
}

func TestExtractEPUB_singleDocumentSplitByParagraphTitles(t *testing.T) {
	body := extractFixture(t, baseEPUBFiles(
		`<item id="c" href="body.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c"/>`,
		map[string]string{
			"OEBPS/body.xhtml": `<html><body><p>1. Title Number 1</p><p>` + longPara + `</p><p>2. Title Number 2</p><p>` + longPara + `</p><p>3. Title Number 3</p><p>` + longPara + `</p></body></html>`,
		}))
	if len(body.Sections) != 3 {
		t.Fatalf("sections = %d (%+v)", len(body.Sections), body.Sections)
	}
}

func TestExtractEPUB_OneSectionWhenNoSignal(t *testing.T) {
	body := extractFixture(t, baseEPUBFiles(
		`<item id="c" href="body.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c"/>`,
		map[string]string{
			"OEBPS/body.xhtml": `<html><body><p>Single essay paragraph.</p></body></html>`,
		}))
	if len(body.Sections) != 1 {
		t.Fatalf("sections = %d (%+v)", len(body.Sections), body.Sections)
	}
}

func TestProof_aLegitimatelyOneSectionEPUBIsNotSplit(t *testing.T) {
	body := extractFixture(t, baseEPUBFiles(
		`<item id="c" href="body.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c"/>`,
		map[string]string{
			"OEBPS/body.xhtml": `<html><body><h1>Chapter One</h1><p>` + longPara + `</p><p>` + longPara + `</p></body></html>`,
		}))
	if len(body.Sections) != 1 {
		t.Fatalf("sections = %d, want 1 for a legitimately one-chapter EPUB", len(body.Sections))
	}
}

func TestParagraphRungIgnoresFootnoteList(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<html><body>`)
	for i := 1; i <= 45; i++ {
		b.WriteString(`<p>`)
		b.WriteString(itoa(i))
		b.WriteString(`. Note entry without sentence punctuation and with no prose beneath it</p>`)
	}
	b.WriteString(`</body></html>`)
	body := extractFixture(t, baseEPUBFiles(
		`<item id="c" href="body.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c"/>`,
		map[string]string{"OEBPS/body.xhtml": b.String()}))
	if len(body.Sections) != 1 {
		t.Fatalf("sections = %d, want 1", len(body.Sections))
	}
}

func TestParagraphRungIgnoresTableOfContents(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<html><body>`)
	for i := 1; i <= 5; i++ {
		b.WriteString(`<p>`)
		b.WriteString(itoa(i))
		b.WriteString(`. A Contents Entry</p><p>`)
		b.WriteString(longPara)
		b.WriteString(`</p>`)
	}
	b.WriteString(`</body></html>`)
	body := extractFixture(t, baseEPUBFiles(
		`<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/><item id="c" href="body.xhtml" media-type="application/xhtml+xml"/><item id="real" href="real.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c"/><itemref idref="real"/>`,
		map[string]string{
			"OEBPS/nav.xhtml":  `<html xmlns="http://www.w3.org/1999/xhtml"><body><nav epub:type="toc" xmlns:epub="http://www.idpf.org/2007/ops"><ol><li><a href="body.xhtml">Table of Contents</a></li><li><a href="real.xhtml">Chapter One</a></li></ol></nav></body></html>`,
			"OEBPS/body.xhtml": b.String(),
			"OEBPS/real.xhtml": `<html><body><p>` + longPara + `</p></body></html>`,
		}))
	if len(body.Sections) != 1 || body.Sections[0].Title != "Chapter One" {
		t.Fatalf("sections = %+v, want only Chapter One", body.Sections)
	}
}

func TestParagraphRungNestsPartsAndSections(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<html><body>`)
	for p := 1; p <= 3; p++ {
		b.WriteString(`<p>`)
		b.WriteString(itoa(p))
		b.WriteString(`. Part Title</p><p>`)
		b.WriteString(longPara)
		b.WriteString(`</p>`)
		for s := 1; s <= 4; s++ {
			b.WriteString(`<p>`)
			b.WriteString(roman(s))
			b.WriteString(`. Section Title</p><p>`)
			b.WriteString(longPara)
			b.WriteString(`</p>`)
		}
	}
	b.WriteString(`</body></html>`)
	body := extractFixture(t, baseEPUBFiles(
		`<item id="c" href="body.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c"/>`,
		map[string]string{"OEBPS/body.xhtml": b.String()}))
	parts, secs := 0, 0
	for _, sec := range body.Sections {
		if len(sec.Path) == 1 {
			parts++
		}
		if len(sec.Path) >= 2 {
			secs++
		}
	}
	if parts != 3 || secs < 12 {
		t.Fatalf("parts=%d secs=%d sections=%+v", parts, secs, body.Sections)
	}
}

func TestParagraphRungIgnoresNumberedListInProse(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<html><body><p>` + longPara + `</p>`)
	for i := 1; i <= 4; i++ {
		b.WriteString(`<p>`)
		b.WriteString(itoa(i))
		b.WriteString(`. List Item</p>`)
	}
	b.WriteString(`<p>` + longPara + `</p></body></html>`)
	body := extractFixture(t, baseEPUBFiles(
		`<item id="c" href="body.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="c"/>`,
		map[string]string{"OEBPS/body.xhtml": b.String()}))
	if len(body.Sections) != 1 {
		t.Fatalf("sections = %d (%+v), want 1", len(body.Sections), body.Sections)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var out []byte
	for n > 0 {
		out = append([]byte{byte('0' + n%10)}, out...)
		n /= 10
	}
	return string(out)
}

func roman(n int) string {
	vals := []int{10, 9, 5, 4, 1}
	syms := []string{"X", "IX", "V", "IV", "I"}
	out := ""
	for i, v := range vals {
		for n >= v {
			out += syms[i]
			n -= v
		}
	}
	return out
}

func TestExtractEPUB_mergesUnlabelledFragmentsAroundTitleStub(t *testing.T) {
	files := baseEPUBFiles(
		`<item id="a" href="a.xhtml" media-type="application/xhtml+xml"/><item id="stub" href="stub.xhtml" media-type="application/xhtml+xml"/><item id="b" href="b.xhtml" media-type="application/xhtml+xml"/><item id="c" href="c.xhtml" media-type="application/xhtml+xml"/><item id="d" href="d.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="a"/><itemref idref="stub"/><itemref idref="b"/><itemref idref="c"/><itemref idref="d"/>`,
		map[string]string{
			"OEBPS/a.xhtml":    `<html><body><p>` + strings.Repeat("first chapter text ", 50) + `</p></body></html>`,
			"OEBPS/stub.xhtml": `<html><body><p>front matter notice</p></body></html>`,
			"OEBPS/b.xhtml":    `<html><body><p>` + strings.Repeat("second chapter text ", 50) + `</p></body></html>`,
			"OEBPS/c.xhtml":    `<html><body><p>` + strings.Repeat("second chapter continuation ", 50) + `</p></body></html>`,
			"OEBPS/d.xhtml":    `<html><body><p>` + strings.Repeat("third chapter text ", 50) + `</p></body></html>`,
			"OEBPS/toc.ncx":    `<?xml version="1.0"?><ncx xmlns="http://www.daisy.org/z3986/2005/ncx/" version="2005-1"><navMap><navPoint id="a" playOrder="1"><navLabel><text>First</text></navLabel><content src="a.xhtml"/></navPoint><navPoint id="b" playOrder="2"><navLabel><text>Second</text></navLabel><content src="b.xhtml"/></navPoint><navPoint id="d" playOrder="3"><navLabel><text>Third</text></navLabel><content src="d.xhtml"/></navPoint></navMap></ncx>`,
		},
	)
	files["OEBPS/content.opf"] = strings.Replace(files["OEBPS/content.opf"],
		`<spine>`, `<spine toc="ncx">`, 1)
	files["OEBPS/content.opf"] = strings.Replace(files["OEBPS/content.opf"],
		`</manifest>`, `<item id="ncx" href="toc.ncx" media-type="application/x-dtbncx+xml"/></manifest>`, 1)
	body := extractFixture(t, files)
	if len(body.Sections) != 3 {
		t.Fatalf("sections = %d, want 3: %+v", len(body.Sections), body.Sections)
	}
	if body.Sections[1].Title != "Second" {
		t.Fatalf("second title = %q", body.Sections[1].Title)
	}
	if !strings.Contains(body.Sections[1].Text, "second chapter continuation") {
		t.Fatalf("continuation not merged into Second")
	}
}

func TestExtractEPUB_dropsLeadingTitleAndRightsStubs(t *testing.T) {
	const long = "A real chapter paragraph long enough to clear the stub bound and prove the filter keeps real prose. "
	chapter := `<html><head><title>The Orchard</title></head><body><h1>The Orchard</h1><p>` + strings.Repeat(long, 20) + `</p></body></html>`
	files := baseEPUBFiles(
		`<item id="t" href="t.xhtml" media-type="application/xhtml+xml"/><item id="r" href="r.xhtml" media-type="application/xhtml+xml"/><item id="s" href="s.xhtml" media-type="application/xhtml+xml"/><item id="c" href="c.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="t"/><itemref idref="r"/><itemref idref="s"/><itemref idref="c"/>`,
		map[string]string{
			"OEBPS/t.xhtml": `<html><body><p>Book Title by An Author</p></body></html>`,
			"OEBPS/r.xhtml": `<html><body><p>Archive P.O. Box 1541 CC-SA (Creative Commons Attribution-Share Alike 3.0)</p></body></html>`,
			"OEBPS/s.xhtml": `<html><body><p>Book Title</p></body></html>`,
			"OEBPS/c.xhtml": chapter,
		},
	)
	files["OEBPS/content.opf"] = strings.Replace(files["OEBPS/content.opf"], "<dc:title>Book</dc:title>", "<dc:title>Book Title by An Author</dc:title>", 1)
	body := extractFixture(t, files)
	if len(body.Sections) != 1 {
		t.Fatalf("sections = %d, want 1 (leading title and rights stubs dropped): %+v", len(body.Sections), body.Sections)
	}
	if body.Sections[0].Title != "The Orchard" {
		t.Fatalf("first section title = %q, want The Orchard", body.Sections[0].Title)
	}
}

func TestDropLeadingTitleStubs_keepsSubstantiveAndUnrelatedSections(t *testing.T) {
	longText := strings.Repeat("A real opening chapter of substantial length. ", 25)
	cases := []struct {
		name    string
		book    string
		in      []Section
		wantCut int
	}{
		{
			name: "long leading section sharing the title stays",
			book: "Harbor Notes",
			in: []Section{
				{Path: []string{"Harbor Notes"}, Title: "Harbor Notes", Text: longText},
				{Path: []string{"Late"}, Title: "Late", Text: "short"},
			},
			wantCut: 0,
		},
		{
			name: "short unrelated leading section stays",
			book: "Harbor Notes",
			in: []Section{
				{Path: []string{"Preface"}, Title: "Preface", Text: "A short preface with its own prose."},
				{Path: []string{"Late"}, Title: "Late", Text: "short"},
			},
			wantCut: 0,
		},
		{
			name: "title and rights stubs drop to the first real section",
			book: "Harbor Notes",
			in: []Section{
				{Path: []string{"Harbor Notes"}, Title: "Harbor Notes", Text: "Harbor Notes by A Writer"},
				{Path: []string{"Copyright"}, Title: "Copyright", Text: "All rights reserved worldwide."},
				{Path: []string{"Chapter One"}, Title: "Chapter One", Text: "Opening prose."},
			},
			wantCut: 2,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := dropLeadingTitleStubs(tt.in, tt.book)
			want := tt.in[tt.wantCut:]
			if len(got) != len(want) {
				t.Fatalf("sections = %d, want %d", len(got), len(want))
			}
			for i := range want {
				if got[i].Title != want[i].Title || got[i].Text != want[i].Text {
					t.Fatalf("section %d = %q %q, want %q %q", i, got[i].Title, got[i].Text, want[i].Title, want[i].Text)
				}
			}
		})
	}
}

func TestDropLeadingTitleStubs_keepsABookTitledLaterSection(t *testing.T) {
	in := []Section{
		{Path: []string{"Preface"}, Title: "Preface", Text: "A short preface."},
		{Path: []string{"Harbor Notes"}, Title: "Harbor Notes", Text: "Harbor Notes"},
	}
	got := dropLeadingTitleStubs(in, "Harbor Notes")
	if len(got) != 2 {
		t.Fatalf("sections = %d, want 2 (nothing drops once a real section starts)", len(got))
	}
}

func TestMergeTitleOnlySections_attachesHeadingToNextSection(t *testing.T) {
	in := []Section{
		{Path: []string{"Chapter III"}, Title: "Chapter III", Text: "Chapter III Some body."},
		{Path: []string{"1. Reactionary Socialism"}, Title: "1. Reactionary Socialism", Text: "1. Reactionary Socialism"},
		{Path: []string{"A. Feudal Socialism"}, Title: "A. Feudal Socialism", Text: "A. Feudal Socialism Owing to their historical position."},
	}
	got := mergeTitleOnlySections(in)
	if len(got) != 2 {
		t.Fatalf("sections = %d, want 2", len(got))
	}
	if got[1].Title != "A. Feudal Socialism" {
		t.Fatalf("second title = %q", got[1].Title)
	}
	if !strings.Contains(got[1].Text, "1. Reactionary Socialism") {
		t.Fatalf("heading lost: %q", got[1].Text)
	}
}

func TestBookTitleFromOPF_stripsAuthorSuffixOnly(t *testing.T) {
	cases := map[string]string{
		"Harbor Notes by A Writer":  "Harbor Notes",
		"Harbor Notes":              "Harbor Notes",
		"Notes by and about Rivers": "Notes",
		"":                          "",
	}
	for in, want := range cases {
		if got := bookTitleFromOPF(in); got != want {
			t.Errorf("bookTitleFromOPF(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSplitByUnnumberedTitles_splitsOnChapterTitles(t *testing.T) {
	paras := []string{
		"Algeria Unveiled",
		longPara,
		longPara,
		"The Algerian Family",
		longPara,
		longPara,
		"This Is the Voice of Algeria",
		longPara,
		longPara,
		longPara,
		longPara,
		longPara,
	}
	secs, ok := splitByUnnumberedTitles(paras)
	if !ok {
		t.Fatal("want split")
	}
	if len(secs) != 3 {
		t.Fatalf("sections = %d, want 3", len(secs))
	}
	if secs[0].Title != "Algeria Unveiled" || secs[2].Title != "This Is the Voice of Algeria" {
		t.Fatalf("titles = %q, %q", secs[0].Title, secs[2].Title)
	}
}

func TestSplitByUnnumberedTitles_ignoresProseHeadings(t *testing.T) {
	paras := []string{
		"This is an ordinary sentence that ends with a period.",
		longPara,
		"Another sentence that continues the argument of the chapter.",
		longPara,
		"And a third sentence that is clearly body prose too.",
		longPara,
	}
	if _, ok := splitByUnnumberedTitles(paras); ok {
		t.Fatal("want no split for prose paragraphs")
	}
}

func TestExtractEPUB_consolidatesTrailingNotes(t *testing.T) {
	const notesManifest = `<item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/><item id="c2" href="c2.xhtml" media-type="application/xhtml+xml"/><item id="n1" href="n1.xhtml" media-type="application/xhtml+xml"/><item id="n2" href="n2.xhtml" media-type="application/xhtml+xml"/>`
	const notesSpine = `<itemref idref="c1"/><itemref idref="c2"/><itemref idref="n1"/><itemref idref="n2"/>`
	ch := func(t string) string {
		return `<html><body><h2>` + t + `</h2><p>` + longPara + `</p></body></html>`
	}
	fn := func(n string) string {
		return `<html><body><p>` + n + ` A footnote exported as its own file.</p></body></html>`
	}
	nav := `<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><body><nav epub:type="toc"><ol><li><a href="c1.xhtml">One</a></li><li><a href="c2.xhtml">Two</a></li></ol></nav></body></html>`
	files := baseEPUBFiles(notesManifest+`<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>`, notesSpine, map[string]string{
		"OEBPS/nav.xhtml": nav,
		"OEBPS/c1.xhtml":  ch("One"),
		"OEBPS/c2.xhtml":  ch("Two"),
		"OEBPS/n1.xhtml":  fn("1."),
		"OEBPS/n2.xhtml":  fn("2."),
	})
	body := extractFixture(t, files)
	notes := 0
	for _, s := range body.Sections {
		if strings.HasPrefix(s.Title, "Notes") {
			notes++
		}
	}
	if notes != 1 {
		t.Fatalf("notes sections = %d, want 1 consolidated section", notes)
	}
}

func TestSplitByEmbeddedChapterLabels_splitsChapterParagraphs(t *testing.T) {
	paras := []string{
		"Chapter One The winter of 1967 was heavy, refusing to depart and competing with the spring trying to peek through with its bright warm sun. " + longPara,
		longPara,
		"Chapter Two As the weeks leading up to my brother Mahmoud's release approached, my mother prepared and the camp waited. " + longPara,
		longPara,
		"Chapter Three Throughout the night I was either preparing for the visit or fighting in dreams the cold and the water. " + longPara,
		longPara,
	}
	secs, ok := splitByEmbeddedChapterLabels(paras)
	if !ok {
		t.Fatal("want split")
	}
	if len(secs) != 3 {
		t.Fatalf("sections = %d, want 3", len(secs))
	}
	if secs[0].Title != "Chapter One" || secs[2].Title != "Chapter Three" {
		t.Fatalf("titles = %q, %q", secs[0].Title, secs[2].Title)
	}
}

func TestSplitByParagraphs_splitsMultipleChapterMarkers(t *testing.T) {
	paras := []string{
		"CHAPTER I: THE PLAN FOR REMAKING THE WORLD",
		longPara,
		"CHAPTER II: THE PARTY OF REVOLUTION",
		longPara,
		"CHAPTER III: THE DICTATORSHIP",
		longPara,
	}
	secs, ok := splitByParagraphs(paras, "")
	if !ok {
		t.Fatal("want split")
	}
	if len(secs) != 3 {
		t.Fatalf("sections = %d, want 3", len(secs))
	}
}

func TestIsIndexTitle_matchesApparatusVariants(t *testing.T) {
	for _, title := range []string{"Index", "Index Nominum", "Analytical Contents List", "Contents List"} {
		if !isIndexTitle(title) {
			t.Errorf("isIndexTitle(%q) = false, want true", title)
		}
	}
	if isIndexTitle("Introduction") {
		t.Error("isIndexTitle(Introduction) = true, want false")
	}
}

func TestIsIndexTitle_matchesGlossaryIndex(t *testing.T) {
	if !isIndexTitle("GLOSSARY & INDEX") {
		t.Error("isIndexTitle(GLOSSARY & INDEX) = false, want true")
	}
}

func TestDropGutenbergSections_removesProjectGutenbergBoilerplate(t *testing.T) {
	sections := []Section{
		{Title: "Gutemberg", Text: "The Project Gutenberg EBook of The Conquest of Bread, by Peter Kropotkin"},
		{Title: "CHAPTER I", Text: "Body of the chapter."},
		{Title: "License", Text: "End of Project Gutenberg's The Conquest of Bread, by Peter Kropotkin *** END OF THIS PROJECT GUTENBERG EBOOK THE CONQUEST OF BREAD ***"},
	}
	got := dropGutenbergSections(sections)
	if len(got) != 1 || got[0].Title != "CHAPTER I" {
		t.Fatalf("got %+v, want only CHAPTER I", got)
	}
}

func TestDropEmptySections_removesBlankText(t *testing.T) {
	sections := []Section{{Title: "Empty", Text: "   \n"}, {Title: "Body", Text: "Real text."}}
	got := dropEmptySections(sections)
	if len(got) != 1 || got[0].Title != "Body" {
		t.Fatalf("got %+v, want only Body", got)
	}
}

func TestIsFrontMatterTitle_matchesListOfFiguresAndLicense(t *testing.T) {
	for _, title := range []string{"List of Figures", "License", "Gutemberg"} {
		if !isFrontMatterTitle(title) {
			t.Errorf("isFrontMatterTitle(%q) = false, want true", title)
		}
	}
}

func TestSplitByUnnumberedTitles_leadIsNotDuplicated(t *testing.T) {
	paras := []string{
		"A long opening epigraph or preface line that belongs before the first chapter title.",
		"Another long opening paragraph establishing the context before chapter one begins in earnest.",
		"Still more introductory prose that should stay attached to the first chapter rather than vanish.",
		"First Chapter",
		longPara,
		longPara,
		"Second Chapter",
		longPara,
		longPara,
		"Third Chapter",
		longPara,
		longPara,
	}
	secs, ok := splitByUnnumberedTitles(paras)
	if !ok {
		t.Fatal("want split")
	}
	if len(secs) != 3 {
		t.Fatalf("sections = %d, want 3", len(secs))
	}
	for i := 1; i < len(secs); i++ {
		if secs[i].Title == secs[0].Title && secs[i].Text == secs[0].Text {
			t.Fatalf("section %d duplicates section 0 (%q)", i, secs[0].Title)
		}
	}
}

func TestStripEPUBTrailingTOCLinks_removesBoilerplateLinks(t *testing.T) {
	sections := []Section{
		{
			Title:      "Chapter 1",
			Text:       "Chapter body text. Table of Contents",
			Paragraphs: []string{"Chapter body text.", "Table of Contents"},
		},
		{
			Title:      "Notes",
			Text:       "A note. Chapter 1 | Table of Contents",
			Paragraphs: []string{"A note. Chapter 1 | Table of Contents"},
		},
		{Title: "Plain", Text: "No link here.", Paragraphs: []string{"No link here."}},
	}
	got := dropEPUBDotLeaderSections(sections)
	if len(got) != 3 {
		t.Fatalf("sections = %d, want 3", len(got))
	}
	if got[0].Text != "Chapter body text." || len(got[0].Paragraphs) != 1 {
		t.Fatalf("paragraph link survived: %+v", got[0])
	}
	if strings.Contains(got[1].Text, "Contents") {
		t.Fatalf("inline suffix survived: %q", got[1].Text)
	}
	if got[2].Text != "No link here." {
		t.Fatalf("plain section changed: %q", got[2].Text)
	}
}
