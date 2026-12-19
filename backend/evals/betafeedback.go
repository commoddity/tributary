// Parsing free-form beta-tester feedback into the research-quality finding shape.
package evals

import (
	"fmt"
	"regexp"
	"strings"
)

// BetaFinding is one tester-reported flaw in the same shape the automated report uses.
type BetaFinding struct {
	Method         string
	Question       string
	PoolID         string
	Class          string
	Evidence       string
	TesterWords    string
	ApprovalStatus string
}

// BetaFeedbackReport is a tester's report header plus its findings.
type BetaFeedbackReport struct {
	Method   string
	Question string
	PoolID   string
	Findings []BetaFinding
}

var betaFindingClasses = map[string]bool{
	"failing_check":                  true,
	"unsupported_claim":              true,
	"uncited_claim":                  true,
	"inconsistency":                  true,
	"shape_coverage_error":           true,
	"unanswered_subquestion_or_work": true,
	"citation_support_failure":       true,
}

var (
	betaFindingHeading = regexp.MustCompile(`(?i)^#{2,4}\s+finding\b`)
	betaLabelLine      = regexp.MustCompile(`^\s*\*\*([^*]+)\.\*\*\s*(.*)$`)
	betaBulletLine     = regexp.MustCompile(`^\s*-\s+\*\*([^*]+)\*\*\s*:\s*(.*)$`)
)

// Valid reports whether a finding carries a known class and its required evidence.
func (f BetaFinding) Valid() error {
	var problems []string
	if strings.TrimSpace(f.Class) == "" {
		problems = append(problems, "class is required")
	} else if !betaFindingClasses[f.Class] {
		problems = append(problems, fmt.Sprintf("unknown class %q", f.Class))
	}
	if strings.TrimSpace(f.Method) == "" {
		problems = append(problems, "method is required")
	}
	if strings.TrimSpace(f.Question) == "" {
		problems = append(problems, "question is required")
	}
	if strings.TrimSpace(f.Evidence) == "" {
		problems = append(problems, "cited evidence is empty")
	}
	if strings.TrimSpace(f.TesterWords) == "" {
		problems = append(problems, "tester's words are empty")
	}
	if !validBetaStatus(f.ApprovalStatus) {
		problems = append(problems, fmt.Sprintf("approval status %q is not pending, approved or rejected", f.ApprovalStatus))
	}
	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("%s", strings.Join(problems, "; "))
}

func validBetaStatus(s string) bool {
	switch strings.TrimSpace(s) {
	case "", "pending", "approved", "rejected":
		return true
	default:
		return false
	}
}

// FindingClass reports whether name is one of the seven report finding classes.
func FindingClass(name string) bool { return betaFindingClasses[strings.TrimSpace(name)] }

// ParseBetaFeedback reads a filled beta-feedback template into a report and its problems.
// It accepts both the per-field **Label.** fenced blocks and the rendered report bullet
// shape RenderBetaFeedback emits, so a rendered finding round-trips.
func ParseBetaFeedback(template string) (BetaFeedbackReport, []string, error) {
	var rep BetaFeedbackReport
	var problems []string

	header := map[string]*intakeField{
		"method": {}, "question": {}, "pool id": {},
	}
	var current *BetaFinding
	fields := map[string]*intakeField{}
	field := ""
	inFence := false
	var fenced []string
	section := ""

	resetFields := func() {
		fields = map[string]*intakeField{
			"method": {}, "question": {}, "pool id": {}, "class": {},
			"cited evidence": {}, "tester's words": {}, "approval status": {},
		}
		field = ""
	}
	resetFields()

	ensureFinding := func() {
		if current == nil {
			current = &BetaFinding{}
		}
	}

	flush := func() {
		if current == nil {
			return
		}
		f := *current
		f.Method = strings.TrimSpace(fields["method"].text())
		f.Question = strings.TrimSpace(fields["question"].text())
		f.PoolID = strings.TrimSpace(fields["pool id"].text())
		f.Class = strings.TrimSpace(fields["class"].text())
		f.Evidence = strings.TrimSpace(fields["cited evidence"].text())
		f.TesterWords = strings.TrimSpace(fields["tester's words"].text())
		f.ApprovalStatus = strings.TrimSpace(fields["approval status"].text())
		if f.ApprovalStatus == "" {
			f.ApprovalStatus = "pending"
		}
		if f.Method == "" && f.Question == "" && f.PoolID == "" {
			f.Method, f.Question, f.PoolID = rep.Method, rep.Question, rep.PoolID
		}
		if f.Class == "" && f.Evidence == "" && f.TesterWords == "" {
			current = nil
			resetFields()
			return
		}
		rep.Findings = append(rep.Findings, f)
		if err := f.Valid(); err != nil {
			problems = append(problems, fmt.Sprintf("finding %d: %v", len(rep.Findings), err))
		}
		current = nil
		resetFields()
	}

	fieldFor := func(label string) string {
		switch {
		case strings.HasPrefix(label, "citation support"):
			return "cited evidence"
		case strings.HasPrefix(label, "evidence"), strings.HasPrefix(label, "cited evidence"):
			return "cited evidence"
		case strings.HasPrefix(label, "tester"):
			return "tester's words"
		case strings.HasPrefix(label, "class"):
			return "class"
		case strings.HasPrefix(label, "method"):
			return "method"
		case strings.HasPrefix(label, "question"):
			return "question"
		case strings.HasPrefix(label, "pool id"):
			return "pool id"
		case strings.HasPrefix(label, "approval status"):
			return "approval status"
		}
		return ""
	}

	for _, line := range strings.Split(template, "\n") {
		if fencePattern.MatchString(line) {
			if inFence {
				if f := fieldTarget(section, field, current, header, fields); f != nil {
					f.fenced = append(f.fenced, strings.Join(fenced, "\n"))
				}
				fenced = nil
				inFence = false
				continue
			}
			inFence = true
			continue
		}
		if inFence {
			fenced = append(fenced, line)
			continue
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			if betaFindingHeading.MatchString(trimmed) {
				flush()
				ensureFinding()
				section = "finding"
				continue
			}
			if strings.EqualFold(trimmed, "## Report") {
				flush()
				section = "report"
				continue
			}
			continue
		}
		if m := betaLabelLine.FindStringSubmatch(line); m != nil {
			label := strings.ToLower(strings.TrimSpace(m[1]))
			key := fieldFor(label)
			if key == "" {
				continue
			}
			switch section {
			case "report":
				field = "report:" + key
			case "finding":
				ensureFinding()
				field = key
			}
			if rest := strings.TrimSpace(m[2]); rest != "" {
				if f := fieldTarget(section, field, current, header, fields); f != nil {
					f.prose = append(f.prose, rest)
				}
			}
			continue
		}
		if m := betaBulletLine.FindStringSubmatch(line); m != nil {
			label := strings.ToLower(strings.TrimSpace(m[1]))
			value := strings.TrimSpace(m[2])
			if strings.HasPrefix(label, "question") && strings.Contains(label, "pool id") && strings.Contains(label, "method") {
				ensureFinding()
				section = "finding"
				parts := strings.Split(value, " / ")
				switch {
				case len(parts) >= 3:
					current.Method = strings.TrimSpace(parts[len(parts)-1])
					fields["method"].prose = []string{current.Method}
					fields["pool id"].prose = []string{strings.TrimSpace(parts[len(parts)-2])}
					fields["question"].prose = []string{strings.TrimSpace(strings.Join(parts[:len(parts)-2], " / "))}
				case len(parts) == 2:
					fields["question"].prose = []string{strings.TrimSpace(parts[0])}
					fields["method"].prose = []string{strings.TrimSpace(parts[1])}
				default:
					fields["question"].prose = []string{value}
				}
				field = ""
				continue
			}
			key := betaBulletKey(label)
			if key == "" {
				continue
			}
			ensureFinding()
			section = "finding"
			currentField(fields, key).prose = []string{value}
			field = ""
			continue
		}
		if field != "" {
			if f := fieldTarget(section, field, current, header, fields); f != nil {
				f.prose = append(f.prose, line)
			}
		}
	}
	flush()

	rep.Method = strings.TrimSpace(header["method"].text())
	rep.Question = strings.TrimSpace(header["question"].text())
	rep.PoolID = strings.TrimSpace(header["pool id"].text())
	if rep.Method == "" && len(rep.Findings) > 0 {
		rep.Method = rep.Findings[0].Method
	}
	if rep.Question == "" && len(rep.Findings) > 0 {
		rep.Question = rep.Findings[0].Question
	}
	if rep.PoolID == "" && len(rep.Findings) > 0 {
		rep.PoolID = rep.Findings[0].PoolID
	}
	return rep, problems, nil
}

func betaBulletKey(label string) string {
	switch {
	case strings.HasPrefix(label, "question"):
		return "question"
	case strings.HasPrefix(label, "class"):
		return "class"
	case strings.HasPrefix(label, "evidence"):
		return "cited evidence"
	case strings.HasPrefix(label, "tester"):
		return "tester's words"
	case strings.HasPrefix(label, "approval status"):
		return "approval status"
	}
	return ""
}

func currentField(fields map[string]*intakeField, key string) *intakeField {
	if f, ok := fields[key]; ok {
		return f
	}
	f := &intakeField{}
	fields[key] = f
	return f
}

func fieldTarget(section, field string, current *BetaFinding, header map[string]*intakeField, fields map[string]*intakeField) *intakeField {
	if section == "report" {
		key := strings.TrimPrefix(field, "report:")
		if f, ok := header[key]; ok {
			return f
		}
		return nil
	}
	if current == nil {
		return nil
	}
	if f, ok := fields[field]; ok {
		return f
	}
	return nil
}

// RenderBetaFeedback writes findings in the research-quality report-template shape.
func RenderBetaFeedback(rep BetaFeedbackReport) string {
	var b strings.Builder
	for i, f := range rep.Findings {
		method := betaOneLine(firstNonEmpty(f.Method, rep.Method))
		question := betaOneLine(firstNonEmpty(f.Question, rep.Question))
		pool := betaOneLine(firstNonEmpty(f.PoolID, rep.PoolID))
		status := betaOneLine(firstNonEmpty(f.ApprovalStatus, "pending"))
		fmt.Fprintf(&b, "### Finding %d\n\n", i+1)
		fmt.Fprintf(&b, "- **Question / pool id / method**: %s / %s / %s\n", question, pool, method)
		fmt.Fprintf(&b, "- **Class**: %s\n", betaOneLine(f.Class))
		fmt.Fprintf(&b, "- **Evidence**: %s\n", betaOneLine(f.Evidence))
		fmt.Fprintf(&b, "- **Tester's words**: %s\n", betaOneLine(f.TesterWords))
		fmt.Fprintf(&b, "- **Approval status**: %s\n\n", status)
	}
	return b.String()
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

func betaOneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
