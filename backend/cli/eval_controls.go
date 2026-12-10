// The eval controls commands.
//
// A control is a stored report with one defect in it. Building them is free; judging
// them costs money and is a separate command, so an operator can inspect what will be
// judged before approving the bill.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/model"
	internprompts "github.com/commoddity/tributary/backend/prompts"
	"go.yaml.in/yaml/v4"
	"golang.org/x/sync/errgroup"
)

const controlsUsage = `Usage: tributary-cli eval controls make    --report FILE [--report FILE ...] --out DIR [flags]
       tributary-cli eval controls judge   --controls DIR --label NAME [flags]
       tributary-cli eval controls summarise --controls DIR --label NAME [--confirmations FILE]
       tributary-cli eval controls compare --controls DIR --a LABEL --b LABEL
       tributary-cli eval controls sheet   --controls DIR
       tributary-cli eval controls score   --controls DIR --label NAME

Builds known-bad copies of stored reports, judges them, and decides whether each
dimension can fail.

  make --report FILE   report.json of a judged run; repeatable (required)
       --out DIR       controls directory (must be under ` + evals.PrivateOutDir + `)
       --generate      add model-written controls (costs money; needs --max-cost)
       --max-cost USD  stop before exceeding this spend (default 0, which refuses --generate)
       --concurrency N how many rewrites to run at once (default 4)
       --transform T   only regenerate this model-written transform (repeatable)

  judge --controls DIR   controls directory from 'make' (required)
        --label NAME     step name for this measurement, such as baseline (required)
        --reps N         how many times to judge each item (default 3)
        --set PATH       question set to override targets and notes; repeatable
        --judge-role R   model role used for judging (chat or utility, default utility)
        --max-cost USD   stop before exceeding this spend (required)
        --dry-run        print the item and call counts and the estimate, then exit

  summarise  recomputes the validation from stored results; no model call.
  compare    prints two labels side by side, for the keep-or-revert rule.
  sheet      re-renders spot-check.md and confirmations.yaml without a model call,
             keeping any answers already written.
  score      builds a label from the text alone, scoring the dimensions code counts.
             No model call, so it costs nothing.

  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)
`

// evalControls dispatches the controls subcommands.
func evalControls(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval controls needs a subcommand\n\n%s", controlsUsage)
		return 2
	}
	switch args[0] {
	case "make":
		return evalControlsMake(args[1:], stdout, stderr)
	case "judge":
		return evalControlsJudge(args[1:], stdout, stderr)
	case "summarise":
		return evalControlsSummarise(args[1:], stdout, stderr)
	case "compare":
		return evalControlsCompare(args[1:], stdout, stderr)
	case "sheet":
		return evalControlsSheet(args[1:], stdout, stderr)
	case "score":
		return evalControlsScore(args[1:], stdout, stderr)
	case "-h", "--help":
		_, _ = fmt.Fprint(stdout, controlsUsage)
		return 0
	default:
		_, _ = fmt.Fprintf(stderr, "tributary-cli: unknown eval controls command %q\n\n%s", args[0], controlsUsage)
		return 2
	}
}

// roleRefs returns every model a role's chain can call.
//
// Fallback hops are included because any of them can answer, and the one that
// answers is the one that bills. Reading the chain from the config rather than from
// a built chain is what lets a dry-run need no provider key.
func roleRefs(cfg config.Config, role model.Role) ([]evals.ModelRef, error) {
	entries := cfg.Models.UtilityChain
	if role == model.RoleChat {
		entries = cfg.Models.ChatChain
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("tributary-cli: models.%s_chain is empty in the config", role)
	}
	out := make([]evals.ModelRef, 0, len(entries))
	for _, e := range entries {
		out = append(out, evals.ModelRef{Provider: e.Provider, Model: e.Model})
	}
	return out, nil
}

func evalControlsMake(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval controls make", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	configFlag := fs.String("config", "", "config file")
	outDir := fs.String("out", "", "controls directory")
	generate := fs.Bool("generate", false, "add model-written controls")
	maxCost := fs.Float64("max-cost", 0, "maximum spend in USD")
	concurrency := fs.Int("concurrency", 4, "how many rewrites to run at once")
	transformFlags := multiFlag{}
	fs.Var(&transformFlags, "transform",
		"only regenerate this model-written transform (repeatable); empty regenerates all")
	dryRun := fs.Bool("dry-run", false, "print the plan and estimate, then exit")
	reportFlags := multiFlag{}
	fs.Var(&reportFlags, "report", "report.json of a judged run (repeatable)")
	setFlags := multiFlag{}
	fs.Var(&setFlags, "set", "question set carrying current targets and notes (repeatable)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, controlsUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval controls make flags: %v\n", err)
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "tributary-cli: eval controls make does not take arguments")
		return 2
	}
	reports := []string(reportFlags)
	if len(reports) == 0 {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval controls make needs at least one --report\n\n%s", controlsUsage)
		return 2
	}
	if strings.TrimSpace(*outDir) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval controls make needs --out\n\n%s", controlsUsage)
		return 2
	}
	if !evals.WithinPrivateOut(*outDir) {
		_, _ = fmt.Fprintf(stderr,
			"tributary-cli: controls may only be written under %s, because they carry report text (asked for %q)\n",
			evals.PrivateOutDir, *outDir)
		return 2
	}
	if *generate && *maxCost <= 0 {
		_, _ = fmt.Fprintln(stderr,
			"tributary-cli: --generate needs a positive --max-cost, so the bill cannot run away")
		return 2
	}

	set, counts, err := buildControlSet(reports)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	// Targets and notes come from the current set files, not from the report a control
	// was built out of. A stored report records the questions that run used, and a run
	// from before targets existed records none, so the control set would otherwise bake
	// in a stale standard and every later judgement would measure the untargeted half
	// of each reading dimension.
	if len(setFlags) > 0 {
		sets := make([]evals.Set, 0, len(setFlags))
		for _, path := range setFlags {
			s, serr := evals.Load(path)
			if serr != nil {
				_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", serr)
				return 1
			}
			sets = append(sets, s)
		}
		var missing []string
		set, missing = evals.ApplySetOverride(set, sets)
		if len(missing) > 0 {
			_, _ = fmt.Fprintf(stderr,
				"tributary-cli: %d question(s) are not in the --set files and keep their stored metadata: %s\n",
				len(missing), strings.Join(missing, ", "))
		}
		_, _ = fmt.Fprintf(stdout, "targets applied from %d set file(s)\n", len(sets))
	}
	_, _ = fmt.Fprintf(stdout, "originals: %d (%s)\ndeterministic controls: %d built, %d skipped\n",
		counts.originals, strings.Join(counts.perReport, ", "), counts.built, counts.skipped)

	// The deterministic build reads no model of any kind, so it must not need a
	// config, a key or a database. Only --generate loads configuration.
	if *generate {
		cfg, cfgErr := config.Load(config.PathFromFlag(*configFlag))
		if cfgErr != nil {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", cfgErr)
			return 1
		}
		handler := logx.NewHandler(stderr, cfg.LogLevel)
		log := logx.WithComponent(handler, "eval")
		refs, rerr := roleRefs(cfg, model.RoleUtility)
		if rerr != nil {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", rerr)
			return 2
		}
		prices := model.NewPricesFromConfig(cfg.Models)
		if err := evals.RequirePrices(prices, refs); err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
			return 2
		}
		if err := evals.RequireReasoningPrices(prices, refs); err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
			return 2
		}
		transformCount := len(evals.GeneratedTransforms())
		var transforms []string
		for _, name := range transformFlags {
			if !evals.IsGeneratedTransform(name) {
				_, _ = fmt.Fprintf(stderr,
					"tributary-cli: %q is not a model-written transform; the known ones are %s\n",
					name, strings.Join(evals.GeneratedTransforms(), ", "))
				return 2
			}
			transforms = append(transforms, name)
		}
		if len(transforms) > 0 {
			// Only the requested transforms are billed, so the estimate and the cap
			// must count those rather than the whole catalogue.
			transformCount = len(transforms)
		}
		// Priced at the sheet in force now, so the estimate agrees with the window the
		// dry run prints. Without this it quotes peak rates off-peak and overstates the
		// bill by half.
		est := evals.EstimateGenerate(prices.ResolvedAt(time.Now().UTC()), refs[0].Provider, refs[0].Model,
			counts.originals, transformCount, evals.PerItemChars(counts.promptChars, counts.originals))
		_, _ = fmt.Fprintf(stdout, "generation: %s\n", evals.DescribeCost(est))
		if *dryRun {
			_, _ = fmt.Fprintln(stdout, "dry run: no model call was made")
			return 0
		}
		if est.TotalUSD > *maxCost {
			_, _ = fmt.Fprintf(stderr,
				"tributary-cli: the estimate $%.4f exceeds --max-cost $%.2f; raise the cap or drop --generate\n",
				est.TotalUSD, *maxCost)
			return 2
		}
		ctx := context.Background()
		chain, cerr := model.NewChainFromConfig(ctx, cfg.Models, cfg.ModelAPIKeys, &model.RefusalDetector{}, nil)
		if cerr != nil {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", cerr)
			return 1
		}
		runner := evals.NewRunner(evals.Options{
			Chain: chain, Prompts: internprompts.Loader{}, Log: log,
			Prices:    prices,
			JudgeRole: model.RoleUtility,
		})
		perCall := est.TotalUSD / float64(max(est.Calls, 1))
		generated, usage, gerr := generateAll(ctx, runner, set, prices, refs[0],
			*concurrency, *maxCost, perCall, stderr, transforms)
		if gerr != nil {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", gerr)
			return 1
		}
		set.Items = append(set.Items, generated...)
		version, _ := internprompts.Loader{}.Version("eval_control.prompt")
		set.Generator = &evals.GeneratorInfo{
			Provider:      refs[0].Provider,
			Model:         refs[0].Model,
			PromptVersion: version,
			Usage:         usage,
			// Priced at the sheet in force when the rewrites ran: the peak rate
			// off-peak would report a bill twice the one the cap enforced.
			CostUSD: usage.WithCost(prices.ResolvedAt(time.Now().UTC()), refs[0].Provider, refs[0].Model).USD,
		}
		built, skipped := countControls(generated)
		_, _ = fmt.Fprintf(stdout, "generated controls: %d built, %d skipped\n", built, skipped)
		log.Info("eval_controls_generated",
			"built", built, "skipped", skipped, "cost_usd", set.Generator.CostUSD)
	}

	if err := evals.WriteControlSet(*outDir, set); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "controls: %s\nspot check: %s\nconfirmations: %s\n",
		filepath.Join(*outDir, evals.ControlSetFile),
		filepath.Join(*outDir, evals.SpotCheckFile),
		filepath.Join(*outDir, evals.ConfirmationsFile))
	return 0
}

// controlCounts summarises what a build produced, for the operator's line.
type controlCounts struct {
	originals   int
	built       int
	skipped     int
	promptChars int
	perReport   []string
}

// buildControlSet reads every report and builds the deterministic controls.
func buildControlSet(reports []string) (evals.ControlSet, controlCounts, error) {
	set := evals.ControlSet{SourceReports: append([]string(nil), reports...)}
	var counts controlCounts
	seenQuestion := make(map[string]bool)
	for _, path := range reports {
		questions, answers, err := evals.LoadOriginals(path)
		if err != nil {
			return set, counts, err
		}
		perReport := 0
		for i, q := range questions {
			if seenQuestion[q.ID] {
				continue
			}
			seenQuestion[q.ID] = true
			a := answers[i]
			set.Questions = append(set.Questions, q)
			set.Originals = append(set.Originals, a)
			counts.originals++
			counts.promptChars += len(a.Text) + passageChars(a.Passages)
			perReport++
			built, skipped := countControls(evals.BuildDeterministicControls(q, a, path))
			counts.built += built
			counts.skipped += skipped
			set.Items = append(set.Items, evals.BuildDeterministicControls(q, a, path)...)
		}
		counts.perReport = append(counts.perReport, fmt.Sprintf("%s: %d", filepath.Base(filepath.Dir(path)), perReport))
	}
	return set, counts, nil
}

// generateAll rewrites every original into the model-written controls, stopping at
// the cap rather than overshooting it.
//
// Rewrites run concurrently under a bound because each one re-sends a whole report:
// measured at ~79s per call, 42 calls run sequentially for the better part of an
// hour. The cap counts calls in flight, since a check that only saw settled work
// would admit a whole slate first.
func generateAll(
	ctx context.Context, r *evals.Runner, set evals.ControlSet, prices model.PriceTable,
	ref evals.ModelRef, concurrency int, maxCost float64, perCall float64, stderr io.Writer,
	transforms []string,
) ([]evals.Control, model.Usage, error) {
	if concurrency < 1 {
		concurrency = 1
	}
	// One slot per original, so a skipped question leaves a hole rather than
	// shifting every later index.
	slots := make([][]evals.Control, len(set.Originals))
	usages := make([]model.Usage, len(set.Originals))
	started := time.Now().UTC()
	var (
		mu       sync.Mutex
		spent    float64
		inFlight int
	)
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(concurrency)
	for i := range set.Originals {
		original := set.Originals[i]
		q, ok := questionFor(set, original.QuestionID)
		if !ok {
			continue
		}
		mu.Lock()
		overCap := maxCost > 0 && spent+float64(inFlight)*perCall >= maxCost
		if !overCap {
			inFlight++
		}
		mu.Unlock()
		if overCap {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: stopping at $%.4f before %q\n", spent, q.ID)
			break
		}
		g.Go(func() error {
			defer func() {
				mu.Lock()
				inFlight--
				mu.Unlock()
			}()
			if gctx.Err() != nil {
				return nil
			}
			controls, u, _ := r.GenerateControls(gctx, q, original, "", transforms)
			mu.Lock()
			spent += u.WithCostAt(prices, ref.Provider, ref.Model, started).USD
			mu.Unlock()
			slots[i] = controls
			usages[i] = u
			// One report the rewriter could not touch must not abort the set: the
			// deterministic controls are already built and still measurable.
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, model.Usage{}, err
	}
	var out []evals.Control
	var usage model.Usage
	for i := range slots {
		out = append(out, slots[i]...)
		usage = evals.SumUsage(usage, usages[i])
	}
	return out, usage, nil
}

func questionFor(set evals.ControlSet, id string) (evals.Question, bool) {
	for _, q := range set.Questions {
		if q.ID == id {
			return q, true
		}
	}
	return evals.Question{}, false
}

// countControls reports how many controls are usable and how many were skipped.
func countControls(controls []evals.Control) (built, skipped int) {
	for _, c := range controls {
		if c.SkippedReason != "" || c.Answer == nil {
			skipped++
			continue
		}
		built++
	}
	return built, skipped
}

func passageChars(passages []evals.Passage) int {
	n := 0
	for _, p := range passages {
		n += len(p.Text)
	}
	return n
}

// multiFlag collects a repeatable string flag in order.
type multiFlag []string

func (m *multiFlag) String() string { return strings.Join(*m, ",") }

func (m *multiFlag) Set(v string) error {
	if strings.TrimSpace(v) == "" {
		return fmt.Errorf("an empty value is not a path")
	}
	*m = append(*m, v)
	return nil
}

// promptVersions reads the version of every prompt a judged answer reads.
//
// The same list printInstrument shows, so what the operator sees on screen is exactly
// what the label records and what a later comparison checks.
func promptVersions(loader internprompts.Loader) map[string]string {
	out := make(map[string]string, 3)
	for _, prompt := range []string{"eval_judge.prompt", "eval_reading.prompt", "eval_claim.prompt"} {
		if version, err := loader.Version(prompt); err == nil {
			out[prompt] = version
		}
	}
	return out
}

// averageReadingDimensions is how many reading dimensions the set's questions are
// scored on, averaged over the items a run will judge.
//
// The estimate needs it because each reading dimension is now its own call. A set of
// research questions is scored on all three, so an estimate that assumed one call per
// item would understate the bill by about two thirds.
func averageReadingDimensions(set evals.ControlSet) int {
	byID := make(map[string]evals.Question, len(set.Questions))
	for _, q := range set.Questions {
		byID[q.ID] = q
	}
	total, items := 0, 0
	for _, a := range set.Originals {
		if q, ok := byID[a.QuestionID]; ok {
			total += len(evals.ReadingDimensionsFor(q))
			items++
		}
	}
	for _, c := range set.Items {
		if c.Answer == nil || c.SkippedReason != "" {
			continue
		}
		if q, ok := byID[c.QuestionID]; ok {
			total += len(evals.ReadingDimensionsFor(q))
			items++
		}
	}
	if items == 0 {
		return 0
	}
	// Rounded up, so an estimate errs towards refusing a run rather than overshooting.
	return (total + items - 1) / items
}

// printInstrument names the judge and every prompt version it will use.
//
// It runs before the first call because the instrument that produces the numbers is
// what a later reader needs, and it was once stale: a baseline measured a rubric two
// commits behind the code that reasoned about it, and nothing on screen said so.
func printInstrument(w io.Writer, loader internprompts.Loader, provider, name string) {
	_, _ = fmt.Fprintf(w, "instrument: %s/%s", provider, name)
	for _, prompt := range []string{"eval_judge.prompt", "eval_reading.prompt", "eval_claim.prompt"} {
		version, err := loader.Version(prompt)
		if err != nil {
			continue
		}
		_, _ = fmt.Fprintf(w, ", %s %s", prompt, version)
	}
	_, _ = fmt.Fprintln(w)
}

// evalControlsJudge judges every original and control, repeating each `reps` times.
func evalControlsJudge(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval controls judge", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	configFlag := fs.String("config", "", "config file")
	controlsDir := fs.String("controls", "", "controls directory from 'make'")
	label := fs.String("label", "", "step name for this measurement")
	reps := fs.Int("reps", 3, "how many times to judge each item")
	concurrency := fs.Int("concurrency", 4, "how many items to judge at once")
	dimensionFlags := multiFlag{}
	fs.Var(&dimensionFlags, "dimension",
		"only judge this reading dimension (repeatable); empty judges all three")
	samplePer := fs.Int("sample-per-dimension", 0,
		"judge at most this many controls per dimension; 0 judges every control")
	allowUntargeted := fs.Bool("allow-untargeted", false,
		"measure a reading dimension even when no question targets it")
	judgeRole := fs.String("judge-role", string(model.RoleUtility), "model role used for judging")
	maxCost := fs.Float64("max-cost", 0, "maximum spend in USD")
	dryRun := fs.Bool("dry-run", false, "print the plan and estimate, then exit")
	replace := fs.Bool("replace", false, "overwrite an existing label measured with a different instrument")
	setFlags := multiFlag{}
	fs.Var(&setFlags, "set", "question set to override targets and notes (repeatable)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, controlsUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval controls judge flags: %v\n", err)
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "tributary-cli: eval controls judge does not take arguments")
		return 2
	}
	if strings.TrimSpace(*controlsDir) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval controls judge needs --controls\n\n%s", controlsUsage)
		return 2
	}
	if strings.TrimSpace(*label) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval controls judge needs --label\n\n%s", controlsUsage)
		return 2
	}
	if *reps < 1 {
		_, _ = fmt.Fprintln(stderr, "tributary-cli: --reps must be at least 1")
		return 2
	}
	if *concurrency < 1 {
		_, _ = fmt.Fprintln(stderr, "tributary-cli: --concurrency must be at least 1")
		return 2
	}
	// One reading call per dimension, so restricting them is the main cost lever: a
	// run that measures one dimension makes two calls per item instead of four.
	var dimensions []evals.Dimension
	for _, name := range dimensionFlags {
		d := evals.Dimension(strings.TrimSpace(name))
		if !evals.IsReadingDimension(d) {
			_, _ = fmt.Fprintf(stderr,
				"tributary-cli: --dimension must be a reading dimension, not %q; the others are answered by the main call\n", name)
			return 2
		}
		dimensions = append(dimensions, d)
	}
	if *reps%2 == 0 {
		_, _ = fmt.Fprintln(stderr,
			"tributary-cli: --reps should be odd; a tie counts as a failure, so an even count decides nothing")
		return 2
	}
	if *maxCost <= 0 {
		_, _ = fmt.Fprintln(stderr,
			"tributary-cli: eval controls judge needs a positive --max-cost, so the bill cannot run away")
		return 2
	}

	set, err := evals.ReadControlSet(*controlsDir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	if len(set.Originals) == 0 {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %s holds no originals to judge\n", *controlsDir)
		return 1
	}
	if len(setFlags) > 0 {
		sets := make([]evals.Set, 0, len(setFlags))
		for _, path := range setFlags {
			s, serr := evals.Load(path)
			if serr != nil {
				_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", serr)
				return 1
			}
			sets = append(sets, s)
		}
		var missing []string
		set, missing = evals.ApplySetOverride(set, sets)
		if len(missing) > 0 {
			_, _ = fmt.Fprintf(stderr,
				"tributary-cli: %d question(s) are not in the --set files and keep their stored metadata: %s\n",
				len(missing), strings.Join(missing, ", "))
		}
	}

	// Refuse to measure a reading dimension that no question targets.
	//
	// A control set built from a stored report carries the questions that report
	// recorded, and a report written before targets existed records none. The run then
	// scores the untargeted half of the dimension — the faults, not the requirements —
	// and prints it as a figure. That is the same class of error as a stale prompt: the
	// number looks valid and answers a smaller question than the operator asked.
	measured := dimensions
	if len(measured) == 0 && len(set.Questions) > 0 {
		measured = evals.ReadingDimensionsFor(set.Questions[0])
	}
	if untargeted := set.UntargetedReadingDimensions(measured); len(untargeted) > 0 && !*allowUntargeted {
		names := make([]string, 0, len(untargeted))
		for _, d := range untargeted {
			names = append(names, string(d))
		}
		_, _ = fmt.Fprintf(stderr,
			"tributary-cli: no question in the control set carries targets for %s, so this run would "+
				"measure the faults without the requirements.\n"+
				"tributary-cli: pass --set with the current question set, or --allow-untargeted if a "+
				"faults-only figure is what you want.\n", strings.Join(names, ", "))
		return 2
	}

	cfg, err := config.Load(config.PathFromFlag(*configFlag))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	prices := model.NewPricesFromConfig(cfg.Models)
	role := model.Role(*judgeRole)
	refs, err := roleRefs(cfg, role)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 2
	}
	if err := evals.RequirePrices(prices, refs); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 2
	}
	if err := evals.RequireReasoningPrices(prices, refs); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 2
	}
	items := evals.SampledItemCount(set, *samplePer, dimensions)
	// Each item now costs one main call plus one per reading dimension, so the estimate
	// has to know how many reading dimensions this run will actually make.
	readingDims := averageReadingDimensions(set)
	if len(dimensions) > 0 {
		readingDims = len(dimensions)
	}
	// Priced at the sheet in force now, so the estimate agrees with the window the dry
	// run prints. Without this it quotes peak rates off-peak and overstates by half.
	est := evals.EstimateControlsJudge(prices.ResolvedAt(time.Now().UTC()), refs[0].Provider, refs[0].Model,
		items, *reps, evals.PerItemChars(setPromptChars(set), items), readingDims)
	// The time projection comes from a previously measured label, when one exists. A
	// cost estimate answers "how much"; this answers "how long", which is the question
	// that was once answered with the wrong number.
	if previous, perr := evals.ReadControlResults(*controlsDir, *label); perr == nil {
		est = est.ProjectTime(previous)
	}
	// One call's estimated cost, so the cap can count work in flight.
	perCall := 0.0
	if est.Calls > 0 {
		perCall = est.TotalUSD / float64(est.Calls)
	}
	_, _ = fmt.Fprintf(stdout, "items: %d of %d original(s) + %d control(s) × %d repeat(s)\n",
		items, len(set.Originals), usableControls(set), *reps)
	_, _ = fmt.Fprintf(stdout, "judge: %s/%s\nestimate: %s\n",
		refs[0].Provider, refs[0].Model, evals.DescribeCost(est))
	// Which sheet this run is billed at, and when that changes. Two runs of the same
	// work can differ by a factor of two, so a figure without its window cannot be
	// checked against the provider's bill.
	_, _ = fmt.Fprintf(stdout, "price: %s\n",
		prices.DescribePrices(refs[0].Provider, refs[0].Model, time.Now().UTC()))
	// Printed before any spend, because the instrument that produces the numbers is
	// the thing a later reader needs to know and the thing that was once stale.
	printInstrument(stdout, internprompts.Loader{}, refs[0].Provider, refs[0].Model)
	// Refuse to overwrite a label measured with a different instrument unless the
	// operator says so: silently replacing it would delete the only record of what the
	// earlier numbers meant.
	if existing, eerr := evals.ReadControlResults(*controlsDir, *label); eerr == nil && !*replace {
		incoming := evals.JudgeRecord{
			Model:          refs[0].Model,
			PromptVersions: promptVersions(internprompts.Loader{}),
		}
		if drift := existing.Judge.Incomparable(incoming); drift != "" {
			_, _ = fmt.Fprintf(stderr,
				"tributary-cli: label %q already exists and was measured with a different instrument: %s\n"+
					"tributary-cli: pass --replace to overwrite it, or choose another --label\n", *label, drift)
			return 2
		}
	}
	if *dryRun {
		_, _ = fmt.Fprintln(stdout, "dry run: no model call was made")
		return 0
	}
	if est.TotalUSD > *maxCost {
		_, _ = fmt.Fprintf(stderr,
			"tributary-cli: the estimate $%.4f exceeds --max-cost $%.2f; raise the cap\n", est.TotalUSD, *maxCost)
		return 2
	}

	handler := logx.NewHandler(stderr, cfg.LogLevel)
	log := logx.WithComponent(handler, "eval")
	ctx := context.Background()
	chain, cerr := model.NewChainFromConfig(ctx, cfg.Models, cfg.ModelAPIKeys, &model.RefusalDetector{}, nil)
	if cerr != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", cerr)
		return 1
	}
	runner := evals.NewRunner(evals.Options{
		Chain: chain, Prompts: internprompts.Loader{}, Log: log,
		Prices:    prices,
		MaxCost:   evals.USD(*maxCost),
		JudgeRole: role,
	})
	results, jerr := evals.JudgeControlRun(ctx, runner, evals.ControlJudgeRequest{
		Set: set, Label: *label, Reps: *reps, Prices: prices, MaxCost: *maxCost, Log: log,
		Concurrency:        *concurrency,
		Dimensions:         dimensions,
		SamplePerDimension: *samplePer,
		// The cap must count calls in flight, not only calls that have settled: a
		// concurrent run otherwise launches a whole slate past the limit before any
		// of them reports its cost.
		PerCallEstimate: perCall,
		OnItem: func(done, total int, itemID string, cost float64) {
			_, _ = fmt.Fprintf(stdout, "[%d/%d] %-48s $%.4f\n", done, total, itemID, cost)
		},
	})
	if jerr != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval controls judge: %v\n", jerr)
		return 1
	}
	results.SetOverride = []string(setFlags)
	if err := evals.WriteControlResults(*controlsDir, *label, set, results); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	log.Info("eval_controls_done",
		"label", *label, "items", items, "reps", *reps,
		"cost_usd", results.CostUSD, "partial", results.Partial)
	_, _ = fmt.Fprintf(stdout, "results: %s\nsummary: %s\n",
		filepath.Join(*controlsDir, *label, evals.ResultsFile),
		filepath.Join(*controlsDir, *label, evals.SummaryFile))
	return 0
}

func evalControlsSummarise(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval controls summarise", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	controlsDir := fs.String("controls", "", "controls directory")
	label := fs.String("label", "", "step name to summarise")
	confirmationsPath := fs.String("confirmations", "", "confirmations file (default the set's own)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, controlsUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval controls summarise flags: %v\n", err)
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "tributary-cli: eval controls summarise does not take arguments")
		return 2
	}
	if strings.TrimSpace(*controlsDir) == "" || strings.TrimSpace(*label) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval controls summarise needs --controls and --label\n\n%s", controlsUsage)
		return 2
	}
	set, err := evals.ReadControlSet(*controlsDir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	results, err := evals.ReadControlResults(*controlsDir, *label)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	confirmations, err := readConfirmations(*controlsDir, *confirmationsPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	// No model call: the confirmations arrive after the paid run, and this is how a
	// late yes changes a reported status without re-judging anything.
	results.Validation = evals.SummariseControls(set, results.Results, confirmations)
	if err := evals.WriteControlResults(*controlsDir, *label, set, results); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprint(stdout, evals.RenderControls(*label, set, results))
	return 0
}

func evalControlsSheet(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval controls sheet", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	controlsDir := fs.String("controls", "", "controls directory")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, controlsUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval controls sheet flags: %v\n", err)
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "tributary-cli: eval controls sheet does not take arguments")
		return 2
	}
	if strings.TrimSpace(*controlsDir) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval controls sheet needs --controls\n\n%s", controlsUsage)
		return 2
	}
	// No model call: the controls already exist, and only the order a person reads
	// them in changed. Answers already written are carried across.
	if err := evals.RenderControlSheet(*controlsDir); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "spot check: %s\nconfirmations: %s\n",
		filepath.Join(*controlsDir, evals.SpotCheckFile),
		filepath.Join(*controlsDir, evals.ConfirmationsFile))
	return 0
}

func evalControlsScore(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval controls score", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	controlsDir := fs.String("controls", "", "controls directory")
	label := fs.String("label", "", "step name for this measurement")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, controlsUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval controls score flags: %v\n", err)
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "tributary-cli: eval controls score does not take arguments")
		return 2
	}
	if strings.TrimSpace(*controlsDir) == "" || strings.TrimSpace(*label) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval controls score needs --controls and --label\n\n%s", controlsUsage)
		return 2
	}
	set, err := evals.ReadControlSet(*controlsDir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	// No model call: the count reads the text, so the same label is free to produce and
	// free to re-produce after a rule change.
	results, err := evals.ScoreCodeDimensions(set, *label)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	confirmations, err := readConfirmations(*controlsDir, "")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	results.Validation = evals.SummariseControls(set, results.Results, confirmations)
	if err := evals.WriteControlResults(*controlsDir, *label, set, results); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprint(stdout, evals.RenderControls(*label, set, results))
	return 0
}

func evalControlsCompare(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval controls compare", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	controlsDir := fs.String("controls", "", "controls directory")
	aLabel := fs.String("a", "", "label to compare from")
	bLabel := fs.String("b", "", "label to compare to")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, controlsUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval controls compare flags: %v\n", err)
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "tributary-cli: eval controls compare does not take arguments")
		return 2
	}
	if strings.TrimSpace(*controlsDir) == "" || strings.TrimSpace(*aLabel) == "" || strings.TrimSpace(*bLabel) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval controls compare needs --controls, --a and --b\n\n%s", controlsUsage)
		return 2
	}
	sets := make(map[string]evals.ControlResults, 2)
	for _, label := range []string{*aLabel, *bLabel} {
		got, err := evals.ReadControlResults(*controlsDir, label)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
			return 1
		}
		sets[label] = got
	}
	doc := evals.RenderControlComparison(*aLabel, sets[*aLabel], *bLabel, sets[*bLabel])
	path := filepath.Join(*controlsDir, "compare-"+*aLabel+"-"+*bLabel+".md")
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: write comparison: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "comparison: %s\n\n", path)
	_, _ = fmt.Fprint(stdout, doc)
	return 0
}

// readConfirmations prefers an explicit file, so an operator can try a set of
// answers without editing the one beside the controls.
func readConfirmations(controlsDir, path string) (map[string]string, error) {
	if strings.TrimSpace(path) == "" {
		return evals.ReadConfirmations(controlsDir)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read confirmations: %w", err)
	}
	var doc struct {
		Controls map[string]string `yaml:"controls"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse confirmations: %w", err)
	}
	out := make(map[string]string, len(doc.Controls))
	for id, answer := range doc.Controls {
		out[id] = strings.ToLower(strings.TrimSpace(answer))
	}
	return out, nil
}

// usableControls counts the controls that carry an answer.
func usableControls(set evals.ControlSet) int {
	n := 0
	for _, c := range set.Items {
		if c.Answer != nil && c.SkippedReason == "" {
			n++
		}
	}
	return n
}

// setPromptChars estimates the rendered prompt for one item. The judge prompt is a
// fixed template plus the answer and its passages, so the answer and passages are
// what vary.
func setPromptChars(set evals.ControlSet) int {
	total := 0
	for _, a := range set.Originals {
		total += len(a.Text) + passageChars(a.Passages)
	}
	for _, c := range set.Items {
		if c.Answer == nil {
			continue
		}
		total += len(c.Answer.Text) + passageChars(c.Answer.Passages)
	}
	return total
}
