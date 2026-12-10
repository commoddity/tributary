package evals

import (
	"fmt"
	"strings"
)

// ReplayComparison is several re-writes of one job's report from frozen material.
type ReplayComparison struct {
	JobID    string
	Question string
	Method   string
	// Original is the stored Markdown the job produced, or empty when it could not be read.
	Original string
	// Replays are the same write step run again over the same plan and evidence.
	Replays []string
	// Temp is the sampling temperature the replays used; -1 means the provider default.
	Temp float64
}

// RenderReplayReport states how much a writer varies given identical material.
//
// The measurement is deliberately crude and needs no judge: two reports are compared by the
// words they share and by how many citations they make. A judge would answer "which is better",
// which is a different question — the question here is whether the same material produces the
// same argument twice.
func RenderReplayReport(c ReplayComparison) string {
	var b strings.Builder
	b.WriteString("# Replay: the same material, written again\n\n")
	fmt.Fprintf(&b, "- Job: `%s`\n", c.JobID)
	fmt.Fprintf(&b, "- Method: `%s`\n", c.Method)
	if c.Temp < 0 {
		b.WriteString("- Temperature: provider default\n")
	} else {
		fmt.Fprintf(&b, "- Temperature: %g\n", c.Temp)
	}
	fmt.Fprintf(&b, "- Question: %s\n\n", strings.TrimSpace(c.Question))

	if len(c.Replays) < 2 {
		b.WriteString("A replay needs at least two runs to compare.\n")
		return b.String()
	}

	b.WriteString("## Agreement\n\n")
	b.WriteString("| Pair | Shared words | Citations |\n| --- | --- | --- |\n")
	rows := 0
	shared := 0.0
	for i := 0; i < len(c.Replays); i++ {
		for j := i + 1; j < len(c.Replays); j++ {
			s := wordOverlap(c.Replays[i], c.Replays[j])
			fmt.Fprintf(&b, "| replay %d vs %d | %.0f%% | %d / %d |\n",
				i+1, j+1, 100*s, countCitations(c.Replays[i]), countCitations(c.Replays[j]))
			shared += s
			rows++
		}
	}
	if c.Original != "" {
		lowest, highest := 1.0, 0.0
		for _, r := range c.Replays {
			s := wordOverlap(c.Original, r)
			if s < lowest {
				lowest = s
			}
			if s > highest {
				highest = s
			}
		}
		fmt.Fprintf(&b, "| stored report vs replay | %.0f%% to %.0f%% | %d / %d–%d |\n",
			100*lowest, 100*highest, countCitations(c.Original),
			minCitations(c.Replays), maxCitations(c.Replays))
	}
	b.WriteString("\n")

	if rows > 0 {
		mean := shared / float64(rows)
		fmt.Fprintf(&b, "**Mean shared vocabulary between replays: %.0f%%.** ", 100*mean)
		if c.Original != "" {
			fmt.Fprintf(&b, "Against the stored report: %s.\n\n", overlapRange(c.Original, c.Replays))
		} else {
			b.WriteString("\n\n")
		}
		b.WriteString("This is a stability check, not a quality score. Two reports sharing little " +
			"vocabulary wrote different arguments from the same evidence; two sharing almost " +
			"everything wrote the same one. Neither says which is better.\n\n")
	}

	b.WriteString("## How to read this\n\n")
	b.WriteString("- **High agreement, similar citation counts.** The writer is stable, so a score that " +
		"moves between runs is coming from the plan or the harvest.\n")
	b.WriteString("- **Low agreement, similar citation counts.** The writer is paraphrasing the same " +
		"evidence differently. A judged score will move for no substantive reason, which is the " +
		"noise floor of anything measured through it.\n")
	b.WriteString("- **Low agreement, different citation counts.** The writer is selecting different " +
		"evidence from the same pool. That is a reasoning difference, not a phrasing one.\n")
	return b.String()
}

// overlapRange summarises how closely the replays match the stored report.
func overlapRange(original string, replays []string) string {
	if len(replays) == 0 {
		return "no replays"
	}
	lowest, highest := 1.0, 0.0
	for _, r := range replays {
		s := wordOverlap(original, r)
		if s < lowest {
			lowest = s
		}
		if s > highest {
			highest = s
		}
	}
	if lowest == highest {
		return fmt.Sprintf("%.0f%%", 100*lowest)
	}
	return fmt.Sprintf("%.0f%% to %.0f%%", 100*lowest, 100*highest)
}

// wordOverlap is the share of distinct words two documents have in common, as a Jaccard index.
//
// Distinct words rather than a sequence comparison: a paraphrase reorders sentences without
// changing what is being said, and a sequence match would score that as completely different.
// The cost is that it cannot tell a paraphrase from a contradiction, which is why this is
// reported beside the citation counts rather than as a score.
func wordOverlap(a, b string) float64 {
	wa, wb := wordSet(a), wordSet(b)
	if len(wa) == 0 || len(wb) == 0 {
		return 0
	}
	common := 0
	for w := range wa {
		if wb[w] {
			common++
		}
	}
	return float64(common) / float64(len(wa)+len(wb)-common)
}

// wordSet is the distinct lowercased words of a document, ignoring short filler.
func wordSet(s string) map[string]bool {
	out := make(map[string]bool, 256)
	for _, w := range strings.Fields(strings.ToLower(s)) {
		w = strings.Trim(w, ".,;:!?()[]*#>\"'`—-")
		if len(w) < 4 {
			// Short words are mostly connectives, and counting them inflates overlap for
			// any two English documents.
			continue
		}
		out[w] = true
	}
	return out
}

// countCitations is how many distinct markers a report makes, as a proxy for how much evidence
// it selected. Markers are the [n] references the renderer already writes.
func countCitations(markdown string) int {
	seen := make(map[string]bool)
	for i := 0; i < len(markdown); i++ {
		if markdown[i] != '[' {
			continue
		}
		end := strings.IndexByte(markdown[i:], ']')
		if end < 0 {
			continue
		}
		inner := markdown[i+1 : i+end]
		if inner != "" && strings.Trim(inner, "0123456789") == "" {
			seen[inner] = true
		}
	}
	return len(seen)
}

// minCitations and maxCitations bound how much evidence the replays selected.
func minCitations(docs []string) int {
	if len(docs) == 0 {
		return 0
	}
	lowest := countCitations(docs[0])
	for _, d := range docs[1:] {
		if n := countCitations(d); n < lowest {
			lowest = n
		}
	}
	return lowest
}

func maxCitations(docs []string) int {
	highest := 0
	for _, d := range docs {
		if n := countCitations(d); n > highest {
			highest = n
		}
	}
	return highest
}
