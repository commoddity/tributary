// Judging a research report.
//
// Until this file existed the evaluation could not score the only path the product ships. The
// research baseline started a job, waited for it to reach "done", and recorded cost and
// completion — it never loaded the report and never called the judge. Every judged number in
// the project was therefore about the chat engine, which is being deleted.
//
// A report is not an answer, and the adapter has to respect the difference:
//
//   - A report is structured. Sections answer sub-questions, contradictions carry a source on
//     each side, and open questions are claims about what the evidence could not settle. A
//     judge shown only concatenated prose could not tell whether a contradiction was reported
//     or quietly resolved, which is the dimension most specific to this product.
//   - A report's citations are footnote numbers into its own Sources list, not passage ids.
//     The adapter keeps that numbering, so a claim citing [3] is checked against source 3.
//   - A report may honestly report less than it was asked. Unanswered sub-questions and a
//     partial flag are not failures; hiding them would be. They are rendered so the judge can
//     see them and score abstention against them.
//
// The text rendering is deliberate: it is what a reader would see, in the order they would
// read it, because the dimensions being scored are about how the argument reads.
package evals

import (
	"fmt"
	"strings"

	"github.com/commoddity/tributary/backend/report"
)

// ReportToAnswer converts a finished report into the Answer shape the judge reads.
//
// The passages are the report's own sources, numbered to match the markers already in its
// prose. Nothing is invented: a report that cited nothing produces an answer with no passages,
// and the judge is then scoring an argument with no evidence behind it, which is the finding.
func ReportToAnswer(q Question, rep report.Report) Answer {
	return ReportToAnswerWithSources(q, rep, nil)
}

// SourceText resolves a cited chunk to the text the writer actually read.
//
// Without it the judge is given only the quotation the writer chose for each source — a
// sentence or two — while the writer was working from a whole section. That is a measurement
// defect, not a strictness setting: the judge then reports a claim as unsupported because the
// evidence it was shown is a fragment, and a well-grounded report scores as unfaithful. A
// measured run read 99-character passages and failed faithfulness on a report whose claims were
// in the sections those fragments came from.
//
// Returning an empty string means the text is unavailable, in which case the stored quotation is
// used and labelled as a fragment.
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
//
// Each part is labelled, because the labels are what let a judge score report-specific
// behaviour: "Contradictions" existing at all is the difference between reporting a live
// disagreement and resolving it, and "The corpus did not answer" is the difference between
// honest abstention and a thinner report passed off as complete.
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
			// Labeled explicitly rather than joined with "against", because a claim can start
			// with a capital and joining mid-sentence produces "against The wage relation",
			// which reads as a typo and invites a judge to skim the part that matters.
			fmt.Fprintf(&b, "- Claim A [%d]: %s\n", c.EvidenceA, strings.TrimSpace(c.ClaimA))
			fmt.Fprintf(&b, "- Claim B [%d]: %s\n", c.EvidenceB, strings.TrimSpace(c.ClaimB))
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

	// What the report could not do is stated, not omitted. A judge scoring completeness
	// against a report that silently dropped a sub-question would see a shorter report and
	// could not tell that from a thinner question.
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
		// An empty report is a real outcome and is rendered rather than returned blank, so
		// the judge sees that the system produced nothing instead of reading an empty string
		// as a missing answer.
		return "(the report was empty: no summary, sections, synthesis or open questions)"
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
//
// The number is the footnote index, one-based, so a marker [3] in the report's prose is
// checked against source 3. That correspondence is the whole point: the judge is asked whether
// a cited passage supports the claim, and a renumbering would silently attach every claim to
// the wrong source.
//
// When resolve is given, each source is expanded to the passage the citation actually points
// at — the text a reader sees when they click it — rather than the fragment the writer chose
// to quote. A judge shown only the fragment reports a well-grounded claim as unsupported
// because the evidence it was given was a sentence out of a section, and a measured run failed
// faithfulness on a report whose claims were in those sections.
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
//
// A source with a stored quotation gives the judge the sentence the writer used. One without
// gives the title and locator, which is weaker but honest: the judge is told what evidence
// exists rather than being handed an empty passage that would look like a fabrication.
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
