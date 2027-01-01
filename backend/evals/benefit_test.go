package evals

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeCoverage(t *testing.T, dir, name string, body any) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestBenefitSheetNamesTheThinSubQuestions(t *testing.T) {
	dir := t.TempDir()
	no := false
	writeCoverage(t, dir, "q1.json", map[string]any{
		"evidence_count": 4,
		"review_gaps":    []string{"the report never reached the second period"},
		"sub_questions": []map[string]any{
			{"text": "What did the first period hold?", "evidence_count": 3, "answered": true, "sufficient": true},
			{"text": "What did the second period hold?", "evidence_count": 1, "answered": true, "sufficient": &no},
		},
	})
	sheet, err := BuildBenefitSheet("set", dir)
	if err != nil {
		t.Fatalf("BuildBenefitSheet: %v", err)
	}
	if len(sheet.Rows) != 1 {
		t.Fatalf("rows = %d, want one", len(sheet.Rows))
	}
	row := sheet.Rows[0]
	if len(row.Thin) != 1 || row.Thin[0] != "What did the second period hold?" {
		t.Fatalf("thin = %v, want only the insufficient sub-question", row.Thin)
	}
	if len(row.ReviewGaps) != 1 {
		t.Fatalf("review gaps = %v, want the captured gap", row.ReviewGaps)
	}
	if row.Verdict != BenefitNotScored {
		t.Fatalf("verdict = %q, want unscored until a human reads it", row.Verdict)
	}
}

func TestBenefitReportRefusesToClaimFromAnUnreadSheet(t *testing.T) {
	sheet := BenefitSheet{Rows: []BenefitRow{{QuestionID: "q1"}, {QuestionID: "q2"}}}
	report := sheet.BenefitReport()
	if report == "" {
		t.Fatal("an unread sheet produced no report at all")
	}
	for _, banned := range []string{"exposed a defect", "%"} {
		if contains(report, banned) {
			t.Fatalf("an unread sheet claimed a measured result: %q", report)
		}
	}
}

func TestBenefitSummaryCountsOnlyTheQuestionsAHumanRead(t *testing.T) {
	sheet := BenefitSheet{Rows: []BenefitRow{
		{QuestionID: "q1", Verdict: BenefitCaught, Minutes: 4},
		{QuestionID: "q2", Verdict: BenefitClean, Minutes: 2},
		{QuestionID: "q3"},
	}}
	sheet.Summarise()
	if sheet.CaughtRate != 0.5 {
		t.Fatalf("caught rate = %v, want 0.5 of the two read questions", sheet.CaughtRate)
	}
	if sheet.MinutesPerQuestion != 3 {
		t.Fatalf("minutes per question = %v, want 3", sheet.MinutesPerQuestion)
	}
	report := sheet.BenefitReport()
	if !contains(report, "1 of 2") {
		t.Fatalf("report = %q, want it to name 1 of 2 read questions", report)
	}
}

func contains(haystack, needle string) bool {
	return strings.Contains(haystack, needle)
}
