package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os/signal"
	"syscall"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/embed"
	"github.com/commoddity/tributary/backend/logx"
)

const embedCheckUsage = `Usage: tributary-cli embed check [flags]

  --config PATH         config file (env TRIBUTARY_CONFIG, default tributary.yaml)
  --local-base-url URL  local embedding base URL
  --local-model ID      local model id
  --bulk-base-url URL   bulk embedding base URL
  --bulk-model ID       bulk model id
`

func embedCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: embed needs a subcommand\n\n%s", embedCheckUsage)
		return 2
	}
	switch args[0] {
	case "check":
		return embedCheck(args[1:], stdout, stderr)
	case "-h", "--help":
		_, _ = fmt.Fprint(stdout, embedCheckUsage)
		return 0
	default:
		_, _ = fmt.Fprintf(stderr, "tributary-cli: unknown embed command %q\n\n%s", args[0], embedCheckUsage)
		return 2
	}
}

func embedCheck(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("embed check", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	configFlag := fs.String("config", "", "config file")
	localURL := fs.String("local-base-url", "", "local embedding base URL")
	localModel := fs.String("local-model", "", "local model id")
	bulkURL := fs.String("bulk-base-url", "", "bulk embedding base URL")
	bulkModel := fs.String("bulk-model", "", "bulk model id")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, embedCheckUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary-cli: embed check flags: %v\n", err)
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "tributary-cli: embed check does not take arguments")
		return 2
	}
	required := []struct {
		name, val string
	}{
		{"--local-base-url", *localURL},
		{"--local-model", *localModel},
		{"--bulk-base-url", *bulkURL},
		{"--bulk-model", *bulkModel},
	}
	for _, r := range required {
		if r.val == "" {
			_, _ = fmt.Fprintf(stderr, "tributary-cli: embed check: %s is required\n", r.name)
			return 2
		}
	}
	if _, err := embed.ParseBaseURL(*bulkURL); err != nil {
		_, _ = fmt.Fprintln(stderr, "tributary-cli: embed check: invalid --bulk-base-url")
		return 2
	}
	cfg, err := config.Load(config.PathFromFlag(*configFlag))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: %v\n", err)
		return 1
	}
	handler := logx.NewHandler(stderr, cfg.LogLevel)
	settings := func(base, model, key string) embed.Settings {
		return embed.Settings{
			BaseURL:          base,
			Model:            model,
			APIKey:           key,
			BatchSize:        cfg.EmbedBatchSize,
			Concurrency:      cfg.EmbedConcurrency,
			RequestTimeout:   cfg.EmbedRequestTimeout,
			MaxRetries:       cfg.EmbedMaxRetries,
			MaxInputTokens:   cfg.EmbedMaxInputTokens,
			QueryInstruction: cfg.EmbedQueryInstruction,
			Dimensions:       cfg.EmbedDimensions,
			LogHandler:       handler,
		}
	}
	local, err := embed.New(settings(*localURL, *localModel, cfg.EmbedLocalAPIKey))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: embed check: %v\n", err)
		return 1
	}
	bulk, err := embed.New(settings(*bulkURL, *bulkModel, cfg.EmbedBulkAPIKey))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: embed check: %v\n", err)
		return 1
	}
	docs, queries, err := embed.CompatibilityTexts(cfg.EmbedMaxInputTokens)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: embed check: %v\n", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	minCosine, err := embed.Check(ctx, local, bulk, docs, queries)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: embed check: %v\n", err)
		return 1
	}
	pairs := len(docs) + len(queries)
	out := map[string]any{
		"outcome": "pass", "min_cosine": minCosine, "pairs": pairs, "threshold": embed.MinCompatibleCosine,
	}
	if !embed.Compatible(minCosine) {
		out["outcome"] = "refused"
	}
	enc := json.NewEncoder(stdout)
	if err := enc.Encode(out); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary-cli: embed check: write result: %v\n", err)
		return 1
	}
	if !embed.Compatible(minCosine) {
		return 1
	}
	return 0
}
