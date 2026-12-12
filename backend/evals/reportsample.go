// Extracting finished reports for a person to read.
package evals

import (
	"fmt"
	"sort"
	"strings"

	"github.com/commoddity/tributary/backend/report"
)

// ReportSample is one finished report, ready to read.
type ReportSample struct {
	QuestionID  string
	Question    string
	Score       float64
	Failed      []Dimension
	Report      report.Report
	PassagesLen int
}

// SamplesFromAnswer picks up the reports a run produced.
func SamplesFromAnswer(answers []Answer) []ReportSample {
	out := make([]ReportSample, 0, len(answers))
	for _, a := range answers {
		if a.Report == nil || strings.TrimSpace(a.Report.Markdown()) == "" {
			continue
		}
		s := ReportSample{
			QuestionID:  a.QuestionID,
			Question:    a.Question,
			Report:      *a.Report,
			PassagesLen: len(a.Passages),
			Score:       -1,
		}
		if n := len(a.Judgement.Verdicts); n > 0 {
			passed := 0
			for _, v := range a.Judgement.Verdicts {
				if v.Pass {
					passed++
				} else {
					s.Failed = append(s.Failed, v.Dimension)
				}
			}
			s.Score = float64(passed) / float64(n)
		}
		out = append(out, s)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].QuestionID < out[j].QuestionID })
	return out
}

func PickSpread(samples []ReportSample, want int) []ReportSample {
	if want <= 0 {
		want = 3
	}
	scored := make([]ReportSample, 0, len(samples))
	for _, s := range samples {
		if s.Score >= 0 {
			scored = append(scored, s)
		}
	}
	if len(scored) <= want {
		return samples
	}
	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].Score != scored[j].Score {
			return scored[i].Score < scored[j].Score
		}
		return scored[i].QuestionID < scored[j].QuestionID
	})
	picks := make([]ReportSample, 0, want)
	for i := 0; i < want; i++ {
		idx := i * (len(scored) - 1) / (want - 1)
		if want == 1 {
			idx = len(scored) / 2
		}
		picks = append(picks, scored[idx])
	}
	seen := make(map[string]bool, len(picks))
	out := make([]ReportSample, 0, len(picks))
	for _, p := range picks {
		if seen[p.QuestionID] {
			continue
		}
		seen[p.QuestionID] = true
		out = append(out, p)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score < out[j].Score })
	return out
}

// RenderSamples writes the reports as one readable document.
func RenderSamples(samples []ReportSample) string {
	var b strings.Builder
	b.WriteString("# Reports to read\n\n")
	b.WriteString("These are the reports the system wrote, in full. Read them as a reader, not as a ")
	b.WriteString("scorer: the question is whether you would use one.\n\n")
	fmt.Fprintf(&b, "Reports: **%d**.\n\n", len(samples))

	for i, s := range samples {
		b.WriteString("---\n\n")
		fmt.Fprintf(&b, "## %d. %s\n\n", i+1, strings.TrimSpace(s.Question))
		if s.Score >= 0 {
			fmt.Fprintf(&b, "*Machine score: %.0f%% of dimensions passed", 100*s.Score)
			if len(s.Failed) > 0 {
				names := make([]string, 0, len(s.Failed))
				for _, d := range s.Failed {
					names = append(names, DimensionLabel(d))
				}
				fmt.Fprintf(&b, "; failed %s", strings.Join(names, ", "))
			}
			b.WriteString(". This is a rubric, not a verdict on usefulness.*\n\n")
		}
		fmt.Fprintf(&b, "Sources cited: %d.\n\n", s.PassagesLen)
		b.WriteString("````markdown\n")
		b.WriteString(s.Report.Markdown())
		b.WriteString("````\n\n")
	}
	return b.String()
}
