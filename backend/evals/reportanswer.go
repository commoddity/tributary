// Judging a research report.
package evals

import (
	"fmt"
	"strings"

	"github.com/commoddity/tributary/backend/report"
)

// ReportToAnswer converts a finished report into the Answer shape the judge reads.
func ReportToAnswer(q Question, rep report.Report) Answer {
	return ReportToAnswerWithSources(q, rep, nil)
}

// SourceText resolves a cited chunk to the text the writer actually read.
type SourceText func(documentID, chunkID int64) (string, bool)

// ReportToAnswerWithSources converts a report, resolving each cited source to its full text.
func ReportToAnswerWithSources(q Question, rep report.Report, resolve SourceText) Answer {
	return Answer{
		QuestionID: q.ID,
		Kind:       q.Kind,
		Question:   q.Question,
		Text:       RenderReportForJudge(rep),
		Passages:   reportSourcesToPassagesResolved(rep, resolve),
	}
}

// RenderReportForJudge renders a report as the prose a judge should read.
func RenderReportForJudge(rep report.Report) string {
	var b strings.Builder

	if strings.TrimSpace(rep.Summary) != "" {
		b.WriteString("## Summary\n\n")
		b.WriteString(strings.TrimSpace(rep.Summary))
		b.WriteString("\n\n")
	}

	for _, section := range rep.Sections {
		fmt.Fprintf(&b, "## %s\n\n", section.Title)
		writeReportBlocks(&b, section.Blocks)
	}

	if len(rep.Synthesis) > 0 {
		b.WriteString("## Synthesis\n\n")
		writeReportBlocks(&b, rep.Synthesis)
	}

	if len(rep.Contradictions) > 0 {
		b.WriteString("## Contradictions\n\n")
		for _, c := range rep.Contradictions {
			fmt.Fprintf(&b, "- Claim A %s: %s\n", markersList(c.EvidenceNumbersA()), strings.TrimSpace(c.ClaimA))
			fmt.Fprintf(&b, "- Claim B %s: %s\n", markersList(c.EvidenceNumbersB()), strings.TrimSpace(c.ClaimB))
			if strings.TrimSpace(c.Note) != "" {
				fmt.Fprintf(&b, "- Note: %s\n", strings.TrimSpace(c.Note))
			}
			b.WriteString("\n")
		}
	}

	if len(rep.OpenQuestions) > 0 {
		b.WriteString("## Open questions\n\n")
		for _, q := range rep.OpenQuestions {
			fmt.Fprintf(&b, "- %s\n", strings.TrimSpace(q))
		}
		b.WriteString("\n")
	}

	if len(rep.Unanswered) > 0 {
		b.WriteString("## What the corpus did not answer\n\n")
		for _, u := range rep.Unanswered {
			fmt.Fprintf(&b, "- %s\n", strings.TrimSpace(u))
		}
		b.WriteString("\n")
	}
	if rep.Partial {
		b.WriteString("## Note\n\nThis report is marked partial: the job reached its budget " +
			"before every section was finished.\n\n")
	}

	if strings.TrimSpace(b.String()) == "" {
		return "(the report was empty: no summary, sections, synthesis or open questions)"
	}
	return b.String()
}

func markersList(numbers []int) string {
	var b strings.Builder
	for _, n := range numbers {
		fmt.Fprintf(&b, "[%d]", n)
	}
	return b.String()
}

// writeReportBlocks renders one part's paragraphs, keeping the markers in the prose.
func writeReportBlocks(b *strings.Builder, blocks []report.Block) {
	for _, block := range blocks {
		b.WriteString(strings.TrimSpace(block.Text))
		b.WriteString("\n\n")
	}
}

// reportSourcesToPassagesResolved turns a report's sources into judge-facing passages.
func reportSourcesToPassagesResolved(rep report.Report, resolve SourceText) []Passage {
	if len(rep.Sources) == 0 {
		return nil
	}
	out := make([]Passage, 0, len(rep.Sources))
	for i, src := range rep.Sources {
		published := ""
		if src.PublishedAt != nil {
			published = src.PublishedAt.UTC().Format("2006-01-02")
		}
		text := ""
		full := false
		if resolve != nil {
			if got, ok := resolve(src.DocumentID, src.ChunkID); ok {
				text, full = got, true
			}
		}
		if !full {
			text = quotedOrTitle(src)
		}
		out = append(out, Passage{
			Number:      i + 1,
			DocumentID:  src.DocumentID,
			Title:       src.Title,
			Authors:     src.Authors,
			Kind:        src.Kind,
			SourceName:  src.SourceName,
			PublishedAt: published,
			Section:     src.SectionPath,
			Truncated:   src.Truncated,
			DeepLink:    src.DeepLink,
			Text:        text,
		})
	}
	return out
}

// reportSourcesToPassages is the no-resolver form, kept so a report can be converted without a
// database when the caller only needs the structure.
func reportSourcesToPassages(rep report.Report) []Passage {
	return reportSourcesToPassagesResolved(rep, nil)
}

// quotedOrTitle returns the evidence a claim rests on.
func quotedOrTitle(src report.Source) string {
	quote := strings.TrimSpace(src.Quote)
	if quote != "" {
		return quote
	}
	parts := make([]string, 0, 2)
	if src.Title != "" {
		parts = append(parts, src.Title)
	}
	if len(src.SectionPath) > 0 {
		parts = append(parts, strings.Join(src.SectionPath, " › "))
	}
	if len(parts) == 0 {
		return "(no text was stored for this source)"
	}
	return strings.Join(parts, " — ") + " (no quotation was stored; this source is cited without one)"
}
