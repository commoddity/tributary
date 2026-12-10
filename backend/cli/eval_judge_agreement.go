package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/model"
	internprompts "github.com/commoddity/tributary/backend/prompts"
)

// evalJudgeAgreement re-scores the same answers several times to measure the judge itself.
//
// Every judged number in the project depends on a judge nobody has checked against a person.
// This is the cheapest check available and it needs no human: submit identical text to the same
// judge and see whether it returns identical verdicts. The share that changes is the instrument's
// noise floor, and no difference smaller than it can be called a finding.
func evalJudgeAgreement(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval judge-agreement", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	configFlag := fs.String("config", "", "config file")
	reportPath := fs.String("report", "", "report.json from a judged run")
	outPath := fs.String("out", "", "file to write the comparison to")
	runs := fs.Int("runs", 3, "how many times to re-score each answer")
	limit := fs.Int("limit", 3, "how many answers to re-score")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, evalUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval judge-agreement flags: %v\n", err)
		return 2
	}
	if strings.TrimSpace(*reportPath) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval judge-agreement needs --report\n\n%s", evalUsage)
		return 2
	}
	if *runs < 2 {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: --runs must be at least 2\n")
		return 2
	}

	raw, err := os.ReadFile(*reportPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: read report: %v\n", err)
		return 1
	}
	var rep evals.Report
	if err := json.Unmarshal(raw, &rep); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: parse report: %v\n", err)
		return 1
	}

	// The answers live under a comparison baseline for the research arm, and directly in
	// Questions for a single-arm run. Both are read, because this is about the judge and not
	// about which arm produced the text.
	answers := append([]evals.Answer(nil), rep.Questions...)
	if rep.Comparison != nil {
		for _, b := range rep.Comparison.Baselines {
			answers = append(answers, b.Answers...)
		}
	}
	// Only answers that were judged and carry passages can be re-scored: a plain-model answer
	// has no passages, so the citation dimensions would fail for want of evidence rather than
	// for anything the judge decided.
	usable := make([]evals.Answer, 0, len(answers))
	for _, a := range answers {
		if a.Err == "" && strings.TrimSpace(a.Text) != "" && len(a.Passages) > 0 {
			usable = append(usable, a)
		}
	}
	if len(usable) == 0 {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: this report has no judged answers with passages "+
			"to re-score; use a run with --baselines research\n")
		return 1
	}
	if *limit > 0 && len(usable) > *limit {
		usable = usable[:*limit]
	}

	// The question is needed for the rubric, and the report carries its own set so the file
	// stays usable after the set on disk has changed.
	byID := make(map[string]evals.Question, len(rep.QuestionSet))
	for _, q := range rep.QuestionSet {
		byID[q.ID] = q
	}

	cfg, err := config.Load(config.PathFromFlag(*configFlag))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	handler := logx.NewHandler(stderr, cfg.LogLevel)
	log := logx.WithComponent(handler, "eval")

	ctx := context.Background()
	st, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: database unavailable (%s)\n", databaseLabel(cfg.DatabaseURL))
		return 1
	}
	defer st.Close()

	chain, err := model.NewChainFromConfig(ctx, cfg.Models, cfg.ModelAPIKeys, &model.RefusalDetector{}, nil)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	judge := evals.NewRunner(evals.Options{
		Chain: chain, Prompts: internprompts.Loader{}, Log: log,
		Prices:    model.NewPricesFromConfig(cfg.Models),
		JudgeRole: model.RoleUtility,
	})

	// outcomes[d][answerIndex] is the sequence of pass/fail the judge returned for that
	// dimension of that answer.
	outcomes := make(map[evals.Dimension]map[int][]bool)
	agreement := evals.JudgeAgreement{
		Label: rep.Set, Answers: len(usable), Runs: *runs,
	}

	for run := 0; run < *runs; run++ {
		for i, a := range usable {
			q, ok := byID[a.QuestionID]
			if !ok {
				// A report written before the set was recorded in it still has answers worth
				// re-scoring, but without the question the rubric dimensions are a guess.
				continue
			}
			scored := judge.JudgeAnswer(ctx, q, a, false)
			if scored.Err != "" {
				agreement.Errors++
				log.Warn("judge_agreement", "answer", a.QuestionID, "error", scored.Err)
				continue
			}
			for _, v := range scored.Judgement.Verdicts {
				if outcomes[v.Dimension] == nil {
					outcomes[v.Dimension] = make(map[int][]bool)
				}
				outcomes[v.Dimension][i] = append(outcomes[v.Dimension][i], v.Pass)
			}
		}
		log.Info("judge_agreement", "run", run+1, "of", *runs)
	}

	for d, byAnswer := range outcomes {
		for _, passes := range byAnswer {
			agreement.AddVerdict(d, passes)
		}
	}

	doc := evals.RenderJudgeAgreement(agreement)
	if *outPath != "" {
		if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: create out dir: %v\n", err)
			return 1
		}
		if err := os.WriteFile(*outPath, []byte(doc), 0o644); err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: write: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "judge agreement: %s\n\n", *outPath)
	}
	_, _ = fmt.Fprint(stdout, doc)
	return 0
}
