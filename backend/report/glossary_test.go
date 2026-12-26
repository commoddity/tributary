package report

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func TestGlossaryEntryMarshalsWithWireNames(t *testing.T) {
	raw, err := json.Marshal(GlossaryEntry{Term: "FRELIMO", Definition: "The Mozambique Liberation Front."})
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"term":"FRELIMO","definition":"The Mozambique Liberation Front."}` {
		t.Fatalf("glossary json = %s", raw)
	}
	var got GlossaryEntry
	if err := json.Unmarshal([]byte(`{"Term":"FRELIMO","Definition":"The Mozambique Liberation Front."}`), &got); err != nil {
		t.Fatal(err)
	}
	if got.Term != "FRELIMO" || got.Definition != "The Mozambique Liberation Front." {
		t.Fatalf("legacy keys did not unmarshal: %+v", got)
	}
}

func TestGlossaryRendersBeforeSourcesInEveryFormat(t *testing.T) {
	r := sample()
	r.Glossary = []GlossaryEntry{
		{Term: "FRELIMO", Definition: "The Mozambique Liberation Front."},
		{Term: "RENAMO", Definition: "Mozambican National Resistance."},
	}
	md := r.Markdown()
	glossIdx := strings.Index(md, "## Glossary")
	sourcesIdx := strings.Index(md, "## Sources")
	if glossIdx < 0 || sourcesIdx < 0 || glossIdx > sourcesIdx {
		t.Fatalf("markdown glossary must precede sources:\n%s", md)
	}
	if !strings.Contains(md, "- **FRELIMO**: The Mozambique Liberation Front.") {
		t.Fatalf("markdown glossary entry missing:\n%s", md)
	}
	html := r.PrintHTML()
	ghIdx := strings.Index(html, "<h2>Glossary</h2>")
	shIdx := strings.Index(html, "<h2>Sources</h2>")
	if ghIdx < 0 || shIdx < 0 || ghIdx > shIdx {
		t.Fatalf("html glossary must precede sources:\n%s", html)
	}
	raw, err := r.EPUB()
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	epub := ""
	for _, file := range zr.File {
		if file.Name != "OEBPS/report.xhtml" {
			continue
		}
		rc, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		epub = string(body)
	}
	egIdx := strings.Index(epub, "<h2>Glossary</h2>")
	esIdx := strings.Index(epub, "<h2>Sources</h2>")
	if egIdx < 0 || esIdx < 0 || egIdx > esIdx {
		t.Fatalf("epub glossary must precede sources:\n%s", epub)
	}
}

func TestGlossaryIsAbsentWhenEmpty(t *testing.T) {
	r := sample()
	if strings.Contains(r.Markdown(), "## Glossary") {
		t.Fatalf("empty glossary rendered:\n%s", r.Markdown())
	}
	if strings.Contains(r.PrintHTML(), "<h2>Glossary</h2>") {
		t.Fatalf("empty glossary rendered in html")
	}
}

func TestCombineMergesGlossariesFirstSeenIgnoringCase(t *testing.T) {
	combined := Combine([]Turn{
		{Question: "First", Glossary: []GlossaryEntry{{Term: "FRELIMO", Definition: "plan one"}}},
		{Question: "Second", Glossary: []GlossaryEntry{
			{Term: "frelimo", Definition: "plan two"},
			{Term: "RENAMO", Definition: "plan two addition"},
		}},
	})
	if len(combined.Glossary) != 2 {
		t.Fatalf("glossary = %+v", combined.Glossary)
	}
	if combined.Glossary[0].Term != "FRELIMO" || combined.Glossary[0].Definition != "plan one" {
		t.Fatalf("first-seen entry changed: %+v", combined.Glossary[0])
	}
	if combined.Glossary[1].Term != "RENAMO" {
		t.Fatalf("second entry missing: %+v", combined.Glossary)
	}
}
