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
	StartedAt    string `json:"started_at"`
	JudgePrompt  string `json:"judge_prompt_version"`
	AnswerPrompt string `json:"answer_prompt_version"`
	// Config records what the run measured with, because a score with no
	// configuration behind it cannot be reproduced or compared.
	Config RunConfig `json:"config"`
	// Retrieval holds retrieval scores when the run scored retrieval. Judged runs
	// may omit it.
	Retrieval *RetrievalReport `json:"retrieval,omitempty"`
	// Calibration compares the judge to a person's labels. Absent means no such
	// comparison was made, which the report says plainly rather than printing zero
	// agreement.
	Calibration *AgreementReport `json:"calibration,omitempty"`
	// Comparison holds the baseline and variant sections of a comparison run.
	Comparison *Comparison `json:"comparison,omitempty"`
	// QuestionSet carries the questions a run measured, so a report is self-contained:
	// the standard each answer was judged against, and the notes a person needs to label
	// the same answers without the set file beside them.
	QuestionSet []Question `json:"questions_set,omitempty"`
	Questions   []Answer   `json:"questions"`
	// Skipped lists questions the cost cap prevented, so a partial run cannot be
	// mistaken for a complete one.
	Skipped      []string `json:"skipped,omitempty"`
	TotalCostUSD float64  `json:"total_cost_usd"`
	Failed       int      `json:"failed_questions"`
	PassCount    int      `json:"passed_dimensions"`
	DimCount     int      `json:"scored_dimensions"`
	// RetriedJudgements counts answers whose first judgement was malformed. A run
	// with many of these was produced by an unstable judge.
	RetriedJudgements int `json:"retried_judgements"`
}

// RunConfig is the environment a run measured, recorded so a later reader can
// tell whether two reports are comparable.
type RunConfig struct {
	EmbeddingModel string `json:"embedding_model,omitempty"`
	Reranker       string `json:"reranker,omitempty"`
	// RetrievalLimit is the number of results each query asked for. It matters
	// because recall@20 measured at a limit of 12 reports the diversity cap.
	RetrievalLimit int `json:"retrieval_limit,omitempty"`
	Keep           int `json:"keep,omitempty"`
	MaxPerDocument int `json:"max_per_document,omitempty"`
	// SetPathHash identifies the question set without recording a private path.
	SetPathHash  string `json:"set_path_hash,omitempty"`
	SetQuestions int    `json:"set_questions,omitempty"`
	// JudgeProvider, JudgeModel, JudgeRole and JudgePromptVersion name what
	// produced the judged scores, so a score can be traced to the judge that made
	// it and two reports can be told apart.
	JudgeProvider      string `json:"judge_provider,omitempty"`
	JudgeModel         string `json:"judge_model,omitempty"`
	JudgeRole          string `json:"judge_role,omitempty"`
	JudgePromptVersion string `json:"judge_prompt_version,omitempty"`
}

func (r *Report) finish() {
	r.DimCount = 0
	r.PassCount = 0
	r.Failed = 0
	r.RetriedJudgements = 0
	for _, a := range r.allAnswers() {
		if a.JudgementAttempts > 1 {
			r.RetriedJudgements++
		}
		if a.Err != "" {
			r.Failed++
			continue
		}
		r.DimCount += len(a.Judgement.Verdicts)
		r.PassCount += a.Judgement.PassCount()
	}
}

// scoredQuestions counts the distinct questions that produced at least one answer, so the
// research arm's count comes from the comparison where its answers actually live.
func (r Report) scoredQuestions() int {
	seen := make(map[string]bool, len(r.Questions))
	for _, a := range r.allAnswers() {
		seen[a.QuestionID] = true
	}
	return len(seen)
}

// allAnswers is every answer the report holds, including the ones a caller judged itself and
// stored under a comparison baseline.
//
// The research arm writes its reports inside the research service, so its judgements live
// under Comparison.Baselines[].Answers. A summary counting only r.Questions reported "0
// scored, 0 failed" for a run whose comparison table listed a real judged score.
func (r Report) allAnswers() []Answer {
	if r.Comparison == nil {
		return r.Questions
	}
	out := make([]Answer, 0, len(r.Questions))
	out = append(out, r.Questions...)
	for _, b := range r.Comparison.Baselines {
		out = append(out, b.Answers...)
	}
	return out
}

// Finish computes the run's totals. Exported so a report read back from disk can
// be re-scored without re-running the questions.
func (r *Report) Finish() { r.finish() }

// JudgeOf names the first judge that scored any answer in the report.
//
// A comparison run builds its answers per arm, so there is no single chain to ask
// at the end; the answers carry their judge. The first non-empty pair is enough
// because one run uses one judge role.
func (r Report) JudgeOf() (provider, model string) {
	for _, a := range r.allAnswers() {
		if a.JudgeProvider != "" || a.JudgeModel != "" {
			return a.JudgeProvider, a.JudgeModel
		}
	}
	return "", ""
}

// sourcingCluster is the dimensions that move together when an answer cites the wrong work.
//
// Measured on five overnight repeats: every failing run of r04 showed faithfulness,
// citation_precision, attribution_correctness, provenance_completeness, section_fidelity and
// citation_scholarship failing at once, and the judge's own notes named one cause each time —
// "cites [3] for a claim about Capital, but [3] is from Marx's Value, Price and Profit". Six
// rows in a failure table implies six defects and sends a reader to six places.
var sourcingCluster = []Dimension{
	DimFaithfulness, DimCitationPrecision, DimAttributionCorrectness,
	DimProvenanceCompleteness, DimSectionFidelity, DimCitationScholarship,
}

// sourcingThreshold is how many of the cluster must fail on one answer before it is read as
// one error rather than several. Four of six is a majority: a single unlucky verdict on an
// otherwise sound answer is not a collapse, and the measured failures hit all six.
const sourcingThreshold = 4

// SourcingCollapse counts answers whose failure pattern is one source-identity error.
//
// One per answer, not per verdict: the number this reports is "how many reports cited the
// wrong work", which is the thing a person can act on.
func (r Report) SourcingCollapse() int {
	n := 0
	for _, a := range r.allAnswers() {
		failures := 0
		for _, d := range sourcingCluster {
			for _, v := range a.Judgement.Verdicts {
				if v.Dimension == d && !v.Pass {
					failures++
					break
				}
			}
		}
		if failures >= sourcingThreshold {
			n++
		}
	}
	return n
}

// writeSourcingCollapse states the grouped reading above the per-dimension table.
//
// The individual verdicts stay below: this line does not replace the evidence, it says how to
// read it. Nothing is hidden and nothing is recounted, because a reader checking the judge's
// reasons still needs each one.
func writeSourcingCollapse(b *strings.Builder, r Report) {
	n := r.SourcingCollapse()
	if n == 0 {
		return
	}
	fmt.Fprintf(b, "**%d report(s) show one sourcing failure, not %d separate defects.** ",
		n, len(sourcingCluster))
	b.WriteString("Faithfulness, citation precision, attribution, provenance, section fidelity and " +
		"citation scholarship move together when a claim is cited to the wrong work. Read that " +
		"cluster as one error and fix where the writer learns what it is citing.\n\n")
}

// FailedDimensions aggregates failures by dimension, which is the number that
// says what to fix next: a run where provenance fails on every theory question
// points somewhere different from one where only analytic depth does.
//
// Comparison answers are included: a research run judges inside the comparison, so counting
// only r.Questions reported every dimension as zero failures while the comparison table beside
// it listed eleven.
func (r Report) FailedDimensions() map[Dimension]int {
	out := make(map[Dimension]int, len(AllDimensions))
	for _, a := range r.allAnswers() {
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
	if r.Config.any() {
		b.WriteString("- Run config: ")
		b.WriteString(r.Config.describe())
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "- Questions: %d scored, %d failed", r.scoredQuestions(), r.Failed)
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

	if r.Retrieval != nil && r.Retrieval.Scores != nil {
		r.Retrieval.Scores.writeMarkdown(&b)
		writeRankings(&b, r.Retrieval.Questions)
	}

	if r.RetriedJudgements > 0 {
		fmt.Fprintf(&b, "**%d judgement(s) needed a retry.** The first reply was malformed, so the "+
			"judge's output was unstable on this run; read the scores with that in mind.\n\n",
			r.RetriedJudgements)
	}

	r.Calibration.writeMarkdown(&b)
	r.Comparison.writeMarkdown(&b)
	writeCitationResolvability(&b, CitationResolvabilityOfAll(r.allAnswers()))

	b.WriteString("## Failures by dimension\n\n")
	writeSourcingCollapse(&b, r)
	failed := r.FailedDimensions()
	b.WriteString("| Dimension | Failed |\n| --- | --- |\n")
	for _, d := range AllDimensions {
		fmt.Fprintf(&b, "| %s | %d |\n", DimensionLabel(d), failed[d])
	}
	b.WriteString("\n")

	writeJudgedByClass(&b, r.judgedByClass())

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

// any reports whether the config records anything worth printing.
func (c RunConfig) any() bool {
	return c.EmbeddingModel != "" || c.Reranker != "" || c.RetrievalLimit != 0 ||
		c.Keep != 0 || c.MaxPerDocument != 0 || c.SetPathHash != "" || c.SetQuestions != 0 ||
		c.JudgeModel != "" || c.JudgeProvider != "" || c.JudgeRole != "" || c.JudgePromptVersion != ""
}

// describe renders the config as one line, omitting what was not recorded.
//
// The set is identified by a hash rather than a path: a private set's path can
// name a corpus, and a report is the file most likely to be shared.
func (c RunConfig) describe() string {
	parts := make([]string, 0, 6)
	if c.EmbeddingModel != "" {
		parts = append(parts, "embedder `"+c.EmbeddingModel+"`")
	}
	if c.Reranker != "" {
		parts = append(parts, "reranker `"+c.Reranker+"`")
	} else {
		parts = append(parts, "no reranker")
	}
	if c.RetrievalLimit != 0 {
		parts = append(parts, fmt.Sprintf("retrieval limit %d", c.RetrievalLimit))
	}
	if c.Keep != 0 {
		parts = append(parts, fmt.Sprintf("keep %d", c.Keep))
	}
	if c.MaxPerDocument != 0 {
		parts = append(parts, fmt.Sprintf("max per document %d", c.MaxPerDocument))
	}
	if c.SetPathHash != "" {
		parts = append(parts, "set `"+c.SetPathHash+"`")
	}
	if c.SetQuestions != 0 {
		parts = append(parts, fmt.Sprintf("%d questions", c.SetQuestions))
	}
	if c.JudgeModel != "" {
		judge := "judge `" + c.JudgeModel + "`"
		if c.JudgeProvider != "" {
			judge += " via `" + c.JudgeProvider + "`"
		}
		if c.JudgeRole != "" {
			judge += " (" + c.JudgeRole + " role)"
		}
		if c.JudgePromptVersion != "" {
			judge += ", prompt `" + c.JudgePromptVersion + "`"
		}
		parts = append(parts, judge)
	}
	return strings.Join(parts, " · ")
}

// writeMarkdown renders the calibration section.
//
// A report with no labels says so. Printing "0% agreement" would read as a judge
// that disagrees with every human, which is a very different claim from "nobody
// labelled any answers".
func (a *AgreementReport) writeMarkdown(b *strings.Builder) {
	b.WriteString("## Calibration\n\n")
	if a == nil || a.LabelledAnswers == 0 {
		b.WriteString("No human labels were found for this set, so this report is not calibrated. " +
			"Treat a single verdict as a signal rather than a measurement.\n\n")
		return
	}
	fmt.Fprintf(b, "%d labelled answer(s); %d also judged and therefore compared.\n\n",
		a.LabelledAnswers, a.AnswersCompared)
	if a.Source != SourceHuman {
		b.WriteString("**These labels are not human labels.** They exercise the calibration " +
			"mechanism but measure whether two models agree, not whether the judge agrees " +
			"with a person. Replace them with your own verdicts before quoting this number " +
			"as judge reliability.\n\n")
	}
	if len(a.UnmatchedLabels) > 0 {
		fmt.Fprintf(b, "**Labelled but not judged: %s.** These are excluded from the comparison.\n\n",
			strings.Join(a.UnmatchedLabels, ", "))
	}
	if a.AnswersCompared == 0 {
		b.WriteString("No labelled answer had a judgement, so no agreement could be measured.\n\n")
		return
	}
	fmt.Fprintf(b, "Overall agreement: %.0f%%.\n\n", 100*a.Overall)
	b.WriteString("| Dimension | Compared | Agreed | Agreement | Kappa | Reliability |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- |\n")
	for _, d := range a.SortedDimensions() {
		v := a.Dimensions[d]
		reliability := "measured"
		if v.LowerConfidence {
			reliability = "lower confidence — the judge is reading an argument, not a quotation"
		}
		kappa := NoVariation
		if v.KappaDefined {
			kappa = fmt.Sprintf("%.2f", v.Kappa)
		}
		fmt.Fprintf(b, "| %s | %d | %d | %.0f%% | %s | %s |\n",
			DimensionLabel(d), v.Compared, v.Agreed, 100*v.Agreement, kappa, reliability)
	}
	b.WriteString("\nKappa is agreement after subtracting what a constant verdict would earn by " +
		"chance. A dimension both sides always pass shows 100% agreement and no kappa, because " +
		"a verdict that never varies is not a measurement.\n\n")
	b.WriteString("\nFaithfulness and citation precision are checks against the cited text. " +
		"Section fidelity, sense accuracy, dialectical structure, comprehensiveness and critical " +
		"reflexivity ask the judge to judge an argument, so their agreement is a weaker warrant.\n\n")
}

// writeMarkdown renders the retrieval scores and, per question, what the ranking
// actually picked.
//
// Breakdowns are maps, so each is sorted before printing: iterating one directly would
// make two runs over identical results produce different files.
//
// The per-question ranking is the difference between a score and a diagnosis: a bare
// recall figure says a run failed, while the ranking says which document displaced the
// right one.
func (s *Scores) writeMarkdown(b *strings.Builder) {
	b.WriteString("## Retrieval\n\n")
	fmt.Fprintf(b, "%d question(s) scored; %d excluded because they have nothing to find.\n\n",
		s.ScoredCount, s.NotScored)
	b.WriteString("| Depth | Recall |\n| --- | --- |\n")
	for _, k := range sortedCutoffs() {
		fmt.Fprintf(b, "| @%d | %.3f |\n", k, s.Recall[k])
	}
	fmt.Fprintf(b, "\n- nDCG@10: %.3f\n- MRR: %.3f\n\n", s.NDCG, s.MRR)
	if len(s.ChunkRecall) > 0 {
		b.WriteString("Chunk-level recall, where gold names chunks:\n\n| Depth | Recall |\n| --- | --- |\n")
		for _, k := range sortedCutoffs() {
			fmt.Fprintf(b, "| @%d | %.3f |\n", k, s.ChunkRecall[k])
		}
		b.WriteString("\n")
	}
	writeBreakdown(b, "By class", s.ByClass)
	writeBreakdown(b, "By kind", s.ByKind)
	writeTypeBreakdown(b, s.ByContentType)
}

// writeRankings prints what each question's search actually returned.
//
// This is the section a reader needs when a score is low. A recall figure says a run
// failed; the ranking says which documents displaced the right one, and that is what
// points at the cause — a diversity cap, an apparatus chunk, or a topically-adjacent
// work outranking the answer.
func writeRankings(b *strings.Builder, questions []RetrievalQuestion) {
	if len(questions) == 0 {
		return
	}
	b.WriteString("### What each search returned\n\n")
	b.WriteString("Gold documents are marked **gold**; a hit outside gold is named too, because " +
		"the document that displaced the right one is the finding.\n\n")
	for _, q := range questions {
		if !q.Scored {
			continue
		}
		fmt.Fprintf(b, "**%s** (%s, %s)\n\n", q.ID, q.Class, q.Kind)
		gold := make(map[string]bool, len(q.Gold))
		for _, g := range q.Gold {
			gold[g.ExternalID] = true
		}
		b.WriteString("| # | Document | Match |\n| --- | --- | --- |\n")
		for i, r := range q.Ranked {
			if i >= 10 {
				break
			}
			name := r.Title
			switch {
			case name != "":
				// named
			case r.ExternalID != "":
				name = r.ExternalID
			default:
				name = fmt.Sprintf("document %d", r.DocumentID)
			}
			match := ""
			if gold[r.ExternalID] && r.ExternalID != "" {
				match = "**gold**"
			}
			fmt.Fprintf(b, "| %d | %s | %s |\n", i+1, name, match)
		}
		b.WriteString("\n")
	}
}

func writeBreakdown[C comparable](b *strings.Builder, title string, m map[C]*Scores) {
	if len(m) == 0 {
		return
	}
	fmt.Fprintf(b, "### %s\n\n| Group | Scored | Recall@5 | Recall@10 | Recall@20 | nDCG@10 | MRR |\n", title)
	b.WriteString("| --- | --- | --- | --- | --- | --- | --- |\n")
	for _, k := range sortedKeys(m) {
		v := m[k]
		fmt.Fprintf(b, "| %v | %d | %.3f | %.3f | %.3f | %.3f | %.3f |\n",
			k, v.ScoredCount, v.Recall[5], v.Recall[10], v.Recall[20], v.NDCG, v.MRR)
	}
	b.WriteString("\n")
}

// sortedKeys orders a breakdown by the declared order of its group where one
// exists, then alphabetically for anything unknown.
//
// Alphabetical order is not good enough for classes: it puts `general` first and
// buries the single-work path, which is the one the product actually broke. The
// declared order reads the way the intent argues about the classes.
func sortedKeys[C comparable](m map[C]*Scores) []C {
	keys := make([]C, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		ri, rj := groupRank(keys[i]), groupRank(keys[j])
		if ri != rj {
			return ri < rj
		}
		return fmt.Sprint(keys[i]) < fmt.Sprint(keys[j])
	})
	return keys
}

// classRow is one question class's judged result.
//
// Scored counts verdicts rather than answers, because the rubric differs by answer shape: a
// class whose questions are all research-shaped carries more dimensions per answer than one
// whose questions are lookup-shaped, and comparing answer counts would flatter the smaller
// rubric.
type classRow struct {
	Class  Class
	Scored int
	Passed int
}

// Rate is the proportion of verdicts that passed, or zero when nothing was scored.
func (r classRow) Rate() float64 {
	if r.Scored == 0 {
		return 0
	}
	return float64(r.Passed) / float64(r.Scored)
}

// judgedByClass aggregates judged verdicts per question class.
//
// A pooled judged score hides a class-level failure behind a healthy average: the class
// with the defect is averaged against classes that answer fine. The retrieval section
// splits by class for this reason, so the judged section has to match.
//
// A class with no answers is omitted rather than shown as a zero, because a zero row
// reads as total failure rather than as "not measured". An answer whose question is not
// in QuestionSet is dropped rather than guessed into a class.
func (r Report) judgedByClass() []classRow {
	classOf := make(map[string]Class, len(r.QuestionSet))
	for _, q := range r.QuestionSet {
		classOf[q.ID] = q.Class
	}
	type acc struct{ scored, passed int }
	byClass := make(map[Class]*acc, len(validClasses))
	// allAnswers, not just r.Questions: the research arm judges inside the comparison, so
	// counting only r.Questions printed no class rows at all for the only path that ships.
	for _, a := range r.allAnswers() {
		c, ok := classOf[a.QuestionID]
		if !ok {
			continue
		}
		bucket, ok := byClass[c]
		if !ok {
			bucket = &acc{}
			byClass[c] = bucket
		}
		bucket.scored += len(a.Judgement.Verdicts)
		bucket.passed += a.Judgement.PassCount()
	}
	out := make([]classRow, 0, len(byClass))
	for c, v := range byClass {
		if v.scored == 0 {
			continue
		}
		out = append(out, classRow{Class: c, Scored: v.scored, Passed: v.passed})
	}
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := groupRank(out[i].Class), groupRank(out[j].Class)
		if ri != rj {
			return ri < rj
		}
		return out[i].Class < out[j].Class
	})
	return out
}

// writeCitationResolvability renders the structural citation check.
//
// This is the check a benchmark can report without a rubric: whether a citation resolves to a
// place a reader can open. It is counted in code from the citation payload, so unlike every
// judged dimension it cannot be argued with by a model, and it distinguishes a suite whose
// faithfulness score rests on checkable citations from one whose does not.
func writeCitationResolvability(b *strings.Builder, c CitationResolvability) {
	if c.Total == 0 {
		return
	}
	b.WriteString("## Do the citations resolve?\n\n")
	b.WriteString("| Check | Citations | Rate |\n| --- | --- | --- |\n")
	fmt.Fprintf(b, "| Named a section or chapter | %d/%d | %.0f%% |\n", c.WithSection, c.Total, 100*c.Rate())
	fmt.Fprintf(b, "| Carried a link a reader can follow | %d/%d | %.0f%% |\n",
		c.WithLink, c.Total, 100*rateOf(c.WithLink, c.Total))
	fmt.Fprintf(b, "| Had stored text to check the claim against | %d/%d | %.0f%% |\n",
		c.WithText, c.Total, 100*rateOf(c.WithText, c.Total))
	b.WriteString("\nCounted in code from the citation payload, not judged. A citation naming only a " +
		"title sends a reader to a whole book; one naming a section sends them to the argument. " +
		"This is the check that holds whether the prose around it is any good.\n\n")
}

// rateOf is a proportion guarded against a zero denominator.
func rateOf(n, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(n) / float64(total)
}

// writeJudgedByClass renders the per-class judged table.
func writeJudgedByClass(b *strings.Builder, rows []classRow) {
	if len(rows) == 0 {
		return
	}
	b.WriteString("### Judged by class\n\n")
	b.WriteString("| Class | Passed | Rate |\n| --- | --- | --- |\n")
	for _, row := range rows {
		fmt.Fprintf(b, "| %s | %d/%d | %.0f%% |\n", row.Class, row.Passed, row.Scored, 100*row.Rate())
	}
	b.WriteString("\nPer class rather than pooled, because the classes measure different things and " +
		"an average would let a class that answers well carry one that does not. Work in the " +
		"corpus failing here is the failure that a healthy overall score used to hide.\n\n")
}

// groupRank is the declared position of a group in its report, or a large value
// when the group has no declared order.
func groupRank[G comparable](g G) int {
	switch v := any(g).(type) {
	case Class:
		switch v {
		case ClassWorkInCorpus:
			return 0
		case ClassWorkAbsent:
			return 1
		case ClassGeneral:
			return 2
		}
	case Kind:
		for i, k := range kindOrder {
			if k == v {
				return i
			}
		}
	}
	return 100
}

// kindOrder is the order kinds appear in a report, following the intent's list.
var kindOrder = []Kind{
	KindLookup, KindMultiHop, KindTemporal, KindComparative,
	KindTheory, KindAttribution, KindUnanswerable,
}

func writeTypeBreakdown(b *strings.Builder, m map[string]*Scores) {
	writeBreakdown(b, "By content type", m)
}

// sortedCutoffs returns Cutoffs in ascending depth, independent of declaration
// order, so the rendered tables never reorder.
func sortedCutoffs() []int {
	out := append([]int(nil), Cutoffs...)
	sort.Ints(out)
	return out
}
