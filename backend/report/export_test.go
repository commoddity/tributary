package report

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestPrintHTMLEscapesAndLinks(t *testing.T) {
	r := sample()
	r.Summary = `<script>alert("x")</script>`
	page := r.PrintHTML()
	if strings.Contains(page, "<script>alert") {
		t.Fatal("summary was not escaped")
	}
	if !strings.Contains(page, "&lt;script&gt;") {
		t.Fatal("escaped summary is missing")
	}
	if !strings.Contains(page, `href="#footnote-1"`) || !strings.Contains(page, `id="footnote-1"`) {
		t.Fatal("footnote marker or target is missing")
	}
	if !strings.Contains(page, "@media print") {
		t.Fatal("no print stylesheet")
	}
	if !strings.Contains(page, "Partial report") == r.Partial {
		t.Fatal("partial notice does not match the flag")
	}
}

func TestPrintStylesheetReadability(t *testing.T) {
	page := sample().PrintHTML()
	for _, want := range []string{
		"font-size: 13pt",
		"line-height: 1.65",
		"@page",
		"break-after: avoid",
		"orphans: 3",
		"widows: 3",
		"break-inside: avoid",
		".endnotes",
		".mark",
		"h1 { font-size: 2rem",
		"h2 { font-size: 1.35rem",
		"h3 { font-size: 1.12rem",
	} {
		if !strings.Contains(page, want) {
			t.Fatalf("print stylesheet lacks %q", want)
		}
	}
	combined := sample()
	combined.Partial = false
	if !strings.Contains(combined.PrintHTML(), "@page") {
		t.Fatal("combined report does not share the print stylesheet")
	}
}

func TestReportNamesUnansweredSubQuestions(t *testing.T) {
	r := sample()
	r.Unanswered = []string{"What did independence change?"}
	md := r.Markdown()
	if !strings.Contains(md, "did not yield a usable passage") || !strings.Contains(md, "What did independence change?") {
		t.Fatalf("markdown does not name the unanswered question:\n%s", md)
	}
	if !strings.Contains(r.PrintHTML(), "did not yield a usable passage") {
		t.Fatal("print page does not name the unanswered question")
	}
	if _, err := r.EPUB(); err != nil {
		t.Fatal(err)
	}
}

func TestEPUBStructure(t *testing.T) {
	raw, err := sample().EPUB()
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	if len(zr.File) == 0 || zr.File[0].Name != "mimetype" {
		t.Fatalf("first entry = %q", zr.File[0].Name)
	}
	if zr.File[0].Method != zip.Store {
		t.Fatal("mimetype is compressed")
	}
	body := readEntry(t, zr, "mimetype")
	if body != "application/epub+zip" {
		t.Fatalf("mimetype = %q", body)
	}
	container := readEntry(t, zr, "META-INF/container.xml")
	if !strings.Contains(container, `full-path="OEBPS/content.opf"`) {
		t.Fatal("container does not point at the package")
	}
	opf := readEntry(t, zr, "OEBPS/content.opf")
	for _, want := range []string{"report.xhtml", "nav.xhtml", "style.css", "dcterms:modified", "dc:identifier"} {
		if !strings.Contains(opf, want) {
			t.Fatalf("package lacks %q", want)
		}
	}
	for _, name := range []string{"OEBPS/content.opf", "OEBPS/nav.xhtml", "OEBPS/report.xhtml"} {
		if err := wellFormed(readEntry(t, zr, name)); err != nil {
			t.Fatalf("%s is not well-formed: %v", name, err)
		}
	}
	page := readEntry(t, zr, "OEBPS/report.xhtml")
	if !strings.Contains(page, `id="ref-1" href="#note-1"`) || !strings.Contains(page, `id="note-1"`) {
		t.Fatal("endnote markers do not link")
	}
	if strings.Contains(page, ".[1]") {
		t.Fatalf("the marker was appended rather than placed:\n%s", page)
	}
	if !strings.Contains(page, "It named a relation <") {
		t.Fatalf("the marker is not in the sentence it supports:\n%s", page)
	}
	if !strings.Contains(page, `epub:type="backlink"`) {
		t.Fatal("no backlink")
	}
}

// TestPrintHTMLKeepsTheMarkerAfterItsClaim is the same guarantee for the print
// page: [n] in the prose becomes the page's endnote anchor where the writer put
// it, and nothing is appended.
func TestPrintHTMLKeepsTheMarkerAfterItsClaim(t *testing.T) {
	r := sample()
	r.Sections[0].Blocks = []Block{{Text: "The first claim [1]. The second claim [2].", Footnotes: []int{1, 2}}}
	page := r.PrintHTML()
	if !strings.Contains(page, `The first claim <a class="mark" href="#footnote-1">[1]</a>.`) {
		t.Fatalf("the first marker did not stay in its sentence:\n%s", page)
	}
	if !strings.Contains(page, `The second claim <a class="mark" href="#footnote-2">[2]</a>.`) {
		t.Fatalf("the second marker did not stay in its sentence:\n%s", page)
	}
}

func TestPrintHTMLCitesAContradictionWithoutOpeningASentence(t *testing.T) {
	r := sample()
	page := r.PrintHTML()
	if !strings.Contains(page, `<a class="mark" href="#footnote-1">[1]</a>. Against:`) {
		t.Fatalf("claim A's marker is not inside its sentence:\n%s", page)
	}
	if !strings.Contains(page, `It fell <a class="mark" href="#footnote-2">[2]</a>.`) {
		t.Fatalf("claim B's marker is not inside its sentence:\n%s", page)
	}
}

func TestEPUBIsDeterministic(t *testing.T) {
	first, err := sample().EPUB()
	if err != nil {
		t.Fatal(err)
	}
	second, err := sample().EPUB()
	if err != nil {
		t.Fatal(err)
	}
	firstOPF := readEntry(t, mustZip(t, first), "OEBPS/content.opf")
	secondOPF := readEntry(t, mustZip(t, second), "OEBPS/content.opf")
	if firstOPF != secondOPF {
		t.Fatal("package metadata differs between two renders")
	}
}

func readEntry(t *testing.T, zr *zip.Reader, name string) string {
	t.Helper()
	for _, file := range zr.File {
		if file.Name != name {
			continue
		}
		rc, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rc.Close() }()
		body, err := io.ReadAll(rc)
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	t.Fatalf("%s is not in the package", name)
	return ""
}

func mustZip(t *testing.T, raw []byte) *zip.Reader {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	return zr
}
