package skills

import (
	"bytes"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadFileCases(t *testing.T) {
	valid := "---\nname: field-notes\ndescription: Read the section around a match.\nwhen_to_use: A question needs more than one sentence.\n---\nState the concepts before searching.\n"
	tests := []struct {
		name string
		body string
		err  string
	}{
		{name: "valid", body: valid},
		{name: "missing name", body: "---\ndescription: d\nwhen_to_use: w\n---\nBody.\n", err: "name"},
		{name: "blank name", body: "---\nname: \"  \"\ndescription: d\nwhen_to_use: w\n---\nBody.\n", err: "name"},
		{name: "missing description", body: "---\nname: n\nwhen_to_use: w\n---\nBody.\n", err: "description"},
		{name: "blank when", body: "---\nname: n\ndescription: d\nwhen_to_use: \" \"\n---\nBody.\n", err: "when_to_use"},
		{name: "empty body", body: "---\nname: n\ndescription: d\nwhen_to_use: w\n---\n\n", err: "body"},
		{name: "no front matter", body: "name: n\n", err: "front matter"},
		{name: "malformed", body: "---\nname: [\n---\nBody.\n", err: "front matter"},
		{name: "unknown key", body: "---\nname: n\ndescription: d\nwhen_to_use: w\nextra: 1\n---\nBody.\n", err: "extra"},
		{name: "glossary list", body: "---\nname: n\ndescription: d\nwhen_to_use: w\nglossary:\n  - term\n---\nBody.\n", err: "glossary"},
		{name: "empty term", body: "---\nname: n\ndescription: d\nwhen_to_use: w\nglossary:\n  \"\": sense\n---\nBody.\n", err: "glossary"},
		{name: "empty sense", body: "---\nname: n\ndescription: d\nwhen_to_use: w\nglossary:\n  term: \"\"\n---\nBody.\n", err: "glossary"},
		{name: "oversize", body: valid + strings.Repeat("a", maxFileBytes), err: "64"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "note.md")
			if err := os.WriteFile(path, []byte(tt.body), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := Load([]string{dir})
			if tt.err == "" {
				if err != nil {
					t.Fatalf("Load: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.err) || !strings.Contains(err.Error(), "note.md") {
				t.Fatalf("err = %v, want it to name note.md and %q", err, tt.err)
			}
		})
	}
}

func TestLoadIgnoresSubdirsAndOtherNames(t *testing.T) {
	dir := t.TempDir()
	writeMethod(t, filepath.Join(dir, "kept.md"), "field-notes", "Kept.", nil)
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0o700); err != nil {
		t.Fatal(err)
	}
	writeMethod(t, filepath.Join(dir, "nested", "hidden.md"), "hidden-method", "Hidden.", nil)
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	cat, err := Load([]string{dir})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if _, err := cat.Get("hidden-method"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("hidden Get err = %v", err)
	}
	got, err := cat.Get("field-notes")
	if err != nil || got.Description != "Kept." {
		t.Fatalf("field-notes = %+v %v", got, err)
	}
}

func TestLoadOperatorOverridesShippedAndRejectsTwoOperators(t *testing.T) {
	dir := t.TempDir()
	writeMethod(t, filepath.Join(dir, "mine.md"), "build-a-timeline", "Operator timeline.", nil)
	cat, err := Load([]string{dir})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	got, err := cat.Get("build-a-timeline")
	if err != nil || got.Description != "Operator timeline." {
		t.Fatalf("override = %+v %v", got, err)
	}
	if cat.OperatorCount() != 1 {
		t.Fatalf("operator count = %d", cat.OperatorCount())
	}

	other := t.TempDir()
	writeMethod(t, filepath.Join(dir, "a.md"), "shared-name", "First.", nil)
	writeMethod(t, filepath.Join(other, "b.md"), "shared-name", "Second.", nil)
	_, err = Load([]string{dir, other})
	if err == nil || !strings.Contains(err.Error(), "shared-name") {
		t.Fatalf("err = %v, want both operator files named", err)
	}
}

func TestLoadMissingDirectory(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent")
	_, err := Load([]string{missing})
	if err == nil || !strings.Contains(err.Error(), missing) {
		t.Fatalf("err = %v, want the missing path", err)
	}
}

func TestLoadSortsAndRejectsUnknownName(t *testing.T) {
	dir := t.TempDir()
	writeMethod(t, filepath.Join(dir, "z.md"), "zebra-notes", "Z.", nil)
	writeMethod(t, filepath.Join(dir, "a.md"), "apple-notes", "A.", nil)
	cat, err := Load([]string{dir})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	names := cat.List()
	prev := ""
	for _, s := range names {
		if s.Name < prev {
			t.Fatalf("names not sorted: %v", names)
		}
		prev = s.Name
	}
	if _, err := cat.Get("no-such-method"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get err = %v", err)
	}
}

func TestLoadEmbeddedExamples(t *testing.T) {
	cat, err := Load(nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, name := range []string{"build-a-timeline", "compare-sources", "literature-review", "simple-retrieval"} {
		got, err := cat.Get(name)
		if err != nil || strings.TrimSpace(got.Body) == "" || got.Description == "" || got.WhenToUse == "" {
			t.Fatalf("%s = %+v %v", name, got, err)
		}
	}
	lit, err := cat.Get("literature-review")
	if err != nil {
		t.Fatal(err)
	}
	if lit.Glossary["source"] == "" {
		t.Fatalf("glossary = %v", lit.Glossary)
	}
	if _, err := cat.Get("build-a-timeline"); err != nil {
		t.Fatal(err)
	}
	plain, err := cat.Get("compare-sources")
	if err != nil || len(plain.Glossary) != 0 {
		t.Fatalf("compare-sources glossary = %v %v", plain.Glossary, err)
	}
	if cat.EmbeddedCount() != 4 || cat.OperatorCount() != 0 {
		t.Fatalf("counts embedded=%d operator=%d", cat.EmbeddedCount(), cat.OperatorCount())
	}
}

func TestLogLoadedCountsSources(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	cat, err := Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	LogLoaded(log, cat)
	text := buf.String()
	for _, want := range []string{`"msg":"methods_loaded"`, `"outcome":"loaded"`, `"embedded":4`, `"operator":0`} {
		if !strings.Contains(text, want) {
			t.Fatalf("log %s missing %s", text, want)
		}
	}
	if strings.Contains(text, "State the concepts") || strings.Contains(text, "literature-review") {
		t.Fatalf("log included a method body or name: %s", text)
	}
}

func writeMethod(t *testing.T, path, name, description string, glossary map[string]string) {
	t.Helper()
	var b strings.Builder
	b.WriteString("---\nname: ")
	b.WriteString(name)
	b.WriteString("\ndescription: ")
	b.WriteString(description)
	b.WriteString("\nwhen_to_use: When this method fits.\n")
	if glossary != nil {
		b.WriteString("glossary:\n")
		for k, v := range glossary {
			b.WriteString("  ")
			b.WriteString(k)
			b.WriteString(": ")
			b.WriteString(v)
			b.WriteString("\n")
		}
	}
	b.WriteString("---\nRead the section, then cite it.\n")
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
