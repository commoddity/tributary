// The eval controls commands.
//
// A control is a stored report with one defect in it. Building them is free; judging
// them costs money and is a separate command, so an operator can inspect what will be
// judged before approving the bill.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/model"
	internprompts "github.com/commoddity/tributary/backend/prompts"
)

const controlsUsage = `Usage: tributary eval controls make --report FILE [--report FILE ...] --out DIR [flags]

Builds known-bad copies of stored reports, for measuring whether the judge can fail.

  --report FILE     report.json of a judged run; repeatable (required)
  --out DIR         controls directory (must be under ` + evals.PrivateOutDir + `)
  --generate        add model-written controls (costs money; needs --max-cost)
  --max-cost USD    stop before exceeding this spend (default 0, which refuses --generate)
  --config PATH     config file (env TRIBUTARY_CONFIG, default tributary.yaml)
  --dry-run         print the item and call counts and the estimate, then exit
`

// evalControls dispatches the controls subcommands.
func evalControls(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintf(stderr, "tributary: eval controls needs a subcommand\n\n%s", controlsUsage)
		return 2
	}
	switch args[0] {
	case "make":
		return evalControlsMake(args[1:], stdout, stderr)
	case "-h", "--help":
		_, _ = fmt.Fprint(stdout, controlsUsage)
		return 0
	default:
		_, _ = fmt.Fprintf(stderr, "tributary: unknown eval controls command %q\n\n%s", args[0], controlsUsage)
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
		return nil, fmt.Errorf("tributary: models.%s_chain is empty in the config", role)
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
	dryRun := fs.Bool("dry-run", false, "print the plan and estimate, then exit")
	reportFlags := multiFlag{}
	fs.Var(&reportFlags, "report", "report.json of a judged run (repeatable)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, controlsUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary: eval controls make flags: %v\n", err)
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "tributary: eval controls make does not take arguments")
		return 2
	}
	reports := []string(reportFlags)
	if len(reports) == 0 {
		_, _ = fmt.Fprintf(stderr, "tributary: eval controls make needs at least one --report\n\n%s", controlsUsage)
		return 2
	}
	if strings.TrimSpace(*outDir) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary: eval controls make needs --out\n\n%s", controlsUsage)
		return 2
	}
	if !evals.WithinPrivateOut(*outDir) {
		_, _ = fmt.Fprintf(stderr,
			"tributary: controls may only be written under %s, because they carry report text (asked for %q)\n",
			evals.PrivateOutDir, *outDir)
		return 2
	}
	if *generate && *maxCost <= 0 {
		_, _ = fmt.Fprintln(stderr,
			"tributary: --generate needs a positive --max-cost, so the bill cannot run away")
		return 2
	}

	set, counts, err := buildControlSet(reports)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "originals: %d (%s)\ndeterministic controls: %d built, %d skipped\n",
		counts.originals, strings.Join(counts.perReport, ", "), counts.built, counts.skipped)

	cfg, err := config.Load(config.PathFromFlag(*configFlag))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	handler := logx.NewHandler(stderr, cfg.LogLevel)
	log := logx.WithComponent(handler, "eval")

	transformCount := 0
	if *generate {
		refs, rerr := roleRefs(cfg, model.RoleUtility)
		if rerr != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: %v\n", rerr)
			return 2
		}
		prices := model.NewPriceTable(cfg.Models.Prices)
		if err := evals.RequirePrices(prices, refs); err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
			return 2
		}
		if err := evals.RequireReasoningPrices(prices, refs); err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
			return 2
		}
		transformCount = len(evals.GeneratedTransforms())
		est := evals.EstimateGenerate(prices, refs[0].Provider, refs[0].Model,
			counts.originals, transformCount, counts.promptChars)
		_, _ = fmt.Fprintf(stdout, "generation: %s\n", evals.DescribeCost(est))
		if *dryRun {
			_, _ = fmt.Fprintln(stdout, "dry run: no model call was made")
			return 0
		}
		if est.TotalUSD > *maxCost {
			_, _ = fmt.Fprintf(stderr,
				"tributary: the estimate $%.4f exceeds --max-cost $%.2f; raise the cap or drop --generate\n",
				est.TotalUSD, *maxCost)
			return 2
		}
		ctx := context.Background()
		chain, cerr := model.NewChainFromConfig(ctx, cfg.Models, cfg.ModelAPIKeys, &model.RefusalDetector{}, nil)
		if cerr != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: %v\n", cerr)
			return 1
		}
		runner := evals.NewRunner(evals.Options{
			Chain: chain, Prompts: internprompts.Loader{}, Log: log,
			Prices:    prices,
			JudgeRole: model.RoleUtility,
		})
		generated, usage, gerr := generateAll(ctx, runner, set, prices)
		if gerr != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: %v\n", gerr)
			return 1
		}
		set.Items = append(set.Items, generated...)
		version, _ := internprompts.Loader{}.Version("eval_control.prompt")
		set.Generator = &evals.GeneratorInfo{
			Provider:      refs[0].Provider,
			Model:         refs[0].Model,
			PromptVersion: version,
			Usage:         usage,
			CostUSD:       usage.WithCost(prices, refs[0].Provider, refs[0].Model).USD,
		}
		built, skipped := countControls(generated)
		_, _ = fmt.Fprintf(stdout, "generated controls: %d built, %d skipped\n", built, skipped)
		log.Info("eval_controls_generated",
			"built", built, "skipped", skipped, "cost_usd", set.Generator.CostUSD)
	}

	if err := evals.WriteControlSet(*outDir, set); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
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
func generateAll(
	ctx context.Context, r *evals.Runner, set evals.ControlSet, prices model.PriceTable,
) ([]evals.Control, model.Usage, error) {
	var out []evals.Control
	var usage model.Usage
	for _, original := range set.Originals {
		q, ok := questionFor(set, original.QuestionID)
		if !ok {
			continue
		}
		if err := ctx.Err(); err != nil {
			return out, usage, err
		}
		controls, u, err := r.GenerateControls(ctx, q, original, "", nil)
		usage = evals.SumUsage(usage, u)
		if err != nil {
			// One report the rewriter could not touch must not abort the set: the
			// deterministic controls are already built and still measurable.
			continue
		}
		out = append(out, controls...)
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
