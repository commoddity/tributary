package evals

import (
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

// fence is the triple-backtick delimiter the intake sheet uses. Building it rather than
// embedding it keeps this file's own string literals simple.
var fence = strings.Repeat("`", 3)

// intakeSheet builds a filled-in sheet in the shape question-intake.md asks for.
func intakeSheet() string {
	lines := []string{
		"# Questions for the research assistant",
		"",
		"Some instructions the parser must ignore.",
		"",
		"---",
		"",
		"## Question 1",
		"",
		"**Your question.**",
		"",
		fence,
		"why does the northern province still lag behind the south",
		fence,
		"",
		"**What a good answer would have to contain** for you to come away satisfied. Two or three",
		"sentences.",
		"",
		fence,
		"It has to name the mechanism rather than list causes. I would want it",
		"to say what it is measuring, and to distinguish what the sources argue from what is",
		"settled fact.",
		fence,
		"",
		"**Where you would look**, if you have an idea. A guess, not a requirement.",
		"",
		fence,
		"I would expect this in Marchetti, maybe Okonjo.",
		fence,
		"",
		"---",
		"",
		"## Question 2",
		"",
		"**Your question.**",
		"",
		fence,
		`What does "the reform" let you see that "the policy" does not?`,
		fence,
		"",
		"**What a good answer would have to contain.**",
		"",
		fence,
		"It should give the analytic content, not just the phrase, and name the cases it applies",
		"to.",
		fence,
		"",
		"## Question 3",
		"",
		"**Your question.**",
		"",
		fence,
		fence,
		"",
		"**What a good answer would have to contain.**",
		"",
		fence,
		fence,
		"",
		"## Anything else",
		"",
		fence,
		"I nearly asked about something I thought you would not have.",
		fence,
	}
	return strings.Join(lines, "\n")
}

// TestParseQuestionIntake_readsTheSheet is the whole contract: the person's question becomes
// the question, and their standard becomes the notes, in their own words.
func TestParseQuestionIntake_readsTheSheet(t *testing.T) {
	got, problems, err := ParseQuestionIntake(intakeSheet())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	// Two answered questions; the third is blank and must not be imported.
	if len(got) != 2 {
		t.Fatalf("got %d questions, want 2: %+v", len(got), got)
	}
	if !strings.Contains(got[0].Question, "northern province still lag") {
		t.Fatalf("question 1 is %q", got[0].Question)
	}
	if !strings.Contains(got[0].Standard, "name the mechanism") {
		t.Fatalf("question 1's standard is %q", got[0].Standard)
	}
	if !strings.Contains(got[0].Where, "Marchetti") {
		t.Fatalf("question 1's where is %q", got[0].Where)
	}
	if len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
}

// TestParseQuestionIntake_dropsABlankQuestion stops an empty row from becoming a question with
// no text, which would fail the set contract later with a misleading error.
func TestParseQuestionIntake_dropsABlankQuestion(t *testing.T) {
	got, _, err := ParseQuestionIntake(intakeSheet())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	for _, q := range got {
		if strings.TrimSpace(q.Question) == "" {
			t.Fatal("a blank question was imported")
		}
	}
}

// TestParseQuestionIntake_reportsAQuestionWithoutAStandard is the one thing it will not
// silently accept: notes are what the judge scores against, so a question without a standard
// would be scored against nothing and pass by default.
func TestParseQuestionIntake_reportsAQuestionWithoutAStandard(t *testing.T) {
	lines := []string{
		"## Question 1",
		"",
		"**Your question.**",
		"",
		fence,
		"Is there a real disagreement about the peasantry?",
		fence,
		"",
		"**What a good answer would have to contain.**",
		"",
		fence,
		fence,
	}
	got, problems, err := ParseQuestionIntake(strings.Join(lines, "\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d questions", len(got))
	}
	if len(problems) != 1 || !strings.Contains(problems[0], "no standard") {
		t.Fatalf("problems = %v, want one about a missing standard", problems)
	}
}

// TestParseQuestionIntake_isForgivingAboutProse keeps the parser usable by somebody who sends
// an email instead of the template: unfenced prose under a heading still counts.
func TestParseQuestionIntake_isForgivingAboutProse(t *testing.T) {
	sheet := strings.Join([]string{
		"**Your question.** Why does capital concentrate?",
		"",
		"**What a good answer would have to contain.** It should name the mechanism, not just the",
		"tendency.",
	}, "\n")
	got, _, err := ParseQuestionIntake(sheet)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d questions: %+v", len(got), got)
	}
	if !strings.Contains(got[0].Question, "capital concentrate") {
		t.Fatalf("question = %q", got[0].Question)
	}
	if !strings.Contains(got[0].Standard, "name the mechanism") {
		t.Fatalf("standard = %q", got[0].Standard)
	}
}

// TestIntakeToSet_isJudgingOnly is the decision that keeps a guess out of the answer key. The
// author's "where I would look" was written before seeing the corpus, so treating it as gold
// would decide in advance that the answer must be found there.
func TestIntakeToSet_isJudgingOnly(t *testing.T) {
	got, _, err := ParseQuestionIntake(intakeSheet())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	set := IntakeToSet("imported", got)

	if !set.JudgingOnly {
		t.Fatal("the imported set is not judging-only, so its questions would need gold")
	}
	for _, q := range set.Questions {
		if len(q.Gold) != 0 {
			t.Fatalf("%s has gold %v, but a guessed location is not an answer key", q.ID, q.Gold)
		}
		if strings.TrimSpace(q.Notes) == "" {
			t.Fatalf("%s has no notes", q.ID)
		}
	}
	// And it must actually load, which is the point of building a Set rather than a list.
	raw, merr := yaml.Marshal(set)
	if merr != nil {
		t.Fatalf("marshal: %v", merr)
	}
	if _, err := Parse(raw); err != nil {
		t.Fatalf("the imported set does not load: %v", err)
	}
}

// TestIntakeToSet_recordsTheGuessAsAGuess keeps the author's guessed location visible to a
// reader without the judge treating it as a requirement.
func TestIntakeToSet_recordsTheGuessAsAGuess(t *testing.T) {
	got, _, err := ParseQuestionIntake(intakeSheet())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	set := IntakeToSet("imported", got)

	notes := set.Questions[0].Notes
	if !strings.Contains(notes, "Marchetti") {
		t.Fatalf("the author's guess was dropped: %q", notes)
	}
	if !strings.Contains(notes, "guess") {
		t.Fatalf("the guess is not marked as one, so a judge may score against it: %q", notes)
	}
}

// TestParseQuestionIntake_ignoresProseThatStartsWithALabelWord is a trap the shipped template
// falls into: its closing note reads "Your questions will be used only to develop and evaluate
// the system…", which begins with the field label "Your question". Without a word boundary the
// parser imports the rest of that sentence as a question, and the import then fails validation
// with a message about a question nobody wrote.
func TestParseQuestionIntake_ignoresProseThatStartsWithALabelWord(t *testing.T) {
	sheet := strings.Join([]string{
		"**Your question.**",
		"",
		fence,
		"Why does capital concentrate?",
		fence,
		"",
		"**What a good answer would have to contain.**",
		"",
		fence,
		"It should name the mechanism, not just the tendency.",
		fence,
		"",
		"---",
		"",
		"Your questions will be used only to develop and evaluate the system, and will not be",
		"published with your name attached without asking you first.",
	}, "\n")
	got, _, err := ParseQuestionIntake(sheet)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d questions, want 1: %+v", len(got), got)
	}
	if strings.Contains(got[0].Question, "will be used only") {
		t.Fatalf("the closing note was imported as part of the question: %q", got[0].Question)
	}
}

// TestIntakeToSet_keepsTheAnythingElseNote stops the closing note from being discarded. It is
// often the clearest statement of what the tool cannot do, and the fields above have nowhere
// to put it.
func TestIntakeToSet_keepsTheAnythingElseNote(t *testing.T) {
	got, _, err := ParseQuestionIntake(intakeSheet())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	set := IntakeToSet("imported", got)
	if !strings.Contains(set.Description, "nearly asked about something") {
		t.Fatalf("the author's closing note was dropped: %q", set.Description)
	}
}

// TestParseQuestionIntake_readsTheFromLine keeps provenance. The web form writes "From: A Name"
// at the top, and a question written by a person is worth more than one written by whoever
// built the system — a set that cannot say who wrote them cannot make that distinction later.
func TestParseQuestionIntake_readsTheFromLine(t *testing.T) {
	sheet := strings.Join([]string{
		"# Questions for the research assistant",
		"",
		"From: Test Person",
		"",
		"## Question 1",
		"",
		"**Your question.**",
		"",
		fence,
		"Why does capital concentrate?",
		fence,
		"",
		"**What a good answer would have to contain.**",
		"",
		fence,
		"It should name the mechanism, not just the tendency.",
		fence,
	}, "\n")
	got, _, err := ParseQuestionIntake(sheet)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d questions", len(got))
	}
	if got[0].Author != "Test Person" {
		t.Fatalf("author is %q, want %q", got[0].Author, "Test Person")
	}
	// And it must reach the set, not be dropped on the way.
	set := IntakeToSet("imported", got)
	if !strings.Contains(set.Description, "Test Person") {
		t.Fatalf("the author was dropped from the set: %q", set.Description)
	}
	// The attribution line must not become a question.
	for _, q := range set.Questions {
		if strings.Contains(q.Question, "From:") {
			t.Fatalf("the attribution leaked into a question: %q", q.Question)
		}
	}
}

// TestIntakeToSet_skipsAQuestionWithNoStandard is the difference between one respondent's
// omission and a failed import.
//
// The set contract rejects empty notes for a good reason: the judge would score the question
// against nothing and it would pass by default. But a form collects several people's answers at
// once, and one person leaving one field blank must not stop everybody else's questions from
// being run. The parser reports the omission, so it is chased up rather than silently dropped.
func TestIntakeToSet_skipsAQuestionWithNoStandard(t *testing.T) {
	set := IntakeToSet("imported", []IntakeQuestion{
		{Question: "A complete one?", Standard: "It must do the thing."},
		{Question: "An incomplete one?", Standard: ""},
		{Question: "Another complete one?", Standard: "It must do the other thing."},
	})
	if len(set.Questions) != 2 {
		t.Fatalf("got %d questions, want the two with standards: %+v", len(set.Questions), set.Questions)
	}
	for _, q := range set.Questions {
		if strings.TrimSpace(q.Notes) == "" {
			t.Fatalf("%s was imported with empty notes", q.ID)
		}
	}
	raw, merr := yaml.Marshal(set)
	if merr != nil {
		t.Fatalf("marshal: %v", merr)
	}
	if _, err := Parse(raw); err != nil {
		t.Fatalf("the set does not load after skipping the incomplete question: %v", err)
	}
}

// TestQuestionSlug_isReadableAndUnique keeps ids findable in a review document, and stops two
// questions with the same opening words from colliding.
func TestQuestionSlug_isReadableAndUnique(t *testing.T) {
	first := questionSlug("Why does the northern province still lag?", 1)
	if !strings.Contains(first, "northern") {
		t.Fatalf("the slug %q carries no identifying word", first)
	}
	set := IntakeToSet("s", []IntakeQuestion{
		{Question: "Why does the northern province still lag?", Standard: "a"},
		{Question: "Why does the northern province still lag?", Standard: "b"},
	})
	if set.Questions[0].ID == set.Questions[1].ID {
		t.Fatalf("two questions share the id %q", set.Questions[0].ID)
	}
}
