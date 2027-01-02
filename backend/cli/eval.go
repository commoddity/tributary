package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/model"
	internprompts "github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/research"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/stack"
	usagepkg "github.com/commoddity/tributary/backend/usage"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.yaml.in/yaml/v4"
)

const evalUsage = `Usage: tributary eval run --set PATH [flags]
       tributary eval labels --set PATH [--out FILE]
       tributary eval publish-check --report FILE --set PATH
       tributary eval label-sheet --report FILE --out DIR [--set PATH]
       tributary eval reader-review --report FILE --out FILE [--limit N]
       tributary eval reports --report FILE --out FILE [--limit N]
       tributary eval question-import --sheet FILE --out FILE [--name NAME]
       tributary eval question-import --csv FILE   --out FILE [--name NAME]
       tributary eval label-import --sheet FILE --out FILE
       tributary eval replay --job ID [--reps N] [--temperature T]
       tributary eval judge-agreement --report FILE [--runs N] [--limit N]
       tributary eval compare --group LABEL=DIR [--group LABEL=DIR ...]
       tributary eval controls make --report FILE [--report FILE ...] --out DIR [flags]
       tributary eval floor show  [--floor FILE]
       tributary eval floor check --controls DIR --label NAME
       tributary eval floor gap   --controls DIR --label NAME --dimension D
       tributary eval floor set   --controls DIR --label NAME --yes [--target D=0.95]
       tributary eval regression  --set PATH --max-cost USD [--baselines LIST]

Scores a question set: retrieval metrics with --retrieval-only, or answers plus
judged rubric scores.

  --config PATH     config file (env TRIBUTARY_CONFIG, default tributary.yaml)
  --set PATH        question set YAML (required)
  --out DIR         output directory (default ` + evals.PrivateOutDir + `; a set
                    outside ` + evals.PublicSetDir + ` may write nowhere else)
  --max-cost USD    stop before exceeding this spend (default 2.00)
  --judge-role R    model role used for judging (chat or utility, default utility)
  --judge-votes N   reading-dimension judge votes (default 3, majority wins)
  --retrieval-only  score retrieval only: no answer and no judge call
  --only ID         run only the question with this id
  --dry-run         print the planned calls and estimated cost, then exit
  --api-url URL     drive research jobs through a live API server (profiling)
  --api-client-id   client id for API-mode eval (default identity.eval_client_id)
  --api-client-secret  client secret for API-mode eval (default env)

Baselines (--baselines) and model sweeps (--models) are not built yet and are
rejected rather than ignored.

'eval labels' writes a calibration skeleton for the set: every question with the
dimensions it is scored on, for a person to fill in. It refuses to overwrite an
existing labels file.
`

func evalRun(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval run", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	configFlag := fs.String("config", "", "config file")
	setPath := fs.String("set", "", "question set YAML")
	outDir := fs.String("out", "", "output directory (default "+evals.PrivateOutDir+"; a private set may write nowhere else)")
	maxCost := fs.Float64("max-cost", 2.00, "maximum spend in USD")
	judgeRole := fs.String("judge-role", string(model.RoleJudge), "model role used for judging")
	judgeVotes := fs.Int("judge-votes", 3, "reading-dimension judge votes (majority wins)")
	only := fs.String("only", "", "run only the question with this id")
	dryRun := fs.Bool("dry-run", false, "print the plan and estimated cost, then exit")
	retrievalOnly := fs.Bool("retrieval-only", false, "score retrieval only: no answer and no judge call")
	noPricing := fs.Bool("no-pricing", false, "do not price calls from the rate table; report no cost and ignore --max-cost")
	baselines := fs.String("baselines", "", "baselines to compare against")
	sweepModels := fs.String("models", "", "chat models to sweep, as provider/model pairs")
	rerankers := fs.String("rerankers", "", "rerankers to sweep; empty uses the configured one")
	apiURL := fs.String("api-url", "", "live API base URL for API-mode eval (profiling)")
	apiClientID := fs.String("api-client-id", "", "client id for API-mode eval")
	apiClientSecret := fs.String("api-client-secret", "", "client secret for API-mode eval")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, evalUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary: eval flags: %v\n", err)
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "tributary: eval run does not take arguments")
		return 2
	}
	if strings.TrimSpace(*setPath) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary: eval run needs --set\n\n%s", evalUsage)
		return 2
	}
	if *maxCost <= 0 {
		_, _ = fmt.Fprintln(stderr, "tributary: eval run needs a positive --max-cost")
		return 2
	}
	if *judgeVotes < 1 {
		_, _ = fmt.Fprintln(stderr, "tributary: eval run needs --judge-votes of at least 1")
		return 2
	}
	baselineList, err := evals.ParseBaselines(*baselines)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 2
	}
	modelSweep, err := parseModelList(*sweepModels)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 2
	}
	rerankerSweep := splitList(*rerankers)

	set, err := evals.Load(*setPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	resolvedOut, err := evals.OutputDir(*setPath, *outDir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 2
	}
	*outDir = resolvedOut
	if *only != "" {
		filtered, ok := set.Only(*only)
		if !ok {
			_, _ = fmt.Fprintf(stderr, "tributary: no question with id %q\n", *only)
			return 2
		}
		set = filtered
	}

	if *dryRun {
		return evalDryRun(set, *setPath, *outDir, *maxCost, stdout)
	}

	cfg, err := config.Load(config.PathFromFlag(*configFlag))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	handler := logx.NewHandler(stderr, cfg.LogLevel)
	log := logx.WithComponent(handler, "eval")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if cfg.DatabaseURL == "" {
		_, _ = fmt.Fprintln(stderr, "tributary: database url is not configured; set TRIBUTARY_DB__URL")
		return 1
	}
	dbURL, err := preflightDatabase(ctx, cfg.DatabaseURL)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	st, err := store.Open(ctx, dbURL)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: database unavailable (%s)\n", databaseLabel(cfg.DatabaseURL))
		return 1
	}
	defer st.Close()

	emb, err := stack.NewEmbedder(cfg)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	retriever, err := stack.NewRetrieverWithKeep(cfg, st, emb, handler, evals.DeepestCutoff())
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	if *retrievalOnly {
		return evalScoreRetrieval(ctx, evalRetrievalDeps{
			set: set, setPath: *setPath, outDir: *outDir, cfg: cfg, st: st,
			retriever: retriever, log: log, stdout: stdout, stderr: stderr,
			apiOptions: evalAPIOptions{URL: *apiURL, ClientID: *apiClientID, ClientSecret: *apiClientSecret},
		})
	}
	if len(baselineList) > 0 || len(modelSweep) > 0 {
		return evalCompare(ctx, evalRetrievalDeps{
			set: set, setPath: *setPath, outDir: *outDir, cfg: cfg, st: st,
			retriever: retriever, log: log, stdout: stdout, stderr: stderr,
			apiOptions: evalAPIOptions{URL: *apiURL, ClientID: *apiClientID, ClientSecret: *apiClientSecret},
			judgeVotes: *judgeVotes,
		}, baselineList, modelSweep, rerankerSweep, *maxCost)
	}
	chain, err := model.NewChainFromConfig(ctx, cfg.Models, cfg.ModelAPIKeys, &model.RefusalDetector{}, nil)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	if len(chain.Chat) == 0 {
		_, _ = fmt.Fprintln(stderr, "tributary: eval needs a configured chat provider")
		return 1
	}

	prices := model.NewPricesFromConfig(cfg.Models)
	if err := evals.RequirePrices(prices, evalModelRefs(chain, model.Role(*judgeRole))); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}

	var prompts internprompts.Loader
	if _, err := prompts.Text("eval_judge.prompt"); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: eval judge prompt missing: %v\n", err)
		return 1
	}
	answerVersion, _ := prompts.Version("chat_answer.prompt")
	judgeVersion, _ := prompts.Version("eval_judge.prompt")

	engine := clarify.NewEngine(retriever, chain, log, cfg.SearchKeep)
	engine.Budget = reading.Budget{
		Tokens:      cfg.ChatContextBudgetTokens,
		MinPassages: cfg.ChatMinPassages,
	}

	runner := evals.NewRunner(evals.Options{
		Set: set, Engine: engine, Chain: chain, Prompts: prompts, Log: log,
		Prices:     prices,
		MaxCost:    evals.USD(*maxCost),
		NoPricing:  *noPricing,
		JudgeRole:  model.Role(*judgeRole),
		JudgeVotes: *judgeVotes,
		OnQuestion: func(done, total int, a evals.Answer) {
			verdict := fmt.Sprintf("%d/%d dimensions", a.Judgement.PassCount(), len(a.Judgement.Verdicts))
			if a.Err != "" {
				verdict = "failed: " + a.Err
			}
			_, _ = fmt.Fprintf(stdout, "[%d/%d] %-40s %s\n", done, total, a.QuestionID, verdict)
		},
	})
	report, err := runner.Run(ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: eval run: %v\n", err)
		return 1
	}
	report.StartedAt = time.Now().UTC().Format(time.RFC3339)
	report.AnswerPrompt = answerVersion
	report.JudgePrompt = judgeVersion
	report.Config.JudgeProvider = judgeProviderOf(chain, model.Role(*judgeRole))
	report.Config.JudgeModel = judgeModelOf(chain, model.Role(*judgeRole))
	report.Config.JudgeRole = *judgeRole
	report.Config.JudgePromptVersion = judgeVersion
	report.Config.SetQuestions = len(set.Questions)
	report.Config.EmbeddingModel = cfg.EmbedModel
	report.Config.Reranker = cfg.RerankModel
	report.Config.RetrievalLimit = evals.DeepestCutoff()
	report.Config.Keep = cfg.SearchKeep
	report.Config.MaxPerDocument = cfg.SearchMaxPerDocument
	report.Config.SetPathHash = evals.HashFilePath(*setPath)
	report.Warnings = goldWarnings(ctx, st, set)
	if len(report.Warnings) > 0 {
		for _, w := range report.Warnings {
			_, _ = fmt.Fprintf(stderr, "tributary: warning: %s\n", w)
		}
	}

	if cal := calibrate(set, *setPath, report, stderr); cal != nil {
		report.Calibration = cal
	}

	if err := report.Write(*outDir); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	log.Info("eval_run",
		"outcome", "complete",
		"questions", len(report.Questions),
		"passed", report.PassCount,
		"dimensions", report.DimCount,
		"cost_usd", report.TotalCostUSD,
		"out", *outDir)
	_, _ = fmt.Fprintf(stdout, "%d/%d dimensions passed across %d questions; $%.4f\nreport: %s\n",
		report.PassCount, report.DimCount, len(report.Questions), report.TotalCostUSD,
		filepath.Join(*outDir, "report.md"))
	return 0
}

// evalRetrievalDeps carries what a retrieval-only run needs, which is everything
// except a model: no chain, no prompt and no judge.
type evalRetrievalDeps struct {
	set                 evals.Set
	setPath             string
	outDir              string
	cfg                 config.Config
	st                  *store.Store
	retriever           search.Retriever
	log                 *slog.Logger
	stdout              io.Writer
	stderr              io.Writer
	prices              *model.PriceTable
	apiOptions          evalAPIOptions
	clarifyUnit         clarify.SelectionUnit
	clarifyBudgetTokens int
	judgeVotes          int
}

func (d evalRetrievalDeps) priceTable() model.PriceTable {
	if d.prices != nil {
		return *d.prices
	}
	return model.NewPricesFromConfig(d.cfg.Models)
}

func (d evalRetrievalDeps) writeCoverage(questionID string, coverage *research.Coverage) {
	dir := filepath.Join(d.outDir, "coverage")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	raw, err := json.MarshalIndent(coverage, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(dir, questionID+".json"), raw, 0o600)
}

func (d evalRetrievalDeps) writeBundle(questionID string, bundle research.Bundle) {
	dir := filepath.Join(d.outDir, "bundles")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	raw, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(dir, questionID+".json"), raw, 0o600)
}

// evalScoreRetrieval runs the retrieval-only path and writes its report.
func evalScoreRetrieval(ctx context.Context, d evalRetrievalDeps) int {
	run := evals.NewRetrievalRunner(evals.RetrievalOptions{
		Set:       d.set,
		Retriever: d.retriever,
		Log:       d.log,
		Resolve: func(ctx context.Context, keys []string) (map[string]evals.DocumentRef, error) {
			return resolveGold(ctx, d.st, keys)
		},
		Name: func(ctx context.Context, id int64) (evals.DocumentRef, bool) {
			return nameDocument(ctx, d.st, id)
		},
	})
	report, err := run.Run(ctx)
	if err != nil {
		_, _ = fmt.Fprintf(d.stderr, "tributary: eval retrieval: %v\n", err)
		return 1
	}
	doc := evals.Report{
		Set:         d.set.Name,
		Description: d.set.Description,
		StartedAt:   time.Now().UTC().Format(time.RFC3339),
		QuestionSet: d.set.Questions,
		Config: evals.RunConfig{
			EmbeddingModel: d.cfg.EmbedModel,
			Reranker:       d.cfg.RerankModel,
			RetrievalLimit: evals.DeepestCutoff(),
			Keep:           d.cfg.SearchKeep,
			MaxPerDocument: d.cfg.SearchMaxPerDocument,
			SetPathHash:    evals.HashFilePath(d.setPath),
			SetQuestions:   len(d.set.Questions),
		},
		Retrieval: report,
		Warnings:  report.Warnings,
	}
	if len(report.Warnings) > 0 {
		for _, w := range report.Warnings {
			_, _ = fmt.Fprintf(d.stderr, "tributary: warning: %s\n", w)
		}
	}
	if err := doc.Write(d.outDir); err != nil {
		_, _ = fmt.Fprintf(d.stderr, "tributary: %v\n", err)
		return 1
	}
	d.log.Info("eval_retrieval",
		"outcome", "complete",
		"scored", report.Scores.ScoredCount,
		"not_scored", report.Scores.NotScored,
		"recall_at_5", report.Scores.Recall[5],
		"ndcg_at_10", report.Scores.NDCG,
		"mrr", report.Scores.MRR,
		"out", d.outDir)
	_, _ = fmt.Fprintf(d.stdout, "retrieval: %d scored, %d excluded; recall@5 %.3f, nDCG@10 %.3f, MRR %.3f\nreport: %s\n",
		report.Scores.ScoredCount, report.Scores.NotScored,
		report.Scores.Recall[5], report.Scores.NDCG, report.Scores.MRR,
		filepath.Join(d.outDir, "report.md"))
	return 0
}

// parseModelList reads "provider/model" pairs, which is how a sweep names a chat
// model. A bare model id is rejected rather than guessed at a provider, because a
// wrong provider is a wrong run.
func parseModelList(list string) ([]evals.ComponentRef, error) {
	out := make([]evals.ComponentRef, 0, 4)
	for _, raw := range strings.Split(list, ",") {
		item := strings.TrimSpace(raw)
		if item == "" {
			continue
		}
		provider, model, ok := strings.Cut(item, "/")
		if !ok || strings.TrimSpace(provider) == "" || strings.TrimSpace(model) == "" {
			return nil, fmt.Errorf("evals: --models entry %q is not a provider/model pair", item)
		}
		out = append(out, evals.ComponentRef{Provider: strings.TrimSpace(provider), Model: strings.TrimSpace(model)})
	}
	return out, nil
}

// splitList reads a comma-separated flag value, dropping blanks.
func splitList(list string) []string {
	out := make([]string, 0, 4)
	for _, raw := range strings.Split(list, ",") {
		if item := strings.TrimSpace(raw); item != "" {
			out = append(out, item)
		}
	}
	return out
}

// evalBaselines runs the comparison arms.
func evalBaselines(ctx context.Context, d evalRetrievalDeps, baselines []evals.Baseline, maxCost float64) (*evals.Comparison, error) {
	cmp := &evals.Comparison{}
	for _, b := range baselines {
		switch b {
		case evals.BaselineGrounded, evals.BaselinePlainLLM:
			res, err := evalAnswerBaseline(ctx, d, b, maxCost)
			if err != nil {
				return cmp, err
			}
			cmp.Baselines = append(cmp.Baselines, res)
		case evals.BaselineResearch:
			chain, cerr := model.NewChainFromConfig(ctx, d.cfg.Models, d.cfg.ModelAPIKeys, &model.RefusalDetector{}, usagepkg.ChainRecorder{})
			if cerr != nil {
				return cmp, fmt.Errorf("evals: build chain for research: %w", cerr)
			}
			res, rerr := evalResearchBaseline(ctx, d, chain, maxCost)
			if rerr != nil {
				return cmp, rerr
			}
			cmp.Baselines = append(cmp.Baselines, res)
		case evals.BaselineClarification:
			chain, cerr := model.NewChainFromConfig(ctx, d.cfg.Models, d.cfg.ModelAPIKeys, &model.RefusalDetector{}, usagepkg.ChainRecorder{})
			if cerr != nil {
				return cmp, fmt.Errorf("evals: build chain for clarification: %w", cerr)
			}
			res, rerr := evalClarificationBaseline(ctx, d, chain, maxCost)
			if rerr != nil {
				return cmp, rerr
			}
			cmp.Baselines = append(cmp.Baselines, res)
		default:
			return cmp, fmt.Errorf("evals: baseline %q has no arm in this command", b)
		}
	}
	return cmp, nil
}

// evalAnswerBaseline scores one answer-producing baseline.
func evalAnswerBaseline(ctx context.Context, d evalRetrievalDeps, b evals.Baseline, maxCost float64) (evals.BaselineResult, error) {
	out := evals.BaselineResult{Baseline: b}

	chain, err := model.NewChainFromConfig(ctx, d.cfg.Models, d.cfg.ModelAPIKeys, &model.RefusalDetector{}, nil)
	if err != nil {
		return out, fmt.Errorf("evals: build chain for %s: %w", b, err)
	}
	if len(chain.Chat) == 0 {
		return out, fmt.Errorf("evals: %s needs a configured chat provider", b)
	}

	runner := evals.NewRunner(evals.Options{
		Set: d.set, Chain: chain, Prompts: internprompts.Loader{}, Log: d.log,
		Prices:     model.NewPricesFromConfig(d.cfg.Models),
		MaxCost:    evals.USD(maxCost),
		JudgeRole:  model.RoleUtility,
		JudgeVotes: d.judgeVotes,
		Baseline:   b,
	})
	if b == evals.BaselineGrounded {
		engine := clarify.NewEngine(d.retriever, chain, d.log, d.cfg.SearchKeep)
		engine.Budget = reading.Budget{
			Tokens:      d.cfg.ChatContextBudgetTokens,
			MinPassages: d.cfg.ChatMinPassages,
		}
		runner = evals.NewRunner(evals.Options{
			Set: d.set, Engine: engine, Chain: chain, Prompts: internprompts.Loader{}, Log: d.log,
			Prices:     model.NewPricesFromConfig(d.cfg.Models),
			MaxCost:    evals.USD(maxCost),
			JudgeRole:  model.RoleJudge,
			JudgeVotes: d.judgeVotes,
		})
	}

	report, err := runner.Run(ctx)
	if err != nil {
		return out, fmt.Errorf("evals: %s run: %w", b, err)
	}
	out.CostUSD = report.TotalCostUSD
	out.Questions = len(report.Questions)
	out.Dimensions = dimensionRates(report)
	out.Answers = report.Questions
	if b.ScoresRetrieval() {
		if recall, ok := retrievalOf(d.set, out.Answers, d.st); ok {
			out.Recall = recall
			out.NDCG, out.MRR = 0, 0
		}
		out.Notes = append(out.Notes, goldWarnings(ctx, d.st, d.set)...)
	}
	return out, nil
}

// dimensionRates turns a judged report into per-dimension pass rates, which is the
// shape a comparison compares.
func dimensionRates(r evals.Report) map[evals.Dimension]*evals.DimensionAgreement {
	out := make(map[evals.Dimension]*evals.DimensionAgreement, len(evals.AllDimensions))
	for _, a := range r.Questions {
		if a.Err != "" {
			continue
		}
		for _, v := range a.Judgement.Verdicts {
			da, ok := out[v.Dimension]
			if !ok {
				da = &evals.DimensionAgreement{}
				out[v.Dimension] = da
			}
			da.Compared++
			if v.Pass {
				da.Agreed++
			}
		}
	}
	return out
}

type researchJobDriver interface {
	Start(ctx context.Context, owner, question, method string) (researchJob, error)
	Approve(ctx context.Context, owner string, id uuid.UUID) error
	RunJob(ctx context.Context, worker string, id uuid.UUID) (bool, error)
	State(ctx context.Context, id uuid.UUID) (string, error)
	Spend(ctx context.Context, id uuid.UUID) (float64, error)
	// Bundle returns the debug export for one job, so an eval run can keep the
	// evidence, prompts and trace beside its score.
	Bundle(ctx context.Context, id uuid.UUID) (research.Bundle, error)
}

type followUpDriver interface {
	StartFollowUp(ctx context.Context, owner string, parent uuid.UUID, question string) (researchJob, error)
}

type scopedDriver interface {
	StartScoped(ctx context.Context, owner, question, method string, focusWorks []string) (researchJob, error)
}

// researchJob is what the driver reports after creating a job.
type researchJob struct {
	ID    uuid.UUID
	State string
}

// researchServiceDriver adapts research.Service to researchJobDriver.
type researchServiceDriver struct {
	svc      *research.Service
	captured map[uuid.UUID]*research.Coverage
}

func (d *researchServiceDriver) CaptureCoverage(ctx context.Context, owner string, id uuid.UUID) error {
	view, err := d.svc.Get(ctx, owner, id)
	if err != nil || view.Checkpoint != store.CheckpointPostHarvest || view.Coverage == nil {
		return err
	}
	if d.captured == nil {
		d.captured = map[uuid.UUID]*research.Coverage{}
	}
	d.captured[id] = view.Coverage
	return nil
}

func (d *researchServiceDriver) capturedCoverage(id uuid.UUID) *research.Coverage {
	if d.captured == nil {
		return nil
	}
	return d.captured[id]
}

func (d *researchServiceDriver) Start(ctx context.Context, owner, question, method string) (researchJob, error) {
	if method == "" {
		method = "literature-review"
	}
	view, err := d.svc.Start(ctx, owner, nil, false, question, method)
	if err != nil {
		return researchJob{}, err
	}
	return researchJob{ID: view.ID, State: view.State}, nil
}

func (d *researchServiceDriver) StartScoped(ctx context.Context, owner, question, method string, focusWorks []string) (researchJob, error) {
	if method == "" {
		method = "literature-review"
	}
	view, err := d.svc.StartScoped(ctx, owner, nil, false, question, method, focusWorks, false, store.DefaultScope())
	if err != nil {
		return researchJob{}, err
	}
	return researchJob{ID: view.ID, State: view.State}, nil
}

func (d *researchServiceDriver) StartFollowUp(ctx context.Context, owner string, parent uuid.UUID, question string) (researchJob, error) {
	view, err := d.svc.StartFollowUp(ctx, owner, research.FollowUp{Parent: parent, Question: question})
	if err != nil {
		return researchJob{}, err
	}
	return researchJob{ID: view.ID, State: view.State}, nil
}

func (d *researchServiceDriver) Approve(ctx context.Context, owner string, id uuid.UUID) error {
	return d.svc.Engine.Approve(ctx, id, owner)
}

func (d *researchServiceDriver) RunJob(ctx context.Context, worker string, id uuid.UUID) (bool, error) {
	return d.svc.Engine.RunJob(ctx, worker, id)
}

func (d *researchServiceDriver) State(ctx context.Context, id uuid.UUID) (string, error) {
	job, err := d.svc.Engine.Backend.Get(ctx, id)
	if err != nil {
		return "", err
	}
	return job.State, nil
}

func (d *researchServiceDriver) Spend(ctx context.Context, id uuid.UUID) (float64, error) {
	job, err := d.svc.Engine.Backend.Get(ctx, id)
	if err != nil {
		return 0, err
	}
	return job.SpendUSD, nil
}

func (d *researchServiceDriver) Bundle(ctx context.Context, id uuid.UUID) (research.Bundle, error) {
	return d.svc.DebugJobBundle(ctx, id)
}

const maxResearchSteps = 40

const maxRetryableStepErrors = 3

// leaseHeldRetryWait is how long the eval driver waits when another worker holds
// the job's lease, before retrying the step itself.
var leaseHeldRetryWait = 2 * time.Second

// leaseHeldMaxWaits bounds consecutive lease-held waits one step may take.
var leaseHeldMaxWaits = 15

func driveResearchJobTimed(ctx context.Context, driver researchJobDriver, owner string, job researchJob, timing *timingRecorder, q evals.Question) (string, error) {
	if timing != nil {
		method := strings.TrimSpace(q.Method)
		if method == "" {
			method = "literature-review"
		}
		timing.start(q.ID, method, job.ID)
		timing.transition(job.ID, job.State)
		state, err := drivePolledResearchJob(ctx, driver, owner, job)
		timing.finish(job.ID, state)
		return state, err
	}
	return driveResearchJob(ctx, driver, owner, job)
}

// terminalJobState reports whether a state will not advance on its own.
func terminalJobState(state string) bool {
	switch state {
	case "done", "failed", "cancelled":
		return true
	}
	return false
}

// researchJobSpend returns a job's recorded spend, or zero when it cannot be read.
// A job that failed mid-run still spent money, so the caller counts whatever the
// driver reports even when the state is not done.
func researchJobSpend(ctx context.Context, driver researchJobDriver, id uuid.UUID) float64 {
	spend, err := driver.Spend(ctx, id)
	if err != nil {
		return 0
	}
	return spend
}

type coverageCapture interface {
	CaptureCoverage(ctx context.Context, owner string, id uuid.UUID) error
}

type coverageSource interface {
	capturedCoverage(id uuid.UUID) *research.Coverage
}

func recordedCoverage(driver researchJobDriver, id uuid.UUID) *research.Coverage {
	if src, ok := driver.(coverageSource); ok {
		return src.capturedCoverage(id)
	}
	return nil
}

func captureCheckpointCoverage(ctx context.Context, driver researchJobDriver, owner string, id uuid.UUID) {
	if cap, ok := driver.(coverageCapture); ok {
		_ = cap.CaptureCoverage(ctx, owner, id)
	}
}

// driveResearchJob advances one job to a terminal state and reports what stopped it.
func driveResearchJob(ctx context.Context, driver researchJobDriver, owner string, job researchJob) (string, error) {
	captureCheckpointCoverage(ctx, driver, owner, job.ID)
	if err := driver.Approve(ctx, owner, job.ID); err != nil {
		return "", fmt.Errorf("approve: %w", err)
	}
	approved := make(map[string]bool, 4)
	approved["start"] = true
	stepErrors := 0
	leaseWaits := 0
	for step := 0; step < maxResearchSteps; step++ {
		state, serr := driver.State(ctx, job.ID)
		if serr != nil {
			return "", fmt.Errorf("read state before step %d: %w", step+1, serr)
		}
		if terminalJobState(state) {
			return state, nil
		}
		if state == "awaiting_review" && !approved[state] {
			captureCheckpointCoverage(ctx, driver, owner, job.ID)
			if err := driver.Approve(ctx, owner, job.ID); err != nil {
				return "", fmt.Errorf("approve in %q: %w", state, err)
			}
			approved[state] = true
		}
		ran, err := driver.RunJob(ctx, "eval", job.ID)
		if err != nil {
			after, serr := driver.State(ctx, job.ID)
			if serr != nil {
				return "", fmt.Errorf("read state after step %d: %w", step+1, serr)
			}
			if terminalJobState(after) {
				return after, nil
			}
			stepErrors++
			if after != state || stepErrors > maxRetryableStepErrors {
				return "", fmt.Errorf("step %d: %w", step+1, err)
			}
			continue
		}
		stepErrors = 0
		if !ran {
			state, serr = driver.State(ctx, job.ID)
			if serr != nil {
				return "", fmt.Errorf("read state after step %d: %w", step+1, serr)
			}
			if terminalJobState(state) {
				return state, nil
			}
			if leaseWaits < leaseHeldMaxWaits {
				leaseWaits++
				select {
				case <-ctx.Done():
					return "", ctx.Err()
				case <-time.After(leaseHeldRetryWait):
				}
				step--
				continue
			}
			return "", fmt.Errorf("stalled in %q after step %d", state, step+1)
		}
		leaseWaits = 0
	}
	return "", fmt.Errorf("did not finish within %d steps", maxResearchSteps)
}

type finishedJob struct {
	ID       uuid.UUID
	Question string
	Report   report.Report
}

func reportTitles(rep report.Report) []string {
	seen := make(map[string]bool, len(rep.Sources))
	out := make([]string, 0, len(rep.Sources))
	for _, src := range rep.Sources {
		title := strings.TrimSpace(src.Title)
		if title == "" || seen[title] {
			continue
		}
		seen[title] = true
		out = append(out, title)
	}
	return out
}

func startResearchJob(ctx context.Context, driver researchJobDriver, owner string, q evals.Question, finished map[string]finishedJob) (researchJob, error) {
	parentID := strings.TrimSpace(q.FollowUpOf)
	if parentID == "" {
		method := strings.TrimSpace(q.Method)
		if method == "" {
			method = "literature-review"
		}
		if len(q.Works) > 0 {
			if scoped, ok := driver.(scopedDriver); ok {
				return scoped.StartScoped(ctx, owner, q.Question, method, q.Works)
			}
		}
		return driver.Start(ctx, owner, q.Question, method)
	}
	parent, ok := finished[parentID]
	if !ok {
		return researchJob{}, fmt.Errorf("follow-up parent %q did not finish", parentID)
	}
	follow, ok := driver.(followUpDriver)
	if !ok {
		return researchJob{}, fmt.Errorf("this driver cannot continue a report")
	}
	return follow.StartFollowUp(ctx, owner, parent.ID, q.Question)
}

func evalClarificationBaseline(ctx context.Context, d evalRetrievalDeps, chain *model.Chain, maxCost float64) (evals.BaselineResult, error) {
	svc, err := stack.NewResearchService(d.cfg, d.st, d.retriever, chain, d.log.Handler())
	if err != nil {
		return evals.BaselineResult{}, err
	}
	return runClarificationBaseline(ctx, d, chain, &researchServiceDriver{svc: svc}, storeReportReader{st: d.st}, maxCost)
}

type reportReader interface {
	LatestReport(ctx context.Context, jobID uuid.UUID) (report.Report, error)
}

type storeReportReader struct{ st *store.Store }

func (r storeReportReader) LatestReport(ctx context.Context, jobID uuid.UUID) (report.Report, error) {
	return r.st.LatestReport(ctx, jobID)
}

func runClarificationBaseline(
	ctx context.Context,
	d evalRetrievalDeps,
	chain *model.Chain,
	driver researchJobDriver,
	reports reportReader,
	maxCost float64,
) (evals.BaselineResult, error) {
	ctx = auth.WithLimitExempt(model.WithoutSubject(ctx))
	out := evals.BaselineResult{Baseline: evals.BaselineClarification}
	engine := clarify.NewEngine(d.retriever, chain, d.log, d.cfg.SearchKeep)
	engine.Budget = reading.Budget{
		Tokens:      d.cfg.ChatContextBudgetTokens,
		MinPassages: d.cfg.ChatMinPassages,
	}
	if d.clarifyBudgetTokens > 0 {
		engine.Budget.Tokens = d.clarifyBudgetTokens
	}
	engine.ForceUnit = d.clarifyUnit
	if d.st != nil {
		engine.ChunkTexts = d.st.ChunkTextsByID
	}
	judge := evals.NewRunner(evals.Options{
		Set: d.set, Chain: chain, Prompts: internprompts.Loader{}, Log: d.log,
		Prices:     d.priceTable(),
		MaxCost:    evals.USD(maxCost),
		JudgeRole:  model.RoleJudge,
		JudgeVotes: d.judgeVotes,
	})

	owner := "eval-" + evals.HashFilePath(d.setPath)
	prices := d.priceTable()
	spent := 0.0
	finished := make(map[string]finishedJob, len(d.set.Questions))
	for _, q := range d.set.Questions {
		if !q.Scorable() || q.Mode != evals.ModeResearch {
			switch {
			case !q.Scorable():
				out.Notes = append(out.Notes, fmt.Sprintf("%s: skipped, class %q cannot be scored", q.ID, q.Class))
			default:
				out.Notes = append(out.Notes, fmt.Sprintf("%s: skipped, mode is %q not %q", q.ID, q.Mode, evals.ModeResearch))
			}
			continue
		}
		if spent >= maxCost {
			out.Notes = append(out.Notes, fmt.Sprintf("%s: not run, cost cap reached", q.ID))
			break
		}

		rep, jobID, jobSpend, rerr := clarificationReport(ctx, driver, owner, q, finished, reports)
		spent += jobSpend
		if rerr != nil {
			out.Notes = append(out.Notes, fmt.Sprintf("%s: %v", q.ID, rerr))
			continue
		}
		finished[q.ID] = finishedJob{ID: jobID, Question: q.Question, Report: rep}
		out.Questions++

		documents := citedDocumentIDs(rep)
		gathered, gerr := engine.Gather(ctx, q.Question, rep.Sources, documents)
		if gerr != nil {
			out.Notes = append(out.Notes, fmt.Sprintf("%s: gather: %v", q.ID, gerr))
			continue
		}

		var captured []clarify.Passage
		engine.OnPassages = func(ps []clarify.Passage) { captured = ps }
		var renumber map[int]int
		engine.OnRenumber = func(m map[int]int) { renumber = m }
		var logUsage model.Usage
		var provider, modelName string
		var text strings.Builder
		sink := func(ev clarify.Event) error {
			switch ev.Type {
			case clarify.EventToken:
				text.WriteString(ev.Text)
			case clarify.EventDone:
				logUsage = ev.Usage
				provider, modelName = ev.Provider, ev.Model
			}
			return nil
		}
		if err := engine.AnswerFrom(ctx, q.Question, gathered, 0, sink); err != nil {
			out.Notes = append(out.Notes, fmt.Sprintf("%s: answer: %v", q.ID, err))
			cost := evals.Cost(evals.Answer{
				Usage: logUsage, Provider: provider, Model: modelName,
			}, prices)
			spent += cost
			continue
		}

		passages := evals.RenumberPassages(evals.ToPassages(captured), renumber)
		answerText := text.String()
		if note := clarify.ReducedSetNote(gathered.Selection); note != "" {
			answerText += "\n\n" + note
		}
		ans := evals.Answer{
			QuestionID: q.ID, Kind: q.Kind, Question: q.Question,
			Text: answerText, Passages: passages,
			Usage: logUsage, Provider: provider, Model: modelName,
			AnswerAt: time.Now().UTC(),
		}
		judgedQ := q
		judgedQ.Mode = evals.ModeGrounded
		ans = judge.JudgeAnswer(ctx, judgedQ, ans, false)
		if ans.Err != "" {
			out.Notes = append(out.Notes, fmt.Sprintf("%s: judged with an error: %s", q.ID, ans.Err))
		}
		out.Answers = append(out.Answers, ans)
		spent += evals.Cost(ans, prices)
	}
	out.CostUSD = spent
	out.Dimensions = dimensionRatesOf(out.Answers)
	return out, nil
}

func clarificationReport(
	ctx context.Context,
	driver researchJobDriver,
	owner string,
	q evals.Question,
	finished map[string]finishedJob,
	reports reportReader,
) (report.Report, uuid.UUID, float64, error) {
	parentID := strings.TrimSpace(q.FollowUpOf)
	if parentID != "" {
		if parent, ok := finished[parentID]; ok {
			return parent.Report, parent.ID, 0, nil
		}
	}
	job, err := startResearchJob(ctx, driver, owner, q, finished)
	if err != nil {
		return report.Report{}, uuid.Nil, 0, fmt.Errorf("start: %w", err)
	}
	state, derr := driveResearchJob(ctx, driver, owner, job)
	jobSpend := researchJobSpend(ctx, driver, job.ID)
	if derr != nil {
		return report.Report{}, job.ID, jobSpend, derr
	}
	if state != "done" {
		return report.Report{}, job.ID, jobSpend, fmt.Errorf("finished in %q, so its report was not scored", state)
	}
	rep, rerr := reports.LatestReport(ctx, job.ID)
	if rerr != nil {
		return report.Report{}, job.ID, jobSpend, fmt.Errorf("done but its report could not be read: %w", rerr)
	}
	return rep, job.ID, jobSpend, nil
}

func citedDocumentIDs(rep report.Report) []int64 {
	var docs []int64
	seen := map[int64]bool{}
	for _, src := range rep.Sources {
		if src.DocumentID != 0 && !seen[src.DocumentID] {
			seen[src.DocumentID] = true
			docs = append(docs, src.DocumentID)
		}
	}
	return docs
}

func evalResearchBaseline(ctx context.Context, d evalRetrievalDeps, chain *model.Chain, maxCost float64) (evals.BaselineResult, error) {
	svc, err := stack.NewResearchService(d.cfg, d.st, d.retriever, chain, d.log.Handler())
	if err != nil {
		return evals.BaselineResult{}, err
	}
	if d.apiOptions.enabled() {
		drv, derr := newAPIResearchDriver(d.cfg, svc, d.apiOptions, nil)
		if derr != nil {
			return evals.BaselineResult{}, derr
		}
		return runResearchBaseline(ctx, d, chain, drv, maxCost)
	}
	return runResearchBaseline(ctx, d, chain, &researchServiceDriver{svc: svc}, maxCost)
}

func runResearchBaseline(ctx context.Context, d evalRetrievalDeps, chain *model.Chain, driver researchJobDriver, maxCost float64) (evals.BaselineResult, error) {
	ctx = auth.WithLimitExempt(model.WithoutSubject(ctx))
	var timing *timingRecorder
	if api, isAPI := driver.(*apiResearchDriver); isAPI {
		timing = newTimingRecorder()
		api.timing = timing
		defer func() { _ = timing.write(d.outDir) }()
	}
	out := evals.BaselineResult{Baseline: evals.BaselineResearch}
	judge := evals.NewRunner(evals.Options{
		Set: d.set, Chain: chain, Prompts: internprompts.Loader{}, Log: d.log,
		Prices:     d.priceTable(),
		MaxCost:    evals.USD(maxCost),
		JudgeRole:  model.RoleJudge,
		JudgeVotes: d.judgeVotes,
	})

	owner := "eval-" + evals.HashFilePath(d.setPath)
	prices := d.priceTable()
	spent := 0.0
	finished := make(map[string]finishedJob, len(d.set.Questions))
	for _, q := range d.set.Questions {
		if !q.Scorable() || q.Mode != evals.ModeResearch {
			switch {
			case !q.Scorable():
				out.Notes = append(out.Notes, fmt.Sprintf("%s: skipped, class %q cannot be scored", q.ID, q.Class))
			default:
				out.Notes = append(out.Notes, fmt.Sprintf("%s: skipped, mode is %q not %q", q.ID, q.Mode, evals.ModeResearch))
			}
			continue
		}
		if spent >= maxCost {
			out.Notes = append(out.Notes, fmt.Sprintf("%s: not run, cost cap reached", q.ID))
			break
		}
		job, err := startResearchJob(ctx, driver, owner, q, finished)
		if err != nil {
			out.Notes = append(out.Notes, fmt.Sprintf("%s: start: %v", q.ID, err))
			continue
		}
		state, derr := driveResearchJobTimed(ctx, driver, owner, job, timing, q)
		if coverage := recordedCoverage(driver, job.ID); coverage != nil {
			d.writeCoverage(q.ID, coverage)
			out.Notes = append(out.Notes, fmt.Sprintf("%s: recorded post-harvest coverage (%d passages) before approval", q.ID, coverage.Evidence))
		}
		if derr != nil {
			out.Notes = append(out.Notes, fmt.Sprintf("%s: %v", q.ID, derr))
			spent += researchJobSpend(ctx, driver, job.ID)
			continue
		}
		jobSpend, serr := driver.Spend(ctx, job.ID)
		if serr != nil {
			out.Notes = append(out.Notes, fmt.Sprintf("%s: spend could not be read: %v", q.ID, serr))
		}
		spent += jobSpend
		if state != "done" {
			out.Notes = append(out.Notes, fmt.Sprintf("%s: finished in %q, so its report was not scored", q.ID, state))
			continue
		}
		out.Questions++

		rep, rerr := d.st.LatestReport(ctx, job.ID)
		if rerr != nil {
			out.Notes = append(out.Notes, fmt.Sprintf("%s: done but its report could not be read: %v", q.ID, rerr))
			continue
		}

		texts, missing := evidenceSourceTexts(ctx, d.st, job.ID, rep)
		if len(missing) > 0 {
			rows, terr := d.st.ListChunkTexts(ctx, missing)
			if terr != nil {
				out.Notes = append(out.Notes, fmt.Sprintf("%s: source text unavailable, judging on quoted fragments: %v", q.ID, terr))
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
		if rows, lerr := d.st.UsageByJob(ctx, job.ID); lerr != nil {
			out.Notes = append(out.Notes, fmt.Sprintf("%s: its writer could not be read: %v", q.ID, lerr))
		} else if w := evals.WriterOf(rows); w.Provider != "" {
			ans.Provider, ans.Model = w.Provider, w.Model
			ans.AnswerAt = rep.GeneratedAt
			if w.Routed > 0 {
				out.Notes = append(out.Notes, fmt.Sprintf(
					"%s: %d of %d calls were rerouted off the primary hop", q.ID, w.Routed, w.Calls))
			}
		}
		if parent, ok := finished[q.FollowUpOf]; ok && q.FollowUpOf != "" {
			metric := evals.ContinuationOf(parent.Question, reportTitles(parent.Report), reportTitles(rep))
			ans.Continuation = &metric
			if !metric.OnSubject {
				out.Notes = append(out.Notes, fmt.Sprintf(
					"%s: cited none of the %d works its parent cited, so it left the subject",
					q.ID, metric.ParentWorks))
			}
		}
		finished[q.ID] = finishedJob{ID: job.ID, Question: q.Question, Report: rep}
		ans = judge.JudgeAnswer(ctx, q, ans, false)
		if ans.Err != "" {
			out.Notes = append(out.Notes, fmt.Sprintf("%s: judged with an error: %s", q.ID, ans.Err))
		}
		out.Answers = append(out.Answers, ans)

		bundleCtx, stopBundle := withBundleTimeout(ctx)
		bundle, berr := driver.Bundle(bundleCtx, job.ID)
		stopBundle()
		if berr == nil {
			d.writeBundle(q.ID, bundle)
		} else {
			out.Notes = append(out.Notes, fmt.Sprintf("%s: its debug bundle could not be written: %v", q.ID, berr))
		}

		cost := evals.Cost(ans, prices)
		spent += cost
	}
	out.CostUSD = spent
	out.Dimensions = dimensionRatesOf(out.Answers)
	return out, nil
}

// dimensionRatesOf aggregates per-dimension agreement from answers a caller produced.
//
// The research arm judges outside Runner.Run, so it cannot use dimensionRates, which takes a
// Report. Same arithmetic, different input shape.
func dimensionRatesOf(answers []evals.Answer) map[evals.Dimension]*evals.DimensionAgreement {
	out := make(map[evals.Dimension]*evals.DimensionAgreement, len(evals.AllDimensions))
	for _, a := range answers {
		if a.Err != "" {
			continue
		}
		for _, v := range a.Judgement.Verdicts {
			da, ok := out[v.Dimension]
			if !ok {
				da = &evals.DimensionAgreement{}
				out[v.Dimension] = da
			}
			da.Compared++
			if v.Pass {
				da.Agreed++
			}
		}
	}
	for _, da := range out {
		if da.Compared > 0 {
			da.Agreement = float64(da.Agreed) / float64(da.Compared)
		}
	}
	return out
}

// resolveGold maps a set's gold keys to document ids.
func resolveGold(ctx context.Context, st *store.Store, keys []string) (map[string]evals.DocumentRef, error) {
	out := make(map[string]evals.DocumentRef, len(keys))
	for _, key := range keys {
		provider, externalID, ok := strings.Cut(key, "/")
		if !ok {
			continue
		}
		id, err := st.FindDocument(ctx, provider, externalID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			return nil, fmt.Errorf("gold %q lookup failed: %w", key, err)
		}
		ref := evals.DocumentRef{DocumentID: id, Provider: provider, ExternalID: externalID}
		if meta, merr := st.GetDocumentMeta(ctx, id); merr == nil {
			ref.Title = meta.Title
			ref.Kind = string(meta.Kind)
		}
		out[key] = ref
	}
	return out, nil
}

func goldWarnings(ctx context.Context, st *store.Store, set evals.Set) []string {
	keys := evals.GoldKeys(set)
	if len(keys) == 0 {
		return nil
	}
	found, err := resolveGold(ctx, st, keys)
	if err != nil {
		return []string{fmt.Sprintf("gold documents could not be checked: %v", err)}
	}
	return evals.MissingGoldWarnings(set, found)
}

func nameDocument(ctx context.Context, st *store.Store, id int64) (evals.DocumentRef, bool) {
	meta, err := st.GetDocumentMeta(ctx, id)
	if err != nil {
		return evals.DocumentRef{}, false
	}
	return evals.DocumentRef{DocumentID: id, Title: meta.Title, Kind: string(meta.Kind)}, true
}

func retrievalOf(set evals.Set, answers []evals.Answer, st *store.Store) (map[int]float64, bool) {
	ctx := context.Background()
	byID := make(map[string]evals.Question, len(set.Questions))
	for _, q := range set.Questions {
		byID[q.ID] = q
	}
	var recalls [3]float64
	scored := 0
	for _, a := range answers {
		q, ok := byID[a.QuestionID]
		if !ok || len(q.Gold) == 0 || !q.Answerable() {
			continue
		}
		want := make(map[int64]bool, len(q.Gold))
		for _, g := range q.Gold {
			if id, err := st.FindDocument(ctx, g.Provider, g.ExternalID); err == nil {
				want[id] = true
			}
		}
		if len(want) == 0 {
			continue
		}
		ranked := make([]int64, 0, len(a.Passages))
		for _, p := range a.Passages {
			ranked = append(ranked, p.DocumentID)
		}
		for i, k := range []int{5, 10, 20} {
			found := make(map[int64]bool, len(want))
			for _, id := range ranked {
				if want[id] {
					found[id] = true
				}
			}
			limit := k
			if limit > len(ranked) {
				limit = len(ranked)
			}
			hit := 0
			for id := range found {
				for _, r := range ranked[:limit] {
					if r == id {
						hit++
						break
					}
				}
			}
			recalls[i] += float64(hit) / float64(len(want))
		}
		scored++
	}
	if scored == 0 {
		return nil, false
	}
	return map[int]float64{
		5:  recalls[0] / float64(scored),
		10: recalls[1] / float64(scored),
		20: recalls[2] / float64(scored),
	}, true
}

// evalPublishCheck states whether a report may be published, and why not.
//
// It exists so the decision is a command rather than a judgement made while writing a
// docs page: the rules are in code and the answer is the same every time.
func evalPublishCheck(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval publish-check", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	reportPath := fs.String("report", "", "report.json to check")
	setPath := fs.String("set", "", "the question set the run used")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, evalUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary: eval publish-check flags: %v\n", err)
		return 2
	}
	if strings.TrimSpace(*reportPath) == "" || strings.TrimSpace(*setPath) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary: eval publish-check needs --report and --set\n\n%s", evalUsage)
		return 2
	}
	raw, err := os.ReadFile(*reportPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: read report: %v\n", err)
		return 1
	}
	var report evals.Report
	if err := json.Unmarshal(raw, &report); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: parse report: %v\n", err)
		return 1
	}
	if err := evals.Publishable(report, *setPath); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintln(stdout, "publishable")
	return 0
}

// evalLabels writes a calibration skeleton for a set.
func evalLabels(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval labels", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	setPath := fs.String("set", "", "question set YAML")
	out := fs.String("out", "", "labels file to write (default: labels.yaml beside the set)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, evalUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary: eval labels flags: %v\n", err)
		return 2
	}
	if strings.TrimSpace(*setPath) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary: eval labels needs --set\n\n%s", evalUsage)
		return 2
	}
	set, err := evals.Load(*setPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	target := *out
	if target == "" {
		target = filepath.Join(filepath.Dir(*setPath), "labels.yaml")
	}
	if _, err := os.Stat(target); err == nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %s already exists; refusing to overwrite labels\n", target)
		return 1
	}
	raw, err := yaml.Marshal(evals.NewLabelSkeleton(set))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: encode labels: %v\n", err)
		return 1
	}
	if err := os.WriteFile(target, raw, 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: write labels: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "labels: %s (%d questions, %d verdicts to fill in)\n",
		target, len(set.Questions), evals.NewLabelSkeleton(set).VerdictCount())
	return 0
}

// calibrate loads the labels file beside the set and compares it to the run.
func calibrate(set evals.Set, setPath string, report evals.Report, stderr io.Writer) *evals.AgreementReport {
	dir := filepath.Dir(setPath)
	path := filepath.Join(dir, "labels.yaml")
	if _, err := os.Stat(path); err != nil {
		return nil
	}
	labels, err := evals.LoadLabels(path, set)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: calibration skipped: %v\n", err)
		return nil
	}
	judged := make(map[string]evals.Judgement, len(report.Questions))
	for _, a := range report.Questions {
		if a.Err == "" && len(a.Judgement.Verdicts) > 0 {
			judged[a.QuestionID] = a.Judgement
		}
	}
	return evals.Agreement(evals.HumanVerdicts(labels), judged)
}

// judgeModelOf returns the model the judge role resolves to, for the report.
func judgeModelOf(chain *model.Chain, role model.Role) string {
	hops := hopsForRole(chain, role)
	if len(hops) == 0 {
		return ""
	}
	return hops[0].Model
}

// judgeProviderOf returns the provider the judge role resolves to.
func judgeProviderOf(chain *model.Chain, role model.Role) string {
	hops := hopsForRole(chain, role)
	if len(hops) == 0 {
		return ""
	}
	return hops[0].Provider
}

// evalCompare runs a comparison or a sweep.
func evalCompare(
	ctx context.Context,
	d evalRetrievalDeps,
	baselines []evals.Baseline,
	models []evals.ComponentRef,
	rerankers []string,
	maxCost float64,
) int {
	matrix := evals.SweepMatrix(models, rerankers)
	est := evals.EstimateSweep(evals.SweepRequest{
		Matrix:    matrix,
		Baselines: baselines,
		Questions: comparableQuestions(d.set),
		CostEach:  0,
		Basis:     "cell count only: per-question cost depends on retrieved length, which is unknown until retrieval runs",
	})
	if est.TotalUSD > 0 {
		if err := est.WithinCap(maxCost); err != nil {
			_, _ = fmt.Fprintf(d.stderr, "tributary: %v\n", err)
			return 2
		}
	}
	_, _ = fmt.Fprintf(d.stdout, "matrix: %d variant(s) × %d baseline(s) = %d cell(s)\n",
		max(len(matrix), 1), len(baselines), est.Cells)
	if len(baselines) == 0 {
		baselines = []evals.Baseline{evals.BaselineGrounded}
	}

	cmp, err := evalBaselines(ctx, d, baselines, maxCost)
	if err != nil {
		_, _ = fmt.Fprintf(d.stderr, "tributary: %v\n", err)
		return 1
	}
	if len(matrix) > 0 {
		ranked, serr := evalSweep(ctx, d, matrix, maxCost)
		if serr != nil {
			_, _ = fmt.Fprintf(d.stderr, "tributary: sweep: %v\n", serr)
			return 1
		}
		cmp.Ranked = ranked
	}
	cmp.Estimate = &est

	doc := evals.Report{
		Set:         d.set.Name,
		Description: d.set.Description,
		StartedAt:   time.Now().UTC().Format(time.RFC3339),
		QuestionSet: d.set.Questions,
		Config: evals.RunConfig{
			EmbeddingModel: d.cfg.EmbedModel,
			Reranker:       d.cfg.RerankModel,
			SetPathHash:    evals.HashFilePath(d.setPath),
			SetQuestions:   len(d.set.Questions),
		},
		Comparison: cmp,
		Warnings:   goldWarnings(ctx, d.st, d.set),
	}
	// A comparison builds its answers per arm, so there is no chain at the end to ask
	// which judge scored them. Reading it off the answers is what lets the report name
	// its judge, and Publishable refuses a judged report that names none.
	doc.Config.JudgeProvider, doc.Config.JudgeModel = doc.JudgeOf()
	doc.Config.JudgeRole = string(model.RoleUtility)
	doc.Config.JudgePromptVersion, _ = internprompts.Loader{}.Version("eval_judge.prompt")
	doc.JudgePrompt = doc.Config.JudgePromptVersion
	doc.Finish()
	if err := doc.Write(d.outDir); err != nil {
		_, _ = fmt.Fprintf(d.stderr, "tributary: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(d.stdout, "comparison: %d baseline(s)\nreport: %s\n",
		len(cmp.Baselines), filepath.Join(d.outDir, "report.md"))
	return 0
}

// comparableQuestions counts the questions a research-style arm can score, which is
// what the matrix estimate should be sized against.
func comparableQuestions(set evals.Set) int {
	n := 0
	for _, q := range set.Questions {
		if q.Scorable() {
			n++
		}
	}
	return n
}

// evalSweep runs each variant and ranks them by quality per cost.
func evalSweep(ctx context.Context, d evalRetrievalDeps, matrix []evals.Variant, maxCost float64) ([]evals.VariantScore, error) {
	scores := make([]evals.VariantScore, 0, len(matrix))
	spent := 0.0
	for _, v := range matrix {
		if spent >= maxCost {
			scores = append(scores, evals.VariantScore{
				Name:        v.Name,
				CostUnknown: true,
			})
			continue
		}
		cfg := d.cfg
		cfg.Models.ChatChain = []config.ChainEntry{{Provider: v.Provider, Model: v.Model}}
		vd := d
		vd.cfg = cfg
		d2 := evalRetrievalDeps{
			set: vd.set, setPath: vd.setPath, outDir: vd.outDir, cfg: cfg, st: vd.st,
			retriever: vd.retriever, log: vd.log, stdout: vd.stdout, stderr: vd.stderr,
		}
		res, err := evalAnswerBaseline(ctx, d2, evals.BaselineGrounded, maxCost-spent)
		if err != nil {
			scores = append(scores, evals.VariantScore{
				Name: v.Name, CostUnknown: true,
			})
			continue
		}
		spent += res.CostUSD
		scores = append(scores, evals.VariantScore{
			Name:    v.Name,
			Quality: judgedPassRate(res.Dimensions),
			CostUSD: res.CostUSD,
		})
	}
	return evals.RankVariants(scores), nil
}

// judgedPassRate turns per-dimension pass counts into the single quality figure a
// ranking compares.
func judgedPassRate(dims map[evals.Dimension]*evals.DimensionAgreement) float64 {
	compared, agreed := 0, 0
	for _, d := range dims {
		compared += d.Compared
		agreed += d.Agreed
	}
	if compared == 0 {
		return 0
	}
	return float64(agreed) / float64(compared)
}

// evalModelRefs lists every provider/model an eval run may call: the chat chain
// answers, and the role the judge uses judges. The understand step also rides the
// chat role, so listing both chains covers it.
func evalModelRefs(chain *model.Chain, judgeRole model.Role) []evals.ModelRef {
	out := make([]evals.ModelRef, 0, len(chain.Chat)+len(chain.Utility)+len(chain.Judge))
	for _, hop := range chain.Chat {
		out = append(out, evals.ModelRef{Provider: hop.Provider, Model: hop.Model})
	}
	for _, hop := range hopsForRole(chain, judgeRole) {
		out = append(out, evals.ModelRef{Provider: hop.Provider, Model: hop.Model})
	}
	return out
}

func hopsForRole(chain *model.Chain, role model.Role) []model.Hop {
	switch role {
	case model.RoleJudge:
		if len(chain.Judge) > 0 {
			return chain.Judge
		}
		return chain.Utility
	case model.RoleUtility:
		return chain.Utility
	default:
		return chain.Chat
	}
}

// evalDryRun prints what a run would do without spending anything.
func evalDryRun(set evals.Set, setPath, outDir string, maxCost float64, stdout io.Writer) int {
	_, _ = fmt.Fprintf(stdout, "Set: %s (%d questions, kinds: %s)\n", set.Name, len(set.Questions), joinKinds(set.Kinds()))
	_, _ = fmt.Fprintf(stdout, "File: %s\nOut: %s\n\n", setPath, outDir)

	answerable, skipped := 0, 0
	for _, q := range set.Questions {
		if q.Answerable() && len(q.Gold) > 0 {
			answerable++
			continue
		}
		skipped++
	}
	_, _ = fmt.Fprintf(stdout, "Retrieval scoring: %d question(s) searched, %d with nothing to find.\n", answerable, skipped)
	_, _ = fmt.Fprintf(stdout, "  %d query embedding call(s), plus one rerank per search when a reranker is configured.\n\n", answerable)

	research := 0
	for _, q := range set.Questions {
		if q.Mode == evals.ModeResearch {
			research++
		}
	}
	if research > 0 && research < len(set.Questions) {
		_, _ = fmt.Fprintf(stdout, "Answering and judging: %d grounded question(s) at 2 model calls each = %d call(s),\n",
			len(set.Questions)-research, 2*(len(set.Questions)-research))
		_, _ = fmt.Fprintf(stdout, "  and %d research question(s) as full jobs, each bounded by research.job_budget_usd.\n",
			research)
		_, _ = fmt.Fprintf(stdout, "  Prompt cost depends on retrieved section length, which is unknown until retrieval runs.\n\n")
	} else if research > 0 {
		_, _ = fmt.Fprintf(stdout, "Answering and judging: %d research job(s), each planning, harvesting, writing and\n", research)
		_, _ = fmt.Fprintf(stdout, "  reviewing. A job is hundreds of model calls and is bounded by research.job_budget_usd,\n")
		_, _ = fmt.Fprintf(stdout, "  not by a per-call estimate. The cap below is what limits the bill.\n\n")
	} else {
		_, _ = fmt.Fprintf(stdout, "Answering and judging: 2 model calls per question, so %d call(s).\n", 2*len(set.Questions))
		_, _ = fmt.Fprintf(stdout, "  Prompt cost depends on retrieved section length, which is unknown until retrieval runs.\n\n")
	}

	_, _ = fmt.Fprintf(stdout, "Cost is bounded by --max-cost $%.2f. The run stops before the next\nquestion once that is reached, and skipped questions are named in the report.\n", maxCost)
	_, _ = fmt.Fprintln(stdout, "\nNo model was called.")
	return 0
}

func joinKinds(kinds []evals.Kind) string {
	names := make([]string, len(kinds))
	for i, k := range kinds {
		names[i] = string(k)
	}
	return strings.Join(names, ", ")
}

// databaseLabel names the database a connection failed for, without the
// password a connection URL carries.
func databaseLabel(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "unparseable TRIBUTARY_DB__URL"
	}
	db := strings.TrimPrefix(u.Path, "/")
	if db == "" {
		db = "?"
	}
	return fmt.Sprintf("host %s, database %s", u.Host, db)
}

func databaseHint(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() != "db" {
		return ""
	}
	port := u.Port()
	if port == "" {
		port = "5432"
	}
	return fmt.Sprintf(" (Compose service host \"db\" does not resolve on the host; point TRIBUTARY_DB__URL at 127.0.0.1:%s)", port)
}

func composeHostURL(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() != "db" {
		return raw, false
	}
	port := u.Port()
	if port == "" {
		port = "5432"
	}
	u.Host = net.JoinHostPort("127.0.0.1", port)
	return u.String(), true
}

func preflightDatabase(ctx context.Context, raw string) (string, error) {
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pingDatabase(pingCtx, raw); err == nil {
		return raw, nil
	}
	if loopback, ok := composeHostURL(raw); ok {
		if err := pingDatabase(pingCtx, loopback); err == nil {
			return loopback, nil
		}
	}
	return raw, fmt.Errorf("database unavailable (%s)%s", databaseLabel(raw), databaseHint(raw))
}

func pingDatabase(ctx context.Context, raw string) error {
	st, err := store.Open(ctx, raw)
	if err != nil {
		return err
	}
	defer st.Close()
	return st.Ping(ctx)
}

// evalLabelSheet writes the two files a person needs to label answers.
func evalLabelSheet(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval label-sheet", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	reportPath := fs.String("report", "", "report.json from a judged run")
	outDir := fs.String("out", "", "directory to write the sheet into")
	limit := fs.Int("limit", 30, "how many answers to include (0 for all)")
	setPath := fs.String("set", "", "question set to read the standards from, when the report does not carry them")
	dimsFlag := fs.String("dimensions", "", "rubric dimensions to ask about: a comma-separated list of names, or \"research\" for the six intellectual-quality dimensions (default: faithfulness,citation_precision)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, evalUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary: eval label-sheet flags: %v\n", err)
		return 2
	}
	if strings.TrimSpace(*reportPath) == "" || strings.TrimSpace(*outDir) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary: eval label-sheet needs --report and --out\n\n%s", evalUsage)
		return 2
	}
	raw, err := os.ReadFile(*reportPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: read report: %v\n", err)
		return 1
	}
	var report evals.Report
	if err := json.Unmarshal(raw, &report); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: parse report: %v\n", err)
		return 1
	}
	if len(report.QuestionSet) == 0 && strings.TrimSpace(*setPath) != "" {
		set, serr := evals.Load(*setPath)
		if serr != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: %v\n", serr)
			return 1
		}
		report.QuestionSet = set.Questions
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: create out dir: %v\n", err)
		return 1
	}
	dims := evals.DefaultLabelDimensions()
	if strings.TrimSpace(*dimsFlag) != "" {
		parsed, derr := evals.ParseLabelDimensions(*dimsFlag)
		if derr != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: %v\n", derr)
			return 2
		}
		dims = parsed
	}

	sheetPath := filepath.Join(*outDir, "label-sheet.md")
	if err := os.WriteFile(sheetPath, []byte(evals.LabelSheet(report, dims, *limit)), 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: write sheet: %v\n", err)
		return 1
	}
	verdictsPath := filepath.Join(*outDir, "judge-verdicts.md")
	if err := os.WriteFile(verdictsPath, []byte(evals.JudgeVerdictsDoc(report, dims, *limit)), 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: write verdicts: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "sheet:    %s\nverdicts: %s\n\nOpen the sheet. Do not open the verdicts file until your own are written.\n",
		sheetPath, verdictsPath)
	return 0
}

// evalQuestionImport turns a filled-in question intake into a runnable set.
func evalQuestionImport(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval question-import", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	sheetPath := fs.String("sheet", "", "filled-in question-intake.md")
	csvPath := fs.String("csv", "", "a form service's CSV export, one row per respondent")
	outPath := fs.String("out", "", "question set YAML to write")
	name := fs.String("name", "reader-questions", "name for the set")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, evalUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary: eval question-import flags: %v\n", err)
		return 2
	}
	inSheet := strings.TrimSpace(*sheetPath)
	inCSV := strings.TrimSpace(*csvPath)
	if strings.TrimSpace(*outPath) == "" || (inSheet == "" && inCSV == "") {
		_, _ = fmt.Fprintf(stderr, "tributary: eval question-import needs --out and one of --sheet or --csv\n\n%s", evalUsage)
		return 2
	}
	if inSheet != "" && inCSV != "" {
		_, _ = fmt.Fprintf(stderr, "tributary: eval question-import takes --sheet or --csv, not both\n\n%s", evalUsage)
		return 2
	}

	var (
		questions []evals.IntakeQuestion
		problems  []string
		err       error
	)
	if inCSV != "" {
		f, oerr := os.Open(inCSV)
		if oerr != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: read CSV: %v\n", oerr)
			return 1
		}
		defer func() { _ = f.Close() }()
		questions, problems, err = evals.ParseFormsCSV(f)
	} else {
		raw, oerr := os.ReadFile(inSheet)
		if oerr != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: read sheet: %v\n", oerr)
			return 1
		}
		questions, problems, err = evals.ParseQuestionIntake(string(raw))
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	if len(problems) > 0 {
		_, _ = fmt.Fprintf(stderr, "%d question(s) need attention:\n", len(problems))
		for _, p := range problems {
			_, _ = fmt.Fprintf(stderr, "  %s\n", p)
		}
		_, _ = fmt.Fprintf(stderr,
			"\nA question without a standard is scored against nothing, so filling these in "+
				"matters more than adding more questions.\n")
	}
	set := evals.IntakeToSet(*name, questions)
	body, err := yaml.Marshal(set)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: marshal set: %v\n", err)
		return 1
	}
	if _, err := evals.Parse(body); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: the imported set is not valid: %v\n", err)
		return 1
	}
	if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: create out dir: %v\n", err)
		return 1
	}
	if err := os.WriteFile(*outPath, body, 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: write set: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "set: %s (%d question(s), judging-only)\n\nRun it with:\n  "+
		"tributary eval run --set %s --max-cost 2.00\n", *outPath, len(set.Questions), *outPath)
	return 0
}

// evalReports writes the finished reports from a research run as one readable document.
func evalReports(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval reports", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	reportPath := fs.String("report", "", "report.json from a research run")
	outPath := fs.String("out", "", "file to write the reports to")
	limit := fs.Int("limit", 3, "how many reports to include, spread across the score range")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, evalUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary: eval reports flags: %v\n", err)
		return 2
	}
	if strings.TrimSpace(*reportPath) == "" || strings.TrimSpace(*outPath) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary: eval reports needs --report and --out\n\n%s", evalUsage)
		return 2
	}
	raw, err := os.ReadFile(*reportPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: read report: %v\n", err)
		return 1
	}
	var rep evals.Report
	if err := json.Unmarshal(raw, &rep); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: parse report: %v\n", err)
		return 1
	}
	answers := rep.Questions
	if rep.Comparison != nil {
		for _, b := range rep.Comparison.Baselines {
			answers = append(answers, b.Answers...)
		}
	}
	samples := evals.SamplesFromAnswer(answers)
	if len(samples) == 0 {
		_, _ = fmt.Fprintf(stderr, "tributary: this report carries no research reports; "+
			"only a run with --baselines research writes them\n")
		return 1
	}
	picked := evals.PickSpread(samples, *limit)
	if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: create out dir: %v\n", err)
		return 1
	}
	if err := os.WriteFile(*outPath, []byte(evals.RenderSamples(picked)), 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: write reports: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "reports: %s (%d of %d, spread across the score range)\n\n"+
		"Read them as a reader, not as a scorer.\n", *outPath, len(picked), len(samples))
	return 0
}

// evalReaderReview writes the short review document a single reader fills in.
func evalReaderReview(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval reader-review", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	reportPath := fs.String("report", "", "report.json from a judged run")
	outPath := fs.String("out", "", "file to write the review doc to")
	limit := fs.Int("limit", 0, "how many answers to include (0 for the default of three)")
	passageChars := fs.Int("passage-chars", 0, "how much of each cited passage to show (0 for the default)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, evalUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary: eval reader-review flags: %v\n", err)
		return 2
	}
	if strings.TrimSpace(*reportPath) == "" || strings.TrimSpace(*outPath) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary: eval reader-review needs --report and --out\n\n%s", evalUsage)
		return 2
	}
	raw, err := os.ReadFile(*reportPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: read report: %v\n", err)
		return 1
	}
	var report evals.Report
	if err := json.Unmarshal(raw, &report); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: parse report: %v\n", err)
		return 1
	}
	doc := evals.ReaderReviewDoc(evals.ReaderReviewSettings{
		Report:       report,
		Limit:        *limit,
		PassageChars: *passageChars,
	})
	if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: create out dir: %v\n", err)
		return 1
	}
	if err := os.WriteFile(*outPath, []byte(doc), 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: write review: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "review: %s\n\nAnswer in it and send it back. Stop early if you get bored — "+
		"an honest three is worth more than a tired ten.\n", *outPath)
	return 0
}

// evalLabelImport turns a filled-in sheet into the labels file calibration reads.
func evalLabelImport(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval label-import", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	sheetPath := fs.String("sheet", "", "filled-in label-sheet.md")
	outPath := fs.String("out", "", "labels file to write (default: labels.yaml beside the sheet)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, evalUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary: eval label-import flags: %v\n", err)
		return 2
	}
	if strings.TrimSpace(*sheetPath) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary: eval label-import needs --sheet\n\n%s", evalUsage)
		return 2
	}
	raw, err := os.ReadFile(*sheetPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: read sheet: %v\n", err)
		return 1
	}
	labels, problems, err := evals.ParseFilledSheet(string(raw))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	if len(problems) > 0 {
		_, _ = fmt.Fprintf(stderr, "%d line(s) still to do:\n", len(problems))
		for _, p := range problems {
			_, _ = fmt.Fprintf(stderr, "  %s\n", p)
		}
	}
	target := *outPath
	if target == "" {
		target = filepath.Join(filepath.Dir(*sheetPath), "labels.yaml")
	}
	body, err := yaml.Marshal(labels)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: encode labels: %v\n", err)
		return 1
	}
	if err := os.WriteFile(target, body, 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: write labels: %v\n", err)
		return 1
	}
	verdicts := 0
	for _, a := range labels.Answers {
		verdicts += len(a.Verdicts)
	}
	_, _ = fmt.Fprintf(stdout, "labels: %s (%d answers, %d verdicts)\n", target, len(labels.Answers), verdicts)
	if len(problems) > 0 {
		_, _ = fmt.Fprintln(stdout, "written, but incomplete: finish the lines listed above and run this again.")
	}
	return 0
}

// groupFlag collects repeated --group LABEL=DIR values.
type groupFlag []string

func (g *groupFlag) String() string { return strings.Join(*g, ",") }

func (g *groupFlag) Set(v string) error {
	*g = append(*g, v)
	return nil
}

func reportSourceQuotes(rep report.Report) map[int64]string {
	texts := map[int64]string{}
	for _, src := range rep.Sources {
		if src.ChunkID <= 0 || strings.TrimSpace(src.Quote) == "" {
			continue
		}
		if len(src.Quote) > len(texts[src.ChunkID]) {
			texts[src.ChunkID] = src.Quote
		}
	}
	return texts
}

func evidenceSourceTexts(ctx context.Context, st *store.Store, jobID uuid.UUID, rep report.Report) (map[int64]string, []int64) {
	texts := reportSourceQuotes(rep)
	if rows, eerr := st.ListEvidence(ctx, jobID); eerr == nil {
		for _, row := range rows {
			if strings.TrimSpace(row.Quote) == "" {
				continue
			}
			if len(row.Quote) > len(texts[row.ChunkID]) {
				texts[row.ChunkID] = row.Quote
			}
		}
	}
	missing := make([]int64, 0, len(rep.Sources))
	seen := make(map[int64]bool, len(rep.Sources))
	for _, src := range rep.Sources {
		if src.ChunkID <= 0 || seen[src.ChunkID] {
			continue
		}
		seen[src.ChunkID] = true
		if _, ok := texts[src.ChunkID]; !ok {
			missing = append(missing, src.ChunkID)
		}
	}
	return texts, missing
}

func evalCompareRuns(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval compare", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var groups groupFlag
	fs.Var(&groups, "group", "LABEL=DIR, where DIR holds one or more report.json files; repeatable")
	metricName := fs.String("metric", "recall@5", "which metric to compare: recall@5, ndcg, mrr or judged")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, evalUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary: eval compare flags: %v\n", err)
		return 2
	}
	if len(groups) < 2 {
		_, _ = fmt.Fprintf(stderr, "tributary: eval compare needs at least two --group LABEL=DIR\n\n%s", evalUsage)
		return 2
	}

	summaries := make([]evals.Summary, 0, len(groups))
	for _, g := range groups {
		label, dir, ok := strings.Cut(g, "=")
		if !ok || strings.TrimSpace(label) == "" || strings.TrimSpace(dir) == "" {
			_, _ = fmt.Fprintf(stderr, "tributary: --group %q is not LABEL=DIR\n", g)
			return 2
		}
		samples, err := readReports(dir)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
			return 1
		}
		if len(samples) == 0 {
			_, _ = fmt.Fprintf(stderr, "tributary: no report.json under %s\n", dir)
			return 1
		}
		summaries = append(summaries, evals.Summarise(label, samples))
	}

	var metric func(evals.Summary) evals.Range
	switch *metricName {
	case "recall@5", "":
		metric = func(s evals.Summary) evals.Range { return s.Recall }
	case "ndcg":
		metric = func(s evals.Summary) evals.Range { return s.NDCG }
	case "mrr":
		metric = func(s evals.Summary) evals.Range { return s.MRR }
	case "judged":
		metric = func(s evals.Summary) evals.Range { return s.Judged }
	default:
		_, _ = fmt.Fprintf(stderr, "tributary: unknown --metric %q\n", *metricName)
		return 2
	}
	_, _ = fmt.Fprint(stdout, evals.CompareMarkdown(summaries, *metricName, metric))
	return 0
}

func readReports(dir string) ([]evals.RunSample, error) {
	var out []evals.RunSample
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}
	if raw, err := os.ReadFile(filepath.Join(dir, "report.json")); err == nil {
		var r evals.Report
		if err := json.Unmarshal(raw, &r); err == nil {
			out = append(out, evals.SampleOf(filepath.Base(dir), r))
		}
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name(), "report.json"))
		if err != nil {
			continue
		}
		var r evals.Report
		if err := json.Unmarshal(raw, &r); err != nil {
			continue
		}
		out = append(out, evals.SampleOf(e.Name(), r))
	}
	evals.SortSamples(out)
	return out, nil
}
