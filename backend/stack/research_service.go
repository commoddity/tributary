package stack

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/research"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/skills"
)

// NewResearchService wires the research job engine the API and eval share. A
// method directory that fails to load is an error rather than a silent fall back
// to the three built-in names, so an operator's typo fails in every binary that
// can run research, not only in `serve`.
func NewResearchService(cfg config.Config, st *store.Store, retriever search.Retriever, chain *model.Chain, handler slog.Handler) (*research.Service, error) {
	methods := []string{"build-a-timeline", "compare-sources", "literature-review", "simple-retrieval"}
	catalog, err := skills.Load(cfg.ResearchMethodDirs)
	if err != nil {
		return nil, fmt.Errorf("stack: research methods: %w", err)
	}
	if names := catalog.List(); len(names) > 0 {
		methods = methods[:0]
		for _, item := range names {
			methods = append(methods, item.Name)
		}
	}
	budget := cfg.ResearchJobBudgetUSD
	if budget <= 0 {
		budget = 0.25
	}
	lease := cfg.ResearchLeaseTTL
	if lease <= 0 {
		lease = 30 * time.Second
	}
	reviewCaps := research.ReviewCaps{
		GapRounds:     cfg.ResearchGapRoundCap,
		RewriteRounds: cfg.ResearchRewriteRoundCap,
	}
	var mdl model.Model
	if chain != nil {
		mdl = model.WithSampling(chain, cfg.ResearchTemperature, nil)
	}
	var ground research.FacetLister
	if retriever != nil {
		ground = retriever
	}
	hub := research.NewHub()
	log := slog.New(handler)
	deps := research.HarvestDeps{
		Retriever: retriever, Model: mdl, Store: st, Methods: methods,
		Config: research.DefaultHarvest(), Log: logx.WithComponent(handler, "research"),
		SkipRerank: !cfg.ResearchRerank,
		ChunkTexts: st.ChunkTextsByID,
	}
	writer := research.WriteDeps{
		Model: mdl, Loader: prompts.Loader{}, Store: st,
		WriterNoThinking:   cfg.ResearchWriterThinking == "off",
		ReviewerNoThinking: cfg.ResearchReviewerThinking == "off",
		PassageText: func(ctx context.Context, chunkID int64) (string, bool) {
			if retriever != nil {
				if unit, err := retriever.Expand(ctx, chunkID); err == nil && strings.TrimSpace(unit.Text) != "" {
					return unit.Text, true
				}
			}
			texts, err := st.ListChunkTexts(ctx, []int64{chunkID})
			if err != nil || len(texts) == 0 {
				return "", false
			}
			return texts[0].Text, true
		},
		PassageLocator: func(ctx context.Context, chunkID int64) (reading.Locator, bool) {
			if retriever != nil {
				if unit, err := retriever.Expand(ctx, chunkID); err == nil && strings.TrimSpace(unit.Text) != "" {
					return unit.Locator, true
				}
			}
			return reading.Locator{}, false
		},
	}
	svc := &research.Service{
		Engine: &research.Engine{
			Backend: research.StoreBackend{Store: st}, BudgetUSD: budget, Lease: lease,
			Prices: model.NewPricesFromConfig(cfg.Models), Log: log,
			ReviewCaps: &reviewCaps,
		},
		Model: mdl, MethodNames: methods, Ground: ground, Store: st,
		Harvest: deps, Hub: hub, Methods: &catalog, Writer: writer,
		Conversations: st, Log: log, Temperature: cfg.ResearchTemperature,
		TriggerTerms:          cfg.ResearchTriggerTerms,
		Vocabulary:            st,
		VocabularyEnabled:     cfg.ResearchVocabulary,
		ReviewCaps:            &reviewCaps,
		PostHarvestCheckpoint: cfg.ResearchPostHarvestCheckpoint,
	}
	svc.Trace = func(ctx context.Context, jobID uuid.UUID, r research.TraceRecord) error {
		return st.SaveTraceSpan(ctx, jobID, r.Stage, r.SubQuestionID, r.Turn, r.Kind, r.Payload, r.StartedAt, r.FinishedAt, r.DurationMS)
	}
	if chain != nil {
		engine := clarify.NewEngine(retriever, chain, log, cfg.SearchKeep)
		engine.Budget = reading.Budget{
			Tokens:      cfg.ChatContextBudgetTokens,
			MinPassages: cfg.ChatMinPassages,
		}
		engine.ChunkTexts = st.ChunkTextsByID
		svc.Clarifier = research.CorpusClarifier{Store: st, Engine: engine, Prompts: prompts.Loader{}, Trace: svc.Trace}
	}
	return svc, nil
}
