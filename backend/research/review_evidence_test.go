package research

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

// reviewTail closes both the quote and the passage, past the 240-rune footnote clip.
const reviewTail = "and that is why the deadline the draft reports as a single date was in fact missed by two years."

func longQuote() string {
	return "The conference fixed a deadline, and the movement then missed it by two years, " +
		strings.Repeat("which the record states plainly in the following pages, ", 6) + reviewTail
}

const reviewPassage = "The Cairo conference set a deadline that the movement then missed by two years, " +
	reviewTail

func reviewPromptGiven(t *testing.T) (string, error) {
	t.Helper()
	mdl := &scriptModel{repeat: `{"unsupported":[],"gaps":[]}`, keepAllPrompts: true}
	quote := longQuote()
	rep := report.Report{
		Question: "q",
		Sources:  []report.Source{{ChunkID: 3901, Title: "A Work", Quote: quote, N: 1}},
		Sections: []report.Section{{Title: "One", Blocks: []report.Block{{Text: "It slipped [1].", Footnotes: []int{1}}}}},
	}
	deps := WriteDeps{
		Model: mdl, Loader: prompts.Loader{},
		Store: &reviewStore{rep: rep, rows: []store.EvidenceRow{{
			ChunkID: 3901, DocumentID: 4, Quote: quote, Title: "A Work", SourceName: "A Shelf",
		}}},
		PassageText: func(context.Context, int64) (string, bool) { return reviewPassage, true },
	}
	job := store.ResearchJob{ID: uuid.MustParse("44444444-4444-4444-4444-444444444444"), Question: "q"}
	if _, err := Review(context.Background(), job, Plan{SubQuestions: []SubQuestion{{ID: "sq1", Text: "q"}}}, rep, deps); err != nil {
		return "", err
	}
	if len(mdl.allPrompts) != 1 {
		t.Fatalf("the reviewer was called %d times, want one", len(mdl.allPrompts))
	}
	return mdl.allPrompts[0], nil
}

func TestReviewIsGivenTheEvidenceNotTheMarkdown(t *testing.T) {
	prompt, err := reviewPromptGiven(t)
	if err != nil {
		t.Fatalf("Review: %v", err)
	}
	if !strings.Contains(prompt, "It slipped [1].") {
		t.Fatalf("the review prompt no longer carries the draft it reviews:\n%s", prompt)
	}
	if !strings.Contains(prompt, reviewTail) {
		t.Fatalf("the review prompt clips the quote, so the reviewer cannot check the claim:\n%s", prompt)
	}
	if !strings.Contains(prompt, "[3901]") {
		t.Fatalf("the review prompt carries no numbered evidence block:\n%s", prompt)
	}
}

func TestReviewPromptNamesTheEvidence(t *testing.T) {
	text, err := prompts.Loader{}.Text(reviewPromptFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"followed by the evidence", "temporal mismatch", "asserted causal or relational link", "restates a\npassage's argument", "stated sequence or ordering"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the review prompt does not mention %q:\n%s", want, text)
		}
	}
}

func TestReviewPromptName(t *testing.T) {
	version, err := prompts.Loader{}.Version(reviewPromptFile)
	if err != nil {
		t.Fatal(err)
	}
	if version != "v13" {
		t.Fatalf("review prompt version = %q, want v13", version)
	}
}
