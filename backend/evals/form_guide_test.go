package evals_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// TestPublicFormTitlesParse pins the column titles the tracked form guide tells a
// person to create. The importer classifies columns by pattern, so a title the
// guide changes without the parser changing imports nothing, silently.
func TestPublicFormTitlesParse(t *testing.T) {
	guide := filepath.Join("sample", "question-form-fields.md")
	raw, err := os.ReadFile(guide)
	if err != nil {
		t.Fatalf("%s: %v", guide, err)
	}

	titles := tableTitles(string(raw))
	want := []string{
		"Email Address",
		"Your question 1",
		"What a good answer 1 would have to contain",
		"Where you would look 1",
		"Anything else",
	}
	for _, w := range want {
		if !contains(titles, w) {
			t.Fatalf("%s no longer names the column %q; the importer reads these titles", guide, w)
		}
	}

	row := []string{"reader@example.test", "What does the sample hold?", "Two works compared.", "The books.", "Nothing."}
	header := strings.Join(titles, ",")
	csv := header + "\n" + strings.Join(row, ",") + "\n"

	questions, problems, err := evals.ParseFormsCSV(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("import with the documented titles: %v", err)
	}
	if len(problems) != 0 {
		t.Errorf("problems: %v", problems)
	}
	if len(questions) != 1 {
		t.Fatalf("imported %d questions, want 1", len(questions))
	}
	if questions[0].Author != "reader@example.test" {
		t.Errorf("author = %q, want the email column", questions[0].Author)
	}
	if questions[0].Standard == "" {
		t.Error("the standard column was not read")
	}
}

// tableTitles returns the second column of every table row in a Markdown document,
// which is where the form guide puts the column title.
func tableTitles(doc string) []string {
	var out []string
	for _, line := range strings.Split(doc, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(line, "|")
		if len(cells) < 3 {
			continue
		}
		cell := strings.Trim(strings.TrimSpace(cells[2]), "`")
		if cell == "" || cell == "Title" || strings.HasPrefix(cell, "---") {
			continue
		}
		out = append(out, cell)
	}
	return out
}
