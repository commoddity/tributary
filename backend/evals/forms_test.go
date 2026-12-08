package evals

import (
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

// The fixtures below deliberately use invented vocabulary.
//
// A test fixture that names real authors, works or topics is a defect whether or not the
// fixture-term scan happens to know the words: the repo's tests must not depend on what any
// particular corpus contains, or the tests start testing the corpus rather than the parser. See
// `.cursor/rules/private-material.mdc` and scripts/check-fixture-terms.sh.
const (
	subjectA  = "Why does the northern province still lag behind the south?"
	subjectB  = "Is there a real disagreement about which farmers the reform was for?"
	standardA = "It has to name the mechanism rather than list causes. I want to check any " +
		"figure in the passage it cites."
	standardB = "It must say whether the disagreement is substantive or whether the two positions " +
		"answer different questions."
	locationA = "Marchetti, maybe Okonjo."
	locationB = "Two names I would guess at."
	asideNote = "I held back a question about something I assumed you would not have."
)

// formsCSV is a form export in the shape a hand-built form actually produces: a timestamp, an
// email, then several questions each with a standard and an optional location.
//
// The multi-line answers matter. A paragraph answer contains commas and newlines, which a naive
// line split would destroy, and the quotes around a field containing a quote are doubled.
var formsCSV = `Timestamp,Email Address,Your question 1,What a good answer 1 would have to contain,Where you would look 1,Your question 2,What a good answer 2 would have to contain,Where you would look 2
2026/12/08 9:14:22,a@example.org,"` + subjectA + `","` + standardA + `","` + locationA + `",,
2026/12/08 9:31:05,b@example.org,"` + subjectB + `","` + standardB + `",,"What does ""the reform"" let you see that ""the policy"" does not?","It should give the analytic content, not just the phrase, and name the cases it applies to.",Two more names
`

// TestParseFormsCSV_readsOneRowPerRespondent is the basic shape: every question column becomes a
// question, with its standard and its author.
func TestParseFormsCSV_readsOneRowPerRespondent(t *testing.T) {
	got, problems, err := ParseFormsCSV(strings.NewReader(formsCSV))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	// One question from row 1, two from row 2.
	if len(got) != 3 {
		t.Fatalf("got %d questions, want 3: %+v", len(got), got)
	}
	if len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
	if !strings.Contains(got[0].Question, "northern province") {
		t.Fatalf("question 1 is %q", got[0].Question)
	}
	if !strings.Contains(got[0].Standard, "name the mechanism") {
		t.Fatalf("question 1's standard is %q", got[0].Standard)
	}
	if got[0].Author != "a@example.org" {
		t.Fatalf("question 1's author is %q", got[0].Author)
	}
	if !strings.Contains(got[0].Where, "Marchetti") {
		t.Fatalf("question 1's where is %q", got[0].Where)
	}
}

// TestParseFormsCSV_handlesAMultiLineAnswer is the case a naive implementation loses: Forms
// quotes a paragraph answer containing newlines and commas, and it must arrive whole.
func TestParseFormsCSV_handlesAMultiLineAnswer(t *testing.T) {
	sheet := strings.Join([]string{
		`Email Address,Your question 1,What a good answer 1 would have to contain`,
		`a@example.org,"A question about something, with a comma in it?","First it must do one thing.`,
		`Then it must do another thing,`,
		`and a third."`,
	}, "\n")
	got, _, err := ParseFormsCSV(strings.NewReader(sheet))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d questions", len(got))
	}
	if !strings.Contains(got[0].Standard, "third.") {
		t.Fatalf("the multi-line standard was truncated: %q", got[0].Standard)
	}
	if !strings.Contains(got[0].Question, "comma in it") {
		t.Fatalf("the comma-bearing question was mangled: %q", got[0].Question)
	}
}

// TestParseFormsCSV_reportsAQuestionWithoutAStandard is the one thing it will not silently
// accept: notes are what the judge scores against, so a question without one would be scored
// against nothing and pass by default.
func TestParseFormsCSV_reportsAQuestionWithoutAStandard(t *testing.T) {
	sheet := strings.Join([]string{
		`Email Address,Your question 1,What a good answer 1 would have to contain`,
		`a@example.org,Why does the machine stall under load?,`,
	}, "\n")
	got, problems, err := ParseFormsCSV(strings.NewReader(sheet))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d questions", len(got))
	}
	if len(problems) != 1 || !strings.Contains(problems[0], "no standard") {
		t.Fatalf("problems = %v, want one about a missing standard", problems)
	}
	// The problem must name the spreadsheet row a person can find, counting the header, and
	// say who submitted it so the omission can be chased up rather than guessed at.
	if !strings.Contains(problems[0], "row 2") {
		t.Fatalf("the problem does not name the row: %v", problems[0])
	}
	if !strings.Contains(problems[0], "a@example.org") {
		t.Fatalf("the problem does not name the respondent: %v", problems[0])
	}
}

// TestParseFormsCSV_survivesARaggedRow stops one respondent who skipped everything from
// failing the import for everybody else. A form CSV has short rows whenever somebody skips a
// question, and a short row is blank answers rather than an error.
func TestParseFormsCSV_survivesARaggedRow(t *testing.T) {
	sheet := strings.Join([]string{
		`Email Address,Your question 1,What a good answer 1 would have to contain`,
		`sparse@example.org`,
		`b@example.org,Why does the machine stall under load?,It should name the mechanism.`,
	}, "\n")
	got, _, err := ParseFormsCSV(strings.NewReader(sheet))
	if err != nil {
		t.Fatalf("a ragged row failed the import: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d questions, want the one complete row", len(got))
	}
	if got[0].Author != "b@example.org" {
		t.Fatalf("author is %q", got[0].Author)
	}
}

// TestParseFormsCSV_slotNumbersFromTheTitle keeps a form whose titles carry numbers working even
// when a column is missing, because the number is what groups a question with its standard.
func TestParseFormsCSV_slotNumbersFromTheTitle(t *testing.T) {
	sheet := strings.Join([]string{
		`Name,Question 1,Standard for question 1,Question 3,Standard for question 3`,
		`A Person,First question?,First standard.,Third question?,Third standard.`,
	}, "\n")
	got, _, err := ParseFormsCSV(strings.NewReader(sheet))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d questions, want 2: %+v", len(got), got)
	}
	if got[0].Standard != "First standard." {
		t.Fatalf("question 1 paired with %q", got[0].Standard)
	}
	if got[1].Standard != "Third standard." {
		t.Fatalf("question 3 paired with %q", got[1].Standard)
	}
	if got[0].Author != "A Person" {
		t.Fatalf("author is %q", got[0].Author)
	}
}

// TestParseFormsCSV_stripsTheByteOrderMark is a real failure mode: Google Sheets writes a UTF-8
// BOM, and leaving it on the first header makes that column unrecognisable.
func TestParseFormsCSV_stripsTheByteOrderMark(t *testing.T) {
	sheet := "\ufeff" + strings.Join([]string{
		`Email Address,Your question 1,What a good answer 1 would have to contain`,
		`a@example.org,Why does the machine stall under load?,It should name the mechanism.`,
	}, "\n")
	got, _, err := ParseFormsCSV(strings.NewReader(sheet))
	if err != nil {
		t.Fatalf("parse with a BOM: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d questions", len(got))
	}
	if got[0].Author != "a@example.org" {
		t.Fatalf("the email column was not recognised past the BOM: %q", got[0].Author)
	}
}

// TestParseFormsCSV_keepsTheAnythingElseColumn stops the closing free-text field from being
// dropped. It is often the clearest statement of what the tool cannot do, and unlike the
// per-question fields it belongs to the whole submission.
func TestParseFormsCSV_keepsTheAnythingElseColumn(t *testing.T) {
	sheet := strings.Join([]string{
		`Email Address,Your question 1,What a good answer 1 would have to contain,Anything else`,
		`a@example.org,Why does the machine stall under load?,It should name the mechanism.,` +
			`"` + asideNote + `"`,
	}, "\n")
	got, _, err := ParseFormsCSV(strings.NewReader(sheet))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d questions", len(got))
	}
	if !strings.Contains(got[0].Else, "held back") {
		t.Fatalf("the Anything else column was dropped: %+v", got[0])
	}
	// And it must reach the set, where IntakeToSet lifts it into the description.
	set := IntakeToSet("imported", got)
	if !strings.Contains(set.Description, "held back") {
		t.Fatalf("the note did not reach the set description: %q", set.Description)
	}
}

// TestParseFormsCSV_needsAQuestionColumn catches the ordinary mistake of uploading the wrong
// sheet, with a message that says what a header should look like.
func TestParseFormsCSV_needsAQuestionColumn(t *testing.T) {
	sheet := strings.Join([]string{
		`Timestamp,Score,Notes`,
		`2026/12/08,7,looks fine`,
	}, "\n")
	if _, _, err := ParseFormsCSV(strings.NewReader(sheet)); err == nil {
		t.Fatal("a CSV with no question column was accepted")
	} else if !strings.Contains(err.Error(), "Question") {
		t.Fatalf("the error does not say what a header should contain: %v", err)
	}
}

// TestIntakeToSet_keepsEveryAuthor records who wrote each question. A form collects several
// people's questions at once, and a set that cannot say who wrote them cannot credit them or
// ask a follow-up.
func TestIntakeToSet_keepsEveryAuthor(t *testing.T) {
	got, _, err := ParseFormsCSV(strings.NewReader(formsCSV))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	set := IntakeToSet("imported", got)
	if !strings.Contains(set.Description, "a@example.org") {
		t.Fatalf("the first author was dropped: %q", set.Description)
	}
	if !strings.Contains(set.Description, "b@example.org") {
		t.Fatalf("the second author was dropped: %q", set.Description)
	}
	// And the set must load, which is the point of building a Set rather than a list.
	raw, merr := yaml.Marshal(set)
	if merr != nil {
		t.Fatalf("marshal: %v", merr)
	}
	if _, err := Parse(raw); err != nil {
		t.Fatalf("the imported set does not load: %v", err)
	}
}
