package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/model"
	internprompts "github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/stack"
	usagepkg "github.com/commoddity/tributary/backend/usage"
)

const regressionUsage = `Usage: tributary eval regression --set PATH --max-cost USD [flags]

An operator-started regression pass over a question set. It runs the existing
eval run baselines and reports the billed cost and whether the pass completed.
It is never invoked by tests, lint or CI.

  --config PATH     config file (env TRIBUTARY_CONFIG, default tributary.yaml)
  --set PATH        question set YAML (required)
  --out DIR         output directory (default ` + evals.PrivateOutDir + `)
  --max-cost USD    stop before exceeding this spend (required, must be positive)
  --baselines LIST  comma-separated baselines to run (default research)
  --judge-role R    model role used for judging (chat or utility, default utility)
  --judge-votes N   reading-dimension judge votes (default 3, majority wins)
  --clarify-unit U  clarification arm: chunk (default) supplies each cited chunk's body,
                    section expands its parent section instead
  --clarify-budget-tokens N  clarification passage budget; 0 uses chat.context_budget_tokens
  --dry-run         print the plan and exit without calling a model
  --api-url URL     drive research jobs through a live API server (profiling)
  --api-client-id   client id for API-mode eval (default identity.eval_client_id)
  --api-client-secret  client secret for API-mode eval (default env)
`

type regressionArgs struct {
	configPath          string
	setPath             string
	outDir              string
	maxCost             float64
	baselines           []evals.Baseline
	judgeRole           string
	judgeVotes          int
	dryRun              bool
	rejudge             bool
	apiOptions          evalAPIOptions
	clarifyUnit         string
	clarifyBudgetTokens int
}

func parseRegressionFlags(args []string) (regressionArgs, int) {
	fs := flag.NewFlagSet("eval regression", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	configFlag := fs.String("config", "", "config file")
	setPath := fs.String("set", "", "question set YAML")
	outDir := fs.String("out", "", "output directory")
	maxCost := fs.Float64("max-cost", 0, "maximum spend in USD")
	baselines := fs.String("baselines", string(evals.BaselineResearch), "baselines to run")
	judgeRole := fs.String("judge-role", string(model.RoleUtility), "model role used for judging")
	judgeVotes := fs.Int("judge-votes", 3, "reading-dimension judge votes (majority wins)")
	dryRun := fs.Bool("dry-run", false, "print the plan and exit without calling a model")
	rejudge := fs.Bool("rejudge", false, "re-judge the latest stored report for each question with the current passage resolution instead of running research")
	clarifyUnit := fs.String("clarify-unit", string(clarify.SelectionUnitChunk), "clarification unit: chunk or section")
	clarifyBudgetTokens := fs.Int("clarify-budget-tokens", 0, "clarification budget tokens; 0 uses the config")
	apiURL := fs.String("api-url", "", "live API base URL for API-mode eval (profiling)")
	apiClientID := fs.String("api-client-id", "", "client id for API-mode eval")
	apiClientSecret := fs.String("api-client-secret", "", "client secret for API-mode eval")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return regressionArgs{}, -1
		}
		return regressionArgs{}, 2
	}
	if fs.NArg() > 0 || strings.TrimSpace(*setPath) == "" || *maxCost <= 0 {
		return regressionArgs{}, 2
	}
	list, err := evals.ParseBaselines(*baselines)
	if err != nil {
		return regressionArgs{}, 2
	}
	unit := clarify.SelectionUnit(strings.TrimSpace(*clarifyUnit))
	if unit != clarify.SelectionUnitChunk && unit != clarify.SelectionUnitSection {
		return regressionArgs{}, 2
	}
	if *clarifyBudgetTokens < 0 {
		return regressionArgs{}, 2
	}
	if *judgeVotes < 1 {
		return regressionArgs{}, 2
	}
	if len(list) == 0 {
		list = []evals.Baseline{evals.BaselineResearch}
	}
	return regressionArgs{
		configPath: *configFlag, setPath: *setPath, outDir: *outDir, maxCost: *maxCost,
		baselines: list, judgeRole: *judgeRole, judgeVotes: *judgeVotes, dryRun: *dryRun, rejudge: *rejudge,
		apiOptions:          evalAPIOptions{URL: *apiURL, ClientID: *apiClientID, ClientSecret: *apiClientSecret},
		clarifyUnit:         *clarifyUnit,
		clarifyBudgetTokens: *clarifyBudgetTokens,
	}, 0
}

func evalRegression(args []string, stdout, stderr io.Writer) int {
	opts, code := parseRegressionFlags(args)
	if code == -1 {
		_, _ = fmt.Fprint(stdout, regressionUsage)
		return 0
	}
	if code == 2 {
		_, _ = fmt.Fprintf(stderr,
			"tributary: eval regression needs --set, a positive --max-cost, and known baselines\n%s", regressionUsage)
		return 2
	}
	set, err := evals.Load(opts.setPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	pass := evals.RegressionPass{Set: set, SetPath: opts.setPath, MaxCost: opts.maxCost, Baselines: opts.baselines}
	if err := pass.Validate(); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 2
	}
	if opts.dryRun {
		_, _ = fmt.Fprintf(stdout, "regression pass: %d question(s), cap $%.2f, baseline(s) %v\n",
			len(set.Questions), opts.maxCost, opts.baselines)
		return 0
	}
	resolvedOut, err := evals.OutputDir(opts.setPath, opts.outDir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 2
	}
	opts.outDir = resolvedOut
	res, err := runRegressionPass(context.Background(), opts, set, stdout, stderr)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "%s\nreport: %s\n", res.Summary(), opts.outDir+"/report.md")
	if !res.Completed {
		return 1
	}
	return 0
}

func runRejudgePass(ctx context.Context, d evalRetrievalDeps, set evals.Set, opts regressionArgs, stdout, stderr io.Writer) (evals.RegressionResult, error) {
	chain, err := model.NewChainFromConfig(ctx, d.cfg.Models, d.cfg.ModelAPIKeys, &model.RefusalDetector{}, usagepkg.ChainRecorder{})
	if err != nil {
		return evals.RegressionResult{}, fmt.Errorf("evals: build chain for rejudge: %w", err)
	}
	owner := "eval-" + evals.HashFilePath(opts.setPath)
	jobs, err := d.st.ListResearchJobs(ctx, owner, 100)
	if err != nil {
		return evals.RegressionResult{}, fmt.Errorf("evals: list jobs for rejudge: %w", err)
	}
	latest := map[string]uuid.UUID{}
	for _, job := range jobs {
		if _, ok := latest[job.Question]; !ok {
			latest[job.Question] = job.ID
		}
	}
	judge := evals.NewRunner(evals.Options{
		Set: set, Chain: chain, Prompts: internprompts.Loader{}, Log: d.log,
		Prices: d.priceTable(), MaxCost: evals.USD(opts.maxCost), JudgeRole: model.RoleJudge,
		JudgeVotes: opts.judgeVotes,
	})
	out := evals.BaselineResult{Baseline: evals.BaselineResearch}
	spent := 0.0
	for _, q := range set.Questions {
		if !q.Scorable() || q.Mode != evals.ModeResearch {
			continue
		}
		id, ok := latest[q.Question]
		if !ok {
			out.Notes = append(out.Notes, fmt.Sprintf("%s: no stored job for this question", q.ID))
			continue
		}
		rep, rerr := d.st.LatestReport(ctx, id)
		if rerr != nil {
			out.Notes = append(out.Notes, fmt.Sprintf("%s: report unreadable: %v", q.ID, rerr))
			continue
		}
		texts, missing := evidenceSourceTexts(ctx, d.st, id, rep)
		if len(missing) > 0 {
			rows, terr := d.st.ListChunkTexts(ctx, missing)
			if terr != nil {
				out.Notes = append(out.Notes, fmt.Sprintf("%s: source text unavailable: %v", q.ID, terr))
			}
			for _, row := range rows {
				texts[row.ID] = row.Text
			}
		}
		resolve := func(_ int64, chunkID int64) (string, bool) {
			t, ok := texts[chunkID]
			return t, ok && strings.TrimSpace(t) != ""
		}
		ans := evals.ReportToAnswerWithSources(q, rep, resolve)
		ans.Report = &rep
		ans = judge.JudgeAnswer(ctx, q, ans, false)
		out.Answers = append(out.Answers, ans)
		spent += evals.Cost(ans, d.priceTable())
		_, _ = fmt.Fprintf(stdout, "%-40s %d/%d dimensions\n", q.ID, ans.Judgement.PassCount(), len(ans.Judgement.Verdicts))
	}
	out.CostUSD = spent
	out.Dimensions = dimensionRatesOf(out.Answers)
	cmp := &evals.Comparison{Baselines: []evals.BaselineResult{out}}
	doc := evals.Report{
		Set:         set.Name,
		Description: set.Description,
		StartedAt:   time.Now().UTC().Format(time.RFC3339),
		QuestionSet: set.Questions,
		Config: evals.RunConfig{
			EmbeddingModel: d.cfg.EmbedModel,
			Reranker:       d.cfg.RerankModel,
			SetPathHash:    evals.HashFilePath(opts.setPath),
			SetQuestions:   len(set.Questions),
		},
		Comparison: cmp,
	}
	doc.Config.JudgeProvider, doc.Config.JudgeModel = doc.JudgeOf()
	doc.Config.JudgeRole = opts.judgeRole
	doc.Finish()
	if err := doc.Write(opts.outDir); err != nil {
		return evals.RegressionResult{}, err
	}
	pass := evals.RegressionPass{Set: set, SetPath: opts.setPath, MaxCost: opts.maxCost, Baselines: opts.baselines}
	return evals.NewRegressionResult(pass, spent, 0, len(out.Answers),
		[]evals.RegressionArm{{Baseline: evals.BaselineResearch, CostUSD: spent, Scored: len(out.Answers)}}, nil), nil
}

func runRegressionPass(ctx context.Context, opts regressionArgs, set evals.Set, stdout, stderr io.Writer) (evals.RegressionResult, error) {
	cfg, err := config.Load(config.PathFromFlag(opts.configPath))
	if err != nil {
		return evals.RegressionResult{}, err
	}
	handler := logx.NewHandler(stderr, cfg.LogLevel)
	log := logx.WithComponent(handler, "eval")
	if cfg.DatabaseURL == "" {
		return evals.RegressionResult{}, fmt.Errorf("database url is not configured; set TRIBUTARY_DB__URL")
	}
	dbURL, err := preflightDatabase(ctx, cfg.DatabaseURL)
	if err != nil {
		return evals.RegressionResult{}, err
	}
	st, err := store.Open(ctx, dbURL)
	if err != nil {
		return evals.RegressionResult{}, fmt.Errorf("database unavailable (%s)", databaseLabel(cfg.DatabaseURL))
	}
	defer st.Close()
	emb, err := stack.NewEmbedder(cfg)
	if err != nil {
		return evals.RegressionResult{}, err
	}
	retriever, err := stack.NewRetrieverWithKeep(cfg, st, emb, handler, evals.DeepestCutoff())
	if err != nil {
		return evals.RegressionResult{}, err
	}
	d := evalRetrievalDeps{
		set: set, setPath: opts.setPath, outDir: opts.outDir, cfg: cfg, st: st,
		retriever: retriever, log: log, stdout: stdout, stderr: stderr,
		apiOptions:          opts.apiOptions,
		clarifyUnit:         clarify.SelectionUnit(opts.clarifyUnit),
		clarifyBudgetTokens: opts.clarifyBudgetTokens,
		judgeVotes:          opts.judgeVotes,
	}
	if opts.rejudge {
		return runRejudgePass(ctx, d, set, opts, stdout, stderr)
	}
	d.judgeVotes = opts.judgeVotes
	cmp, err := evalBaselines(ctx, d, opts.baselines, opts.maxCost)
	if err != nil {
		return evals.RegressionResult{}, err
	}
	totalCost := 0.0
	skipped := 0
	scored := 0
	arms := make([]evals.RegressionArm, 0, len(cmp.Baselines))
	for _, b := range cmp.Baselines {
		totalCost += b.CostUSD
		count := len(b.Answers)
		arms = append(arms, evals.RegressionArm{Baseline: b.Baseline, CostUSD: b.CostUSD, Scored: count})
		for _, a := range b.Answers {
			if a.Err != "" {
				skipped++
			} else {
				scored++
			}
		}
	}
	doc := evals.Report{
		Set:         set.Name,
		Description: set.Description,
		StartedAt:   time.Now().UTC().Format(time.RFC3339),
		QuestionSet: set.Questions,
		Config: evals.RunConfig{
			EmbeddingModel: cfg.EmbedModel,
			Reranker:       cfg.RerankModel,
			SetPathHash:    evals.HashFilePath(opts.setPath),
			SetQuestions:   len(set.Questions),
		},
		Comparison: cmp,
	}
	doc.Config.JudgeProvider, doc.Config.JudgeModel = doc.JudgeOf()
	doc.Config.JudgeRole = opts.judgeRole
	doc.Finish()
	if err := doc.Write(opts.outDir); err != nil {
		return evals.RegressionResult{}, err
	}
	pass := evals.RegressionPass{Set: set, SetPath: opts.setPath, MaxCost: opts.maxCost, Baselines: opts.baselines}
	return evals.NewRegressionResult(pass, totalCost, skipped, scored, arms, nil), nil
}
