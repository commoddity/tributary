package evals_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// TestPublicIntakeSheetParses keeps the tracked template honest. The docs send a
// reader to it, so a heading the importer stopped recognising would leave them
// with a sheet that silently imports nothing.
func TestPublicIntakeSheetParses(t *testing.T) {
	assertBlankTemplateImportsNothing(t)
	assertExampleImportsTwoQuestions(t)
}

func assertBlankTemplateImportsNothing(t *testing.T) {
	t.Helper()
	path := filepath.Join("sample", "question-intake.md")
	questions, _, err := evals.ParseQuestionIntake(readSheet(t, path))

	if err == nil {
		t.Fatalf("%s is blank and must not import a question, got %d", path, len(questions))
	}
	if !strings.Contains(err.Error(), "no questions found") {
		t.Fatalf("%s: %v", path, err)
	}
}

func assertExampleImportsTwoQuestions(t *testing.T) {
	t.Helper()
	path := filepath.Join("sample", "question-intake.example.md")
	questions, problems, err := evals.ParseQuestionIntake(readSheet(t, path))
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if len(problems) != 0 {
		t.Errorf("%s: %v", path, problems)
	}
	if len(questions) != 2 {
		t.Fatalf("%s: imported %d questions, want 2", path, len(questions))
	}
	for _, q := range questions {
		if strings.TrimSpace(q.Question) == "" || strings.TrimSpace(q.Standard) == "" {
			t.Errorf("%s: a question is missing its text or its standard: %+v", path, q)
		}
	}

	set := evals.IntakeToSet("example", questions)
	if len(set.Questions) != 2 {
		t.Errorf("%s: set has %d questions, want 2", path, len(set.Questions))
	}
	if !set.JudgingOnly {
		t.Errorf("%s: an imported set must be judging-only", path)
	}
}

func readSheet(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return string(raw)
}
