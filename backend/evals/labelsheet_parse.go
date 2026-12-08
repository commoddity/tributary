// Reading a filled-in labelling sheet back into labels.
//
// Without this the workflow stops one step short: a person fills in a Markdown sheet and
// then has to hand-write YAML before calibration can use it. That reintroduces the friction
// the sheet exists to remove, and hand-written YAML is where a question id gets mistyped and
// a verdict is compared against the wrong answer.
//
// The parser is deliberately strict in one direction: an unfinished verdict is reported as a
// problem and dropped, never defaulted. A blank line is a task still to do, and treating it
// as a pass would manufacture agreement nobody expressed.
package evals

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// labelLinePattern matches one verdict line in a filled sheet.
//
// The shape is written by LabelSheet and filled in by a person:
//
//   - Faithfulness: PASS — the reason
//   - Citation precision: FAIL - the reason
//
// Either dash is accepted: a person typing on a laptop may use a hyphen, and rejecting the
// sheet over a punctuation difference would be a worse failure than accepting it.
var labelLinePattern = regexp.MustCompile(`^\s*-\s*(.+?):\s*(PASS|FAIL|pass|fail)\s*(?:[—–-]\s*(.*))?$`)

// sheetHeadingPattern matches the answer heading LabelSheet writes: "## 3. some-id".
var sheetHeadingPattern = regexp.MustCompile(`^##\s+(\d+)\.\s+(\S+)\s*$`)

// ParseFilledSheet reads a completed sheet into labels.
//
// It returns the labels it could read, a list of problems for a caller to print, and an
// error only for input it cannot read at all. A partially filled sheet is not an error: it is
// a task in progress, and the problems say exactly which lines are still blank.
func ParseFilledSheet(sheet string) (Labels, []string, error) {
	labels := Labels{Source: SourceHuman}
	var problems []string

	var current *LabelledAnswer
	seen := make(map[string]bool)

	flush := func() {
		if current != nil && len(current.Verdicts) > 0 {
			labels.Answers = append(labels.Answers, *current)
		} else if current != nil {
			problems = append(problems, fmt.Sprintf("%s: no verdict recorded", current.QuestionID))
		}
		current = nil
	}

	for i, line := range strings.Split(sheet, "\n") {
		if m := sheetHeadingPattern.FindStringSubmatch(line); m != nil {
			flush()
			id := m[2]
			if seen[id] {
				problems = append(problems, fmt.Sprintf("%s: appears twice in the sheet", id))
			}
			seen[id] = true
			current = &LabelledAnswer{QuestionID: id}
			continue
		}
		if current == nil {
			continue
		}
		trimmed := strings.TrimSpace(line)
		// A verdict line still holding the placeholder is unfinished, not a verdict.
		if strings.Contains(trimmed, "PASS or FAIL") {
			problems = append(problems, fmt.Sprintf("%s line %d: still blank", current.QuestionID, i+1))
			continue
		}
		m := labelLinePattern.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		dim := dimensionByName(m[1])
		if dim == "" {
			problems = append(problems, fmt.Sprintf("%s line %d: unknown dimension %q", current.QuestionID, i+1, strings.TrimSpace(m[1])))
			continue
		}
		note := strings.TrimSpace(m[3])
		if note == "" {
			problems = append(problems, fmt.Sprintf("%s: %s has no reason, which is what makes the verdict comparable", current.QuestionID, DimensionLabel(dim)))
			continue
		}
		current.Verdicts = append(current.Verdicts, Verdict{
			Dimension: dim,
			Pass:      strings.EqualFold(m[2], "PASS"),
			Note:      note,
		})
	}
	flush()

	if len(labels.Answers) == 0 && len(problems) == 0 {
		return Labels{}, nil, fmt.Errorf("evals: no verdicts found; the sheet may be empty or in an unexpected shape")
	}
	sort.Strings(problems)
	return labels, problems, nil
}

// dimensionByName resolves a label written in a sheet back to its dimension.
//
// Comparison is case-insensitive and ignores surrounding punctuation, because the sheet is
// read by a person and "Faithfulness" and "faithfulness" are the same dimension.
func dimensionByName(label string) Dimension {
	want := strings.ToLower(strings.TrimSpace(strings.TrimRight(label, ": ")))
	// The established name in the literature for what this codebase stores as
	// sense_accuracy. A person told to score "terminological precision" must be able to
	// type that and be understood, rather than corrected into our internal name.
	if want == "terminological precision" {
		return DimSenseAccuracy
	}
	for _, d := range AllDimensions {
		if strings.ToLower(DimensionLabel(d)) == want || strings.ToLower(string(d)) == want {
			return d
		}
	}
	return ""
}
