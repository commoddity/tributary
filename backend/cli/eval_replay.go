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

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/research"
)

// evalReplay re-writes a finished job's report from its own plan and evidence.
//
// This is the only measurement that separates the writer from everything before it. A normal
// run re-derives the plan and re-retrieves, so two runs of the same question differ for three
// reasons at once. Freezing the plan and the evidence leaves one: how much the writer varies
// given identical material.
//
// It reports two numbers. Agreement with the stored report says whether this run was
// reproducible at all; agreement between the replays says how much of the variation is
// sampling rather than material.
func evalReplay(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval replay", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	configFlag := fs.String("config", "", "config file")
	jobID := fs.String("job", "", "research job id to replay")
	reps := fs.Int("reps", 3, "how many times to re-write the report")
	outPath := fs.String("out", "", "file to write the comparison to")
	temperature := fs.Float64("temperature", -1, "sampling temperature for the replays; -1 keeps the provider default, which is what the run being replayed used")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, evalUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval replay flags: %v\n", err)
		return 2
	}
	if strings.TrimSpace(*jobID) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: eval replay needs --job\n\n%s", evalUsage)
		return 2
	}
	id, err := uuid.Parse(strings.TrimSpace(*jobID))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: --job %q is not a uuid\n", *jobID)
		return 2
	}
	if *reps < 2 {
		// One replay cannot be compared with itself, and the whole point is the spread.
		_, _ = fmt.Fprintf(stderr, "tributary-cli: --reps must be at least 2\n")
		return 2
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

	job, err := st.GetResearchJob(ctx, id)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	var plan research.Plan
	if err := json.Unmarshal(job.Plan, &plan); err != nil || len(plan.SubQuestions) == 0 {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: job %s has no stored plan; only a planned job can be replayed\n", id)
		return 1
	}

	chain, err := model.NewChainFromConfig(ctx, cfg.Models, cfg.ModelAPIKeys, &model.RefusalDetector{}, nil)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	if len(chain.Chat) == 0 {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: replay needs a configured chat provider\n")
		return 1
	}

	// Temperature is explicit because it is the variable being tested. -1 means "leave the
	// provider's default", which is what the run being replayed used unless configured.
	var temp *float64
	if *temperature >= 0 {
		temp = temperature
	}
	mdl := model.WithSampling(chain, temp, nil)

	deps := research.WriteDeps{
		Model: mdl, Loader: prompts.Loader{}, Store: st,
		PassageText: func(ctx context.Context, chunkID int64) (string, bool) {
			texts, err := st.ListChunkTexts(ctx, []int64{chunkID})
			if err != nil || len(texts) == 0 {
				return "", false
			}
			return texts[0].Text, true
		},
	}

	original, _ := st.LatestReportMarkdown(ctx, id)

	replays := make([]string, 0, *reps)
	for i := 0; i < *reps; i++ {
		rep, rerr := research.Replay(ctx, research.ReplayInput{Job: job, Plan: plan, Deps: deps})
		if rerr != nil {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: replay %d: %v\n", i+1, rerr)
			return 1
		}
		replays = append(replays, rep.Markdown())
		log.Info("replay", "job_id", id.String(), "run", i+1, "of", *reps)
	}

	doc := evals.RenderReplayReport(evals.ReplayComparison{
		JobID:    id.String(),
		Question: job.Question,
		Method:   job.Method,
		Original: original,
		Replays:  replays,
		Temp:     *temperature,
	})
	if *outPath != "" {
		if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: create out dir: %v\n", err)
			return 1
		}
		if err := os.WriteFile(*outPath, []byte(doc), 0o644); err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: write: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "replay comparison: %s\n\n", *outPath)
	}
	_, _ = fmt.Fprint(stdout, doc)
	return 0
}
