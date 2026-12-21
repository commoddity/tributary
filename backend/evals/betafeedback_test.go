package evals_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

func readSampleFile(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join("sample", name)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return string(raw)
}

func TestBetaFeedbackTemplateShape(t *testing.T) {
	doc := readSampleFile(t, "beta-feedback.md")

	for _, want := range []string{
		"**Method.**",
		"**Question.**",
		"**Pool id.**",
		"**Class.**",
		"**Cited evidence.**",
		"**Tester's words.**",
		"**Approval status.**",
		"failing_check",
		"unsupported_claim",
		"uncited_claim",
		"inconsistency",
		"shape_coverage_error",
		"unanswered_subquestion_or_work",
		"citation_support_failure",
		"backend/evals/out/",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("beta-feedback.md is missing %q", want)
		}
	}
}

func TestBetaFeedbackBlankTemplateParsesEmpty(t *testing.T) {
	doc := readSampleFile(t, "beta-feedback.md")
	rep, problems, err := evals.ParseBetaFeedback(doc)
	if err != nil {
		t.Fatalf("ParseBetaFeedback on blank template: %v", err)
	}
	if len(rep.Findings) != 0 {
		t.Fatalf("blank template parsed %d findings, want 0", len(rep.Findings))
	}
	if len(problems) != 0 {
		t.Errorf("blank template problems: %v", problems)
	}
}

func TestBetaFeedbackExampleMapsToFindingList(t *testing.T) {
	doc := readSampleFile(t, "beta-feedback.example.md")
	rep, problems, err := evals.ParseBetaFeedback(doc)
	if err != nil {
		t.Fatalf("ParseBetaFeedback on example: %v", err)
	}
	if len(problems) != 0 {
		t.Errorf("example problems: %v", problems)
	}
	if len(rep.Findings) < 2 {
		t.Fatalf("example parsed %d findings, want at least 2", len(rep.Findings))
	}
	classes := make(map[string]bool)
	for i, f := range rep.Findings {
		if strings.TrimSpace(f.Method) == "" {
			t.Errorf("finding %d: missing method", i+1)
		}
		if strings.TrimSpace(f.Question) == "" {
			t.Errorf("finding %d: missing question", i+1)
		}
		if strings.TrimSpace(f.Evidence) == "" {
			t.Errorf("finding %d: missing evidence", i+1)
		}
		if strings.TrimSpace(f.TesterWords) == "" {
			t.Errorf("finding %d: missing tester words", i+1)
		}
		if f.ApprovalStatus != "pending" {
			t.Errorf("finding %d: approval status = %q, want pending", i+1, f.ApprovalStatus)
		}
		if err := f.Valid(); err != nil {
			t.Errorf("finding %d: %v", i+1, err)
		}
		classes[f.Class] = true
	}
	if len(classes) < 2 {
		t.Errorf("example covers %d classes, want at least 2", len(classes))
	}
}

func TestBetaFeedbackRejectsIncompleteFinding(t *testing.T) {
	doc := strings.Join([]string{
		"## Finding 1",
		"",
		"**Method.**",
		"",
		"```",
		"compare-sources",
		"```",
		"",
		"**Question.**",
		"",
		"```",
		"Which reading does the evidence support?",
		"```",
		"",
		"**Class.**",
		"",
		"```",
		"not_a_real_class",
		"```",
		"",
		"**Cited evidence.**",
		"",
		"```",
		"```",
		"",
		"**Tester's words.**",
		"",
		"```",
		"It felt wrong.",
		"```",
	}, "\n")

	rep, problems, err := evals.ParseBetaFeedback(doc)
	if err != nil {
		t.Fatalf("ParseBetaFeedback: %v", err)
	}
	if len(rep.Findings) != 1 {
		t.Fatalf("parsed %d findings, want 1", len(rep.Findings))
	}
	if len(problems) == 0 {
		t.Fatal("an unknown class and empty evidence must produce validation problems")
	}
	joined := strings.Join(problems, "; ")
	if !strings.Contains(joined, "class") {
		t.Errorf("problems do not name the class: %s", joined)
	}
	if !strings.Contains(joined, "evidence") {
		t.Errorf("problems do not name the evidence: %s", joined)
	}
}

func TestBetaFeedbackRendersReportShape(t *testing.T) {
	doc := readSampleFile(t, "beta-feedback.example.md")
	rep, _, err := evals.ParseBetaFeedback(doc)
	if err != nil {
		t.Fatalf("ParseBetaFeedback: %v", err)
	}
	rendered := evals.RenderBetaFeedback(rep)
	for _, want := range []string{
		"### Finding ",
		"- **Question / pool id / method**:",
		"- **Class**:",
		"- **Evidence**:",
		"- **Tester's words**:",
		"- **Approval status**:",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered finding shape is missing %q:\n%s", want, rendered)
		}
	}

	roundTrip, problems, err := evals.ParseBetaFeedback(rendered)
	if err != nil {
		t.Fatalf("round-trip parse: %v", err)
	}
	if len(problems) != 0 {
		t.Errorf("round-trip problems: %v", problems)
	}
	if len(roundTrip.Findings) != len(rep.Findings) {
		t.Fatalf("round-trip has %d findings, want %d", len(roundTrip.Findings), len(rep.Findings))
	}
	for i := range rep.Findings {
		if roundTrip.Findings[i].Class != rep.Findings[i].Class {
			t.Errorf("finding %d class drifted: %q -> %q", i+1, rep.Findings[i].Class, roundTrip.Findings[i].Class)
		}
	}
}
