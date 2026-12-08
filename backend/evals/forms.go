// Importing questions from a hosted form's CSV export.
//
// A Google Form or any other form service exports one row per respondent, with the question
// titles as column headers. That is a different shape from the markdown intake sheet in
// intake.go, and the difference matters: a sheet holds one person's questions, while a CSV
// holds every respondent's, so a row has to become several questions and the author has to
// travel with each one.
//
// The header matching is deliberately loose. A form built by hand will produce titles like
// "Question 1", "Question 2", "Question 10" — and Google appends nothing useful when a title
// repeats — so positional guessing is more reliable than exact matching. What the importer
// insists on is the grouping: a question with no standard is reported as a problem rather than
// imported, because notes are what the judge scores against and a question scored against
// nothing passes by default.
package evals

import (
	"encoding/csv"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// formColumn classes name what a CSV column holds.
type formColumn int

const (
	colIgnored formColumn = iota
	colAuthor
	colQuestion
	colStandard
	colWhere
	colElse
)

// formHeader is one classified column.
type formHeader struct {
	index int
	class formColumn
	// slot groups a question with its standard and its guessed location. Two columns in
	// the same slot belong to the same question.
	slot int
}

var (
	// trailingNumber captures a slot number from a column title: "Question 2" → 2.
	trailingNumber = regexp.MustCompile(`(\d+)\s*$`)

	formAuthorPattern   = regexp.MustCompile(`(?i)^\s*(your )?name\b|^\s*email\b|^\s*who\b`)
	formQuestionPattern = regexp.MustCompile(`(?i)\bquestion\b`)
	formStandardPattern = regexp.MustCompile(`(?i)\b(good answer|standard|contain)\b`)
	formWherePattern    = regexp.MustCompile(`(?i)\b(where|look|expect)\b`)
	// The closing free-text field. Matched before the question pattern, because "Anything
	// else" says nothing about questions and would otherwise fall through to ignored.
	formElsePattern = regexp.MustCompile(`(?i)\banything else\b|^\s*(other|comments)\b`)
)

// ParseFormsCSV reads a form service's CSV export into questions.
//
// Each row is one respondent and may carry several questions. The email column, when the form
// collected one, becomes the author identity; a free-text name column is used instead when
// there is no email.
func ParseFormsCSV(r io.Reader) ([]IntakeQuestion, []string, error) {
	cr := csv.NewReader(r)
	// Forms exports quote anything containing a comma or newline, and a multi-line answer is
	// a normal thing for a paragraph box. FieldsPerRecord is left at -1 so a malformed row
	// does not abort the whole import.
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true

	rows, err := cr.ReadAll()
	if err != nil {
		return nil, nil, fmt.Errorf("evals: read form CSV: %w", err)
	}
	if len(rows) == 0 {
		return nil, nil, fmt.Errorf("evals: the CSV is empty")
	}
	// A Google Sheets export begins with a UTF-8 byte-order mark, which would otherwise make
	// the first header "\ufeffTimestamp" and the first column unrecognisable.
	if len(rows[0]) > 0 {
		rows[0][0] = strings.TrimPrefix(rows[0][0], "\ufeff")
	}

	headers := classifyFormHeaders(rows[0])
	if !anyClass(headers, colQuestion) {
		return nil, nil, fmt.Errorf("evals: no column looks like a question; the header row should " +
			"contain titles such as \"Question 1\"")
	}

	var out []IntakeQuestion
	var problems []string

	for rowIndex, row := range rows[1:] {
		// Forms numbers its data rows after the header; report the number a person would
		// see in the spreadsheet, which includes the header as row 1.
		spreadsheetRow := rowIndex + 2

		// An email is the better identity when the form collected one, because it is
		// unique and stable; a free-text name is the fallback. Collected rather than
		// concatenated so a respondent who typed a name and an email is one author, not two.
		email, name := "", ""
		for _, h := range headers {
			if h.class != colAuthor {
				continue
			}
			v := fieldAt(row, h.index)
			if v == "" {
				continue
			}
			if strings.Contains(v, "@") {
				if email == "" {
					email = v
				}
			} else if name == "" {
				name = v
			}
		}
		author := email
		if author == "" {
			author = name
		}

		// The closing free-text field belongs to the respondent, not to one question, so it
		// rides on the last question that row contributed. IntakeToSet lifts every Else into
		// the set's description, where a note about the whole submission belongs.
		elseText := ""
		for _, h := range headers {
			if h.class != colElse {
				continue
			}
			if v := fieldAt(row, h.index); v != "" {
				elseText = v
				break
			}
		}

		type slotText struct{ question, standard, where string }
		slots := make(map[int]*slotText, 5)
		for _, h := range headers {
			switch h.class {
			case colQuestion, colStandard, colWhere:
			default:
				continue
			}
			v := fieldAt(row, h.index)
			if v == "" {
				continue
			}
			s, ok := slots[h.slot]
			if !ok {
				s = &slotText{}
				slots[h.slot] = s
			}
			switch h.class {
			case colQuestion:
				s.question = v
			case colStandard:
				s.standard = v
			case colWhere:
				s.where = v
			}
		}

		// A slot with no question but a standard is somebody's stray text, not a question.
		// A slot with a question and no standard is reported: it is the one thing the
		// importer will not silently accept.
		slotNumbers := make([]int, 0, len(slots))
		for n := range slots {
			slotNumbers = append(slotNumbers, n)
		}
		sort.Ints(slotNumbers)

		for _, n := range slotNumbers {
			s := slots[n]
			if s.question == "" {
				continue
			}
			if s.standard == "" {
				who := author
				if who == "" {
					who = "an unnamed respondent"
				}
				problems = append(problems, fmt.Sprintf(
					"row %d, question %d (%s): no standard recorded, from %s",
					spreadsheetRow, n, truncateQuestion(s.question), who))
			}
			out = append(out, IntakeQuestion{
				Question: s.question,
				Standard: s.standard,
				Where:    s.where,
				Author:   author,
			})
		}
		if elseText != "" && len(out) > 0 && out[len(out)-1].Author == author {
			// Only when this row actually contributed a question: a note with no question is
			// not a submission, and attaching it to the previous respondent's question would
			// misattribute it.
			out[len(out)-1].Else = elseText
		}
	}

	if len(out) == 0 {
		return nil, problems, fmt.Errorf("evals: no questions found in the CSV; every question column was empty")
	}
	sort.Strings(problems)
	return out, problems, nil
}

// classifyFormHeaders works out what each column holds.
//
// Slot numbering is positional where the title carries no number: the nth question column is
// slot n, and the nth standard column is slot n. That is what a hand-built form actually
// produces, and it survives a respondent adding a question the operator did not plan for.
func classifyFormHeaders(header []string) []formHeader {
	out := make([]formHeader, 0, len(header))
	questionN, standardN, whereN := 0, 0, 0

	for i, raw := range header {
		title := strings.TrimSpace(raw)
		if title == "" {
			continue
		}
		explicit := 0
		if m := trailingNumber.FindStringSubmatch(title); m != nil {
			if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
				explicit = n
			}
		}

		switch {
		// The closing free-text field is matched first: "Anything else" names no question and
		// would otherwise fall through to ignored, dropping the note that is often the
		// clearest statement of what the tool cannot do.
		case formElsePattern.MatchString(title):
			out = append(out, formHeader{index: i, class: colElse})
		// The standard test runs before the question test because "What a good answer would
		// have to contain" contains no "question" but a title like "Question 2 standard" does;
		// ordering by specificity keeps the classification stable.
		case formStandardPattern.MatchString(title):
			standardN++
			slot := explicit
			if slot == 0 {
				slot = standardN
			}
			out = append(out, formHeader{index: i, class: colStandard, slot: slot})
		case formWherePattern.MatchString(title):
			whereN++
			slot := explicit
			if slot == 0 {
				slot = whereN
			}
			out = append(out, formHeader{index: i, class: colWhere, slot: slot})
		case formQuestionPattern.MatchString(title):
			questionN++
			slot := explicit
			if slot == 0 {
				slot = questionN
			}
			out = append(out, formHeader{index: i, class: colQuestion, slot: slot})
		case formAuthorPattern.MatchString(title):
			out = append(out, formHeader{index: i, class: colAuthor})
		default:
			out = append(out, formHeader{index: i, class: colIgnored})
		}
	}
	return out
}

// fieldAt returns a trimmed cell, or empty when the row is short.
//
// A form CSV can carry ragged rows when a respondent skips questions, and an index past the end
// is a blank answer rather than an error.
func fieldAt(row []string, i int) string {
	if i < 0 || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

// anyClass reports whether any column has this class.
func anyClass(headers []formHeader, c formColumn) bool {
	for _, h := range headers {
		if h.class == c {
			return true
		}
	}
	return false
}
