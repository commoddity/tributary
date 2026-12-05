package evals

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Report is one run's result.
type Report struct {
	Set         string `json:"set"`
	Description string `json:"description"`
	// StartedAt is recorded so two runs of the same set can be told apart.
	StartedAt    string   `json:"started_at"`
	JudgePrompt  string   `json:"judge_prompt_version"`
	AnswerPrompt string   `json:"answer_prompt_version"`
	Questions    []Answer `json:"questions"`
	// Skipped lists questions the cost cap prevented, so a partial run cannot be
	// mistaken for a complete one.
	Skipped      []string `json:"skipped,omitempty"`
	TotalCostUSD float64  `json:"total_cost_usd"`
	Failed       int      `json:"failed_questions"`
	PassCount    int      `json:"passed_dimensions"`
	DimCount     int      `json:"scored_dimensions"`
}

func (r *Report) finish() {
	r.DimCount = 0
	r.PassCount = 0
	r.Failed = 0
	for _, a := range r.Questions {
		if a.Err != "" {
			r.Failed++
			continue
		}
		r.DimCount += len(a.Judgement.Verdicts)
		r.PassCount += a.Judgement.PassCount()
	}
}

// Finish computes the run's totals. Exported so a report read back from disk can
// be re-scored without re-running the questions.
func (r *Report) Finish() { r.finish() }

// FailedDimensions aggregates failures by dimension, which is the number that
// says what to fix next: a run where provenance fails on every theory question
// points somewhere different from one where only analytic depth does.
func (r Report) FailedDimensions() map[Dimension]int {
	out := make(map[Dimension]int, len(AllDimensions))
	for _, a := range r.Questions {
		for _, d := range a.Judgement.Failed() {
			out[d]++
		}
	}
	return out
}

// Write writes report.json and report.md into dir.
func (r Report) Write(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("evals: create output dir: %w", err)
	}
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("evals: marshal report: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "report.json"), append(raw, '\n'), 0o644); err != nil {
		return fmt.Errorf("evals: write report.json: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "report.md"), []byte(r.Markdown()), 0o644); err != nil {
		return fmt.Errorf("evals: write report.md: %w", err)
	}
	return nil
}

// Markdown renders the report.
//
// Ordering is fixed and no timestamp beyond the run's own is printed, so two
// runs over the same answers produce the same file and a diff between runs shows
// only what changed.
func (r Report) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Evaluation: %s\n\n", r.Set)
	if r.Description != "" {
		fmt.Fprintf(&b, "%s\n\n", r.Description)
	}
	fmt.Fprintf(&b, "- Started: %s\n", r.StartedAt)
	fmt.Fprintf(&b, "- Answer prompt: `%s` · judge prompt: `%s`\n", r.AnswerPrompt, r.JudgePrompt)
	fmt.Fprintf(&b, "- Questions: %d scored, %d failed", len(r.Questions)-len(r.Skipped), r.Failed)
	if len(r.Skipped) > 0 {
		fmt.Fprintf(&b, ", %d skipped at the cost cap", len(r.Skipped))
	}
	fmt.Fprintf(&b, "\n- Dimensions: %d/%d passed", r.PassCount, r.DimCount)
	if r.DimCount > 0 {
		fmt.Fprintf(&b, " (%.0f%%)", 100*float64(r.PassCount)/float64(r.DimCount))
	}
	fmt.Fprintf(&b, "\n- Cost: $%.4f\n\n", r.TotalCostUSD)

	if len(r.Skipped) > 0 {
		fmt.Fprintf(&b, "**Skipped at the cost cap: %s.**\n\n", strings.Join(r.Skipped, ", "))
	}

	b.WriteString("## Failures by dimension\n\n")
	failed := r.FailedDimensions()
	b.WriteString("| Dimension | Failed |\n| --- | --- |\n")
	for _, d := range AllDimensions {
		fmt.Fprintf(&b, "| %s | %d |\n", DimensionLabel(d), failed[d])
	}
	b.WriteString("\n")

	for _, a := range r.Questions {
		fmt.Fprintf(&b, "## %s (%s)\n\n", a.QuestionID, a.Kind)
		fmt.Fprintf(&b, "**Question.** %s\n\n", a.Question)
		if a.Err != "" {
			fmt.Fprintf(&b, "**Error.** %s\n\n", a.Err)
			continue
		}
		fmt.Fprintf(&b, "**Dimensions.** %d/%d passed", a.Judgement.PassCount(), len(a.Judgement.Verdicts))
		if f := a.Judgement.Failed(); len(f) > 0 {
			names := make([]string, len(f))
			for i, d := range f {
				names[i] = DimensionLabel(d)
			}
			fmt.Fprintf(&b, " — failed: %s", strings.Join(names, ", "))
		}
		fmt.Fprintf(&b, "\n\n")
		// Report order, not the order the judge happened to emit. Mechanics is
		// attached by the runner after the judged verdicts, and the table above
		// already lists it before scholarship.
		printed := map[Dimension]bool{}
		for _, d := range AllDimensions {
			for _, v := range a.Judgement.Verdicts {
				if v.Dimension != d || printed[d] {
					continue
				}
				printed[d] = true
				writeVerdict(&b, v)
			}
		}
		for _, v := range a.Judgement.Verdicts {
			if printed[v.Dimension] {
				continue
			}
			writeVerdict(&b, v)
		}
		fmt.Fprintf(&b, "\n**Passages supplied.** %d\n\n", len(a.Passages))
		fmt.Fprintf(&b, "<details><summary>The answer</summary>\n\n%s\n\n</details>\n\n", a.Text)
	}
	return b.String()
}

func writeVerdict(b *strings.Builder, v Verdict) {
	mark := "pass"
	if !v.Pass {
		mark = "**fail**"
	}
	fmt.Fprintf(b, "- %s: %s — %s\n", DimensionLabel(v.Dimension), mark, v.Note)
}

// SortedByID returns answers sorted by question id, for deterministic output.
func (r Report) SortedByID() []Answer {
	out := append([]Answer(nil), r.Questions...)
	sort.Slice(out, func(i, j int) bool { return out[i].QuestionID < out[j].QuestionID })
	return out
}
