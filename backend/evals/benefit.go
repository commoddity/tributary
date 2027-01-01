package evals

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// BenefitVerdict is what a reader saw on the coverage card.
type BenefitVerdict string

const (
	BenefitNotScored BenefitVerdict = ""
	// BenefitCaught is a defect the card exposed that the report would otherwise
	// have carried: a thin sub-question, a harvest note casting a commentary as the
	// opposing side, or a pair the passages do not actually oppose.
	BenefitCaught BenefitVerdict = "caught"
	BenefitClean  BenefitVerdict = "clean"
	// BenefitMissed is a defect the report carried that the card did not show.
	BenefitMissed BenefitVerdict = "missed"
)

// BenefitRow is one question's entry in the benefit loop.
type BenefitRow struct {
	QuestionID    string         `json:"question_id"`
	SubQuestions  int            `json:"sub_questions"`
	Evidence      int            `json:"evidence_count"`
	Thin          []string       `json:"thin,omitempty"`
	ReviewGaps    []string       `json:"review_gaps,omitempty"`
	Verdict       BenefitVerdict `json:"verdict"`
	Defect        string         `json:"defect,omitempty"`
	Minutes       float64        `json:"minutes"`
	ReportCarried bool           `json:"report_carried"`
}

// BenefitSheet is the whole measurement, written beside the captured coverage.
type BenefitSheet struct {
	Set                string       `json:"set"`
	CreatedAt          time.Time    `json:"created_at"`
	Rows               []BenefitRow `json:"rows"`
	CaughtRate         float64      `json:"caught_rate"`
	MinutesPerQuestion float64      `json:"minutes_per_question"`
}

// BuildBenefitSheet writes a sheet with one row per captured coverage card.
func BuildBenefitSheet(setName, coverageDir string) (BenefitSheet, error) {
	entries, err := os.ReadDir(coverageDir)
	if err != nil {
		return BenefitSheet{}, fmt.Errorf("evals: benefit sheet: %w", err)
	}
	sheet := BenefitSheet{Set: setName, CreatedAt: time.Now().UTC()}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	for _, name := range names {
		raw, err := os.ReadFile(filepath.Join(coverageDir, name))
		if err != nil {
			return BenefitSheet{}, fmt.Errorf("evals: benefit sheet: %w", err)
		}
		var coverage struct {
			SubQuestions []struct {
				Text       string   `json:"text"`
				Evidence   int      `json:"evidence_count"`
				Sufficient *bool    `json:"sufficient"`
				Notes      []string `json:"notes"`
				Answered   bool     `json:"answered"`
			} `json:"sub_questions"`
			ReviewGaps []string `json:"review_gaps"`
			Evidence   int      `json:"evidence_count"`
		}
		if err := json.Unmarshal(raw, &coverage); err != nil {
			return BenefitSheet{}, fmt.Errorf("evals: benefit sheet %s: %w", name, err)
		}
		row := BenefitRow{
			QuestionID:   strings.TrimSuffix(name, ".json"),
			SubQuestions: len(coverage.SubQuestions),
			Evidence:     coverage.Evidence,
			ReviewGaps:   coverage.ReviewGaps,
		}
		for _, sub := range coverage.SubQuestions {
			thin := sub.Sufficient != nil && !*sub.Sufficient
			if thin || !sub.Answered || sub.Evidence == 0 {
				row.Thin = append(row.Thin, sub.Text)
			}
		}
		sheet.Rows = append(sheet.Rows, row)
	}
	return sheet, nil
}

// Summarise recomputes the two headline figures from the filled rows.
func (s *BenefitSheet) Summarise() {
	read, caught := 0, 0
	minutes := 0.0
	for _, row := range s.Rows {
		if row.Verdict == BenefitNotScored {
			continue
		}
		read++
		minutes += row.Minutes
		if row.Verdict == BenefitCaught {
			caught++
		}
	}
	if read > 0 {
		s.CaughtRate = float64(caught) / float64(read)
		s.MinutesPerQuestion = minutes / float64(read)
	}
}

// WriteBenefitSheet writes the sheet where the eval's other artefacts live.
func WriteBenefitSheet(path string, sheet BenefitSheet) error {
	sheet.Summarise()
	raw, err := json.MarshalIndent(sheet, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o600)
}

// BenefitReport renders the measured result as the paragraph the close-out quotes.
func (s BenefitSheet) BenefitReport() string {
	read := 0
	for _, row := range s.Rows {
		if row.Verdict != BenefitNotScored {
			read++
		}
	}
	if read == 0 {
		return fmt.Sprintf("Benefit loop: %d question(s) captured, none read yet. "+
			"Fill in the verdict and minutes per row, then run the summary again.", len(s.Rows))
	}
	return fmt.Sprintf("Benefit loop: the coverage card exposed a defect the report would otherwise have carried "+
		"on %d of %d read question(s) (%.0f%%), at %.1f human minute(s) per question.",
		int(s.CaughtRate*float64(read)+0.5), read, s.CaughtRate*100, s.MinutesPerQuestion)
}
