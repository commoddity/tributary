package research

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/report"
)

const maxGroundingFindings = 6

func repairGrounding(ctx context.Context, d WriteDeps, job store.ResearchJob, plan Plan, promptText string, rep report.Report, rows []store.EvidenceRow, sources map[int64]report.Source, unread map[string]bool) (report.Report, bool) {
	findings := groundingFindings(ctx, rep, d, rows)
	if len(findings) == 0 {
		return rep, false
	}
	var b strings.Builder
	b.WriteString(promptText)
	b.WriteString("\n\nThe previous draft was rejected for these unsupported specifics:\n")
	for _, finding := range findings {
		fmt.Fprintf(&b, "- %s\n", finding)
	}
	b.WriteString("\nKeep every id and the same report shape. Correct only the flagged sentences: use the passage's own figure or wording, move the marker to the passage that states the claim, or drop the unsupported specific.")
	fixed, err := repairDraft(ctx, d, job, plan, b.String(), sources, unread)
	if err != nil {
		return rep, false
	}
	return fixed, true
}

func groundingFindings(ctx context.Context, rep report.Report, d WriteDeps, rows []store.EvidenceRow) []string {
	texts := passageTexts(ctx, rows, d)
	byN := make(map[int]report.Source, len(rep.Sources))
	for _, src := range rep.Sources {
		byN[src.N] = src
	}
	var findings []string
	add := func(msg string) {
		if len(findings) < maxGroundingFindings {
			findings = append(findings, msg)
		}
	}
	auditText := func(text string) {
		for _, sentence := range clarify.SplitSentences(text) {
			nums := footnoteNumbers(sentence)
			var cited []string
			var citedAuthors []string
			for _, n := range nums {
				src, ok := byN[n]
				if !ok {
					continue
				}
				citedAuthors = append(citedAuthors, src.Authors...)
				if text := texts[src.ChunkID]; text != "" {
					cited = append(cited, text)
				} else if src.Quote != "" {
					cited = append(cited, src.Quote)
				}
			}
			for _, f := range clarify.SentenceGrounding(sentence, cited) {
				switch f.Reason {
				case clarify.GroundingFigure:
					add(fmt.Sprintf("the sentence cites %q, which is not in the passages cited on that sentence; use the passage's own figure or move the marker: %s", f.Value, clip(sentence, 140)))
				case clarify.GroundingQuote:
					add(fmt.Sprintf("the quotation %q is not in the passages cited on that sentence; quote character for character or paraphrase: %s", clip(f.Value, 100), clip(sentence, 120)))
				}
			}
			if name := clarify.UngroundedName(sentence, citedAuthors, cited); name != "" {
				add(fmt.Sprintf("the name %q is not in the passages cited on that sentence; use the passage's own spelling of the name or drop it: %s", name, clip(sentence, 140)))
			}
			if clarify.SentenceNeedsCitation(sentence, len(cited) > 0) {
				add(fmt.Sprintf("a factual sentence has no citation marker; place the supporting id after the claim: %s", clip(sentence, 140)))
			}
		}
	}
	if strings.TrimSpace(rep.Summary) != "" {
		auditText(rep.Summary)
	}
	for _, block := range rep.Synthesis {
		auditText(block.Text)
	}
	for _, section := range rep.Sections {
		for _, block := range section.Blocks {
			auditText(block.Text)
		}
	}
	return findings
}

func passageTexts(ctx context.Context, rows []store.EvidenceRow, d WriteDeps) map[int64]string {
	out := make(map[int64]string, len(rows))
	for _, row := range rows {
		if d.PassageText != nil {
			if full, ok := d.PassageText(ctx, row.ChunkID); ok && strings.TrimSpace(full) != "" {
				out[row.ChunkID] = full
				continue
			}
		}
		out[row.ChunkID] = row.Quote
	}
	return out
}

func footnoteNumbers(sentence string) []int {
	matches := markerPattern.FindAllStringSubmatch(sentence, -1)
	out := make([]int, 0, len(matches))
	for _, m := range matches {
		n, err := strconv.Atoi(m[1])
		if err != nil || n <= 0 {
			continue
		}
		out = append(out, n)
	}
	return out
}
