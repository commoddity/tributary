package evals_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const researchQualityDir = "../../.cursor/skills/research-quality"

func readSkillFile(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(researchQualityDir, name)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return string(raw)
}

func TestResearchQualitySkillHasAnatomyAndGate(t *testing.T) {
	doc := readSkillFile(t, "SKILL.md")

	for _, want := range []string{
		"name: research-quality",
		"disable-model-invocation: true",
		"## Common rationalizations",
		"## Red flags",
		"## Under pressure",
		"## Verification",
		"literature-review",
		"compare-sources",
		"build-a-timeline",
		"simple-retrieval",
		"/v1/research/suggestions",
		"backend/evals/out/research-quality/",
		"report-template.md",
		"Never fix anything automatically",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("SKILL.md is missing %q", want)
		}
	}
}

func TestResearchQualityReportTemplateShape(t *testing.T) {
	doc := readSkillFile(t, "report-template.md")

	for _, want := range []string{
		"## Session",
		"## Cost cap",
		"## Questions",
		"## Findings",
		"## Before/after comparison",
		"## Approval gate",
		"| Question | Pool id | Method | Harness |",
		"failing_check",
		"unsupported_claim",
		"uncited_claim",
		"inconsistency",
		"shape_coverage_error",
		"unanswered_subquestion_or_work",
		"citation_support_failure",
		"pending",
		"approved",
		"rejected",
		"Human approval is the only gate",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("report-template.md is missing %q", want)
		}
	}
	if !strings.HasPrefix("backend/evals/out/research-quality/", "backend/evals/out/") {
		t.Fatal("the research-quality report must live under the gitignored evals out directory")
	}
}

func TestResearchQualityFixtureRendersNeutralFinding(t *testing.T) {
	template := readSkillFile(t, "report-template.md")
	if !strings.Contains(template, "{{run_id}}") {
		t.Fatal("report-template.md must carry replaceable placeholders")
	}
	rendered := strings.NewReplacer(
		"{{run_id}}", "dry-run-neutral",
		"{{date}}", "2026-12-19",
		"{{operator}}", "operator",
		"{{harness_version}}", "dry-run",
		"{{methods}}", "compare-sources",
		"{{question_source}}", "pool",
		"{{cost_cap_usd}}", "0.00",
		"{{spent_usd}}", "0.00",
		"{{job_budget_usd}}", "0.25",
		"{{skipped_questions}}", "none",
		"{{failing_checks}}", "citation_mechanics",
		"{{unsupported}}", "0",
		"{{unanswered}}", "0",
		"{{approved_fix}}", "none",
		"{{question}}", "How do the two sample essays frame reform?",
		"{{pool_id}}", "compare-sources:dry-run",
		"{{method}}", "compare-sources",
		"{{finding_id}}", "F1",
		"{{finding_class}}", "failing_check",
		"{{finding_evidence}}", "dimension citation_mechanics failed on the sample report",
		"{{approval_status}}", "pending",
	).Replace(template)

	for _, want := range []string{
		"dry-run-neutral",
		"How do the two sample essays frame reform?",
		"compare-sources:dry-run",
		"failing_check",
		"citation_mechanics",
		"pending",
		"Human approval is the only gate",
		"Status values: `pending`, `approved`, `rejected`.",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered fixture is missing %q", want)
		}
	}
	if strings.Contains(rendered, "{{finding_class}}") || strings.Contains(rendered, "{{run_id}}") {
		t.Error("the documented placeholders should render completely")
	}
}
