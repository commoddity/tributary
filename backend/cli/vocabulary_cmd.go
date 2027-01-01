package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v4"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/research"
	"github.com/commoddity/tributary/backend/stack"
	usagepkg "github.com/commoddity/tributary/backend/usage"
)

func (r *runtime) cmdVocabulary() *cobra.Command {
	root := &cobra.Command{
		Use:     "vocabulary",
		Short:   "Manage the operator-curated concept vocabulary",
		GroupID: "corpus",
	}
	root.PersistentFlags().String("config", "", "config file")
	root.AddCommand(r.vocabularyImport(), r.vocabularySnapshot(), r.vocabularyEvalSet(), r.vocabularyRegenerate())
	return root
}

func (r *runtime) vocabularyImport() *cobra.Command {
	return &cobra.Command{
		Use:   "import <path>",
		Short: "Import a vocabulary from JSON, YAML or JSONL",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, _ := cmd.Flags().GetString("config")
			if code := vocabularyImportRun(cmd.Context(), args[0], cfgPath, r.opts.Stdout, r.opts.Stderr); code != 0 {
				return &ExitError{Code: code}
			}
			return nil
		},
	}
}

func vocabularyImportRun(ctx context.Context, path, configPath string, stdout, stderr io.Writer) int {
	if ctx == nil {
		ctx = context.Background()
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	doc, err := parseVocabularyFile(raw)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	if err := store.ValidateVocabularyDocument(doc); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	cfg, err := config.Load(config.PathFromFlag(configPath))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	if cfg.DatabaseURL == "" {
		_, _ = fmt.Fprintln(stderr, "tributary: database url is not configured")
		return 1
	}
	dbURL, err := preflightDatabase(ctx, cfg.DatabaseURL)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "tributary: database unavailable")
		return 1
	}
	st, err := store.Open(ctx, dbURL)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "tributary: database unavailable")
		return 1
	}
	defer st.Close()
	res, err := st.ImportVocabulary(ctx, doc)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "vocabulary imported: %d terms, %d relations\n", res.Terms, res.Relations)
	return 0
}

func (r *runtime) vocabularyRegenerate() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "regenerate",
		Short: "Rewrite the example-question pool for the current corpus, guided by the vocabulary",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, _ := cmd.Flags().GetString("config")
			maxCost, _ := cmd.Flags().GetFloat64("max-cost")
			if code := vocabularyRegenerateRun(cmd.Context(), cfgPath, maxCost, r.opts.Stdout, r.opts.Stderr); code != 0 {
				return &ExitError{Code: code}
			}
			return nil
		},
	}
	cmd.Flags().Float64("max-cost", 0, "maximum spend in USD (required, must be positive)")
	return cmd
}

func parseVocabularyFile(raw []byte) (store.VocabularyDocument, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return store.VocabularyDocument{}, fmt.Errorf("vocabulary: file is empty")
	}
	if looksLikeJSONL(trimmed) && !bytes.Contains(trimmed, []byte(`"terms"`)) {
		return parseVocabularyJSONL(trimmed)
	}
	if trimmed[0] != '{' && trimmed[0] != '[' {
		var doc store.VocabularyDocument
		if err := yaml.Unmarshal(trimmed, &doc); err != nil {
			return store.VocabularyDocument{}, fmt.Errorf("vocabulary: parse YAML: %w", err)
		}
		return normalizeVocabularyDocument(doc)
	}
	var rawDoc rawVocabulary
	if err := json.Unmarshal(trimmed, &rawDoc); err != nil {
		return store.VocabularyDocument{}, fmt.Errorf("vocabulary: parse JSON: %w", err)
	}
	return rawDoc.resolve()
}

type rawVocabulary struct {
	Terms     []store.VocabularyTerm  `json:"terms"`
	Relations []rawVocabularyRelation `json:"relations"`
}

type rawVocabularyRelation struct {
	From      string `json:"from"`
	Predicate string `json:"predicate"`
	To        string `json:"to"`
	Why       string `json:"why"`
}

func (r rawVocabulary) resolve() (store.VocabularyDocument, error) {
	doc := store.VocabularyDocument{Terms: r.Terms}
	for _, rel := range r.Relations {
		from, ok := normalizeRelationTerm(rel.From, r.Terms)
		if !ok {
			return store.VocabularyDocument{}, fmt.Errorf("vocabulary: relation from %q does not name a term", rel.From)
		}
		to, ok := normalizeRelationTerm(rel.To, r.Terms)
		if !ok {
			return store.VocabularyDocument{}, fmt.Errorf("vocabulary: relation to %q does not name a term", rel.To)
		}
		doc.Relations = append(doc.Relations, store.VocabularyRelation{
			From: from, Predicate: rel.Predicate, To: to, Why: rel.Why,
		})
	}
	return doc, nil
}

func normalizeRelationTerm(value string, terms []store.VocabularyTerm) (string, bool) {
	v := strings.TrimSpace(value)
	if v == "" {
		return "", false
	}
	lower := strings.ToLower(v)
	for _, t := range terms {
		if t.Slug == v || strings.EqualFold(t.Term, v) || t.Slug == lower {
			return t.Slug, true
		}
	}
	return "", false
}

func normalizeVocabularyDocument(doc store.VocabularyDocument) (store.VocabularyDocument, error) {
	relations := make([]store.VocabularyRelation, 0, len(doc.Relations))
	for _, rel := range doc.Relations {
		from, ok := normalizeRelationTerm(rel.From, doc.Terms)
		if !ok {
			return store.VocabularyDocument{}, fmt.Errorf("vocabulary: relation from %q does not name a term", rel.From)
		}
		to, ok := normalizeRelationTerm(rel.To, doc.Terms)
		if !ok {
			return store.VocabularyDocument{}, fmt.Errorf("vocabulary: relation to %q does not name a term", rel.To)
		}
		relations = append(relations, store.VocabularyRelation{From: from, Predicate: rel.Predicate, To: to, Why: rel.Why})
	}
	doc.Relations = relations
	return doc, nil
}

func looksLikeJSONL(trimmed []byte) bool {
	lines := bytes.Split(trimmed, []byte("\n"))
	count := 0
	for _, line := range lines {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		count++
		if line[0] != '{' {
			return false
		}
	}
	return count > 1 || (count == 1 && bytes.Contains(trimmed, []byte(`"slug"`)))
}

func parseVocabularyJSONL(raw []byte) (store.VocabularyDocument, error) {
	doc := store.VocabularyDocument{}
	var relationLines []rawVocabularyRelation
	for i, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var probe struct {
			Slug      string                  `json:"slug"`
			Term      string                  `json:"term"`
			Kind      string                  `json:"kind"`
			Senses    []store.VocabularySense `json:"senses"`
			From      string                  `json:"from"`
			Predicate string                  `json:"predicate"`
			To        string                  `json:"to"`
			Why       string                  `json:"why"`
		}
		if err := json.Unmarshal([]byte(line), &probe); err != nil {
			return store.VocabularyDocument{}, fmt.Errorf("vocabulary: JSONL line %d: %w", i+1, err)
		}
		switch {
		case probe.Slug != "":
			doc.Terms = append(doc.Terms, store.VocabularyTerm{
				Slug: probe.Slug, Term: probe.Term, Kind: probe.Kind, Senses: probe.Senses,
			})
		case probe.From != "" || probe.To != "":
			relationLines = append(relationLines, rawVocabularyRelation{
				From: probe.From, Predicate: probe.Predicate, To: probe.To, Why: probe.Why,
			})
		default:
			return store.VocabularyDocument{}, fmt.Errorf("vocabulary: JSONL line %d has neither a term nor a relation", i+1)
		}
	}
	resolved, err := rawVocabulary{Terms: doc.Terms, Relations: relationLines}.resolve()
	if err != nil {
		return store.VocabularyDocument{}, err
	}
	return resolved, nil
}

func (r *runtime) vocabularySnapshot() *cobra.Command {
	return &cobra.Command{
		Use:   "snapshot",
		Short: "Snapshot the suggestion pool for the current corpus fingerprint",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, _ := cmd.Flags().GetString("config")
			out, _ := cmd.Flags().GetString("out")
			if code := vocabularySnapshotRun(cmd.Context(), cfgPath, out, r.opts.Stdout, r.opts.Stderr); code != 0 {
				return &ExitError{Code: code}
			}
			return nil
		},
	}
}

func (r *runtime) vocabularyEvalSet() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "eval-set",
		Short: "Build a runnable paired-eval question set from collections and the suggestion pool",
		RunE: func(cmd *cobra.Command, args []string) error {
			collections, _ := cmd.Flags().GetString("collections")
			suggestions, _ := cmd.Flags().GetString("suggestions")
			out, _ := cmd.Flags().GetString("out")
			name, _ := cmd.Flags().GetString("name")
			limit, _ := cmd.Flags().GetInt("limit")
			if code := vocabularyEvalSetRun(collections, suggestions, out, name, limit, r.opts.Stdout, r.opts.Stderr); code != 0 {
				return &ExitError{Code: code}
			}
			return nil
		},
	}
	cmd.Flags().String("collections", "", "collections brief JSON")
	cmd.Flags().String("suggestions", "", "suggestion-pool snapshot JSON")
	cmd.Flags().String("out", "", "question set YAML to write")
	cmd.Flags().String("name", "vocabulary-paired", "name for the set")
	cmd.Flags().Int("limit", 20, "most questions to write")
	return cmd
}

func vocabularySnapshotRun(ctx context.Context, configPath, out string, stdout, stderr io.Writer) int {
	if ctx == nil {
		ctx = context.Background()
	}
	if strings.TrimSpace(out) == "" {
		_, _ = fmt.Fprintln(stderr, "tributary: vocabulary snapshot needs --out")
		return 2
	}
	cfg, err := config.Load(config.PathFromFlag(configPath))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	if cfg.DatabaseURL == "" {
		_, _ = fmt.Fprintln(stderr, "tributary: database url is not configured")
		return 1
	}
	dbURL, err := preflightDatabase(ctx, cfg.DatabaseURL)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "tributary: database unavailable")
		return 1
	}
	st, err := store.Open(ctx, dbURL)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "tributary: database unavailable")
		return 1
	}
	defer st.Close()
	fingerprint, err := st.CorpusFingerprint(ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	methods, err := st.Suggestions(ctx, fingerprint)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	entries := make(map[string][]evals.SuggestionEntry, len(methods))
	for method, list := range methods {
		for _, s := range list {
			works := make([]string, 0, len(s.Works))
			for _, w := range s.Works {
				if strings.TrimSpace(w.Title) != "" {
					works = append(works, w.Title)
				}
			}
			entries[method] = append(entries[method], evals.SuggestionEntry{
				Question: s.Question, Claim: s.Claim, Works: works,
			})
		}
	}
	snap := evals.SnapshotSuggestions(fingerprint, entries)
	body, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: create out dir: %v\n", err)
		return 1
	}
	if err := os.WriteFile(out, body, 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: write snapshot: %v\n", err)
		return 1
	}
	total := 0
	for _, list := range methods {
		total += len(list)
	}
	_, _ = fmt.Fprintf(stdout, "snapshot: %d suggestion(s), fingerprint %s\n", total, fingerprint)
	return 0
}

func vocabularyEvalSetRun(collections, suggestions, out, name string, limit int, stdout, stderr io.Writer) int {
	if strings.TrimSpace(out) == "" {
		_, _ = fmt.Fprintln(stderr, "tributary: vocabulary eval-set needs --out")
		return 2
	}
	var seeds []evals.SeedQuestion
	if strings.TrimSpace(collections) != "" {
		raw, err := os.ReadFile(collections)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
			return 1
		}
		brief, err := evals.ParseCollectionsBrief(raw)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
			return 1
		}
		seeds = append(seeds, evals.SeedQuestionsFromCollections(brief, limit)...)
	}
	if strings.TrimSpace(suggestions) != "" {
		raw, err := os.ReadFile(suggestions)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
			return 1
		}
		snap, err := evals.ParseSuggestionSnapshot(raw)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
			return 1
		}
		seeds = append(seeds, evals.SeedQuestionsFromSuggestions(snap)...)
	}
	if len(seeds) == 0 {
		_, _ = fmt.Fprintln(stderr, "tributary: vocabulary eval-set needs --collections or --suggestions with at least one question")
		return 2
	}
	set := evals.VocabEvalSet(name, seeds, nil, limit)
	body, err := yaml.Marshal(set)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: marshal set: %v\n", err)
		return 1
	}
	if _, err := evals.Parse(body); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: the built set is not valid: %v\n", err)
		return 1
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: create out dir: %v\n", err)
		return 1
	}
	if err := os.WriteFile(out, body, 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: write set: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "set: %s (%d question(s))\n", out, len(set.Questions))
	return 0
}

func vocabularyRegenerateRun(ctx context.Context, configPath string, maxCost float64, stdout, stderr io.Writer) int {
	if ctx == nil {
		ctx = context.Background()
	}
	if maxCost <= 0 {
		_, _ = fmt.Fprintln(stderr, "tributary: vocabulary regenerate needs a positive --max-cost")
		return 2
	}
	cfg, err := config.Load(config.PathFromFlag(configPath))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	if cfg.DatabaseURL == "" {
		_, _ = fmt.Fprintln(stderr, "tributary: database url is not configured")
		return 1
	}
	dbURL, err := preflightDatabase(ctx, cfg.DatabaseURL)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "tributary: database unavailable")
		return 1
	}
	st, err := store.Open(ctx, dbURL)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "tributary: database unavailable")
		return 1
	}
	defer st.Close()
	emb, err := stack.NewEmbedder(cfg)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	handler := logx.NewHandler(stderr, cfg.LogLevel)
	retriever, err := stack.NewRetriever(cfg, st, emb, handler)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	chain, err := model.NewChainFromConfig(ctx, cfg.Models, cfg.ModelAPIKeys, &model.RefusalDetector{}, usagepkg.ChainRecorder{})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	limiter := usagepkg.NewLimiter(usagepkg.Config{
		Store: st,
		Limits: usagepkg.Limits{
			DailyQuick: cfg.UsageDailyQuick, DailyResearch: cfg.UsageDailyResearch,
		},
		Settings: usagepkg.Settings{
			DailyQuick: cfg.UsageDailyQuick, DailyResearch: cfg.UsageDailyResearch,
			MonthlyCapUSD: cfg.UsageMonthlyCapUSD,
		},
		Prices:    model.NewPricesFromConfig(cfg.Models),
		MaxOutput: cfg.UsageEstimateOutputTokens,
		Handler:   handler,
	})
	deps := stack.NewSuggestionPool(st, retriever, chain, limiter, handler)
	if deps == nil {
		_, _ = fmt.Fprintln(stderr, "tributary: suggestion generation is not configured")
		return 1
	}
	deps.Force = true
	deps.Log = func(msg string, args ...any) {
		_, _ = fmt.Fprintf(stdout, "%s\n", msg)
	}
	monthStart := time.Now().UTC().Truncate(24 * time.Hour)
	before, _ := st.MonthlySpend(ctx, monthStart, "system:suggestions")
	generated, genErr := research.EnsurePool(ctx, *deps)
	after, _ := st.MonthlySpend(ctx, monthStart, "system:suggestions")
	_, _ = fmt.Fprintf(stdout, "spent: $%.4f of $%.2f cap\n", after-before, maxCost)
	if genErr != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", genErr)
		return 1
	}
	if !generated {
		_, _ = fmt.Fprintln(stderr, "tributary: nothing was generated")
		return 1
	}
	return 0
}
