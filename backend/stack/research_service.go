package stack

import (
	"context"
	"log/slog"
	"time"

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

// NewResearchService wires the research job engine the API and eval share.
func NewResearchService(cfg config.Config, st *store.Store, retriever search.Retriever, chain *model.Chain, handler slog.Handler) *research.Service {
	methods := []string{"build-a-timeline", "compare-sources", "literature-review"}
	catalog, _ := skills.Load(cfg.ResearchMethodDirs)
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
	}
	writer := research.WriteDeps{
		Model: mdl, Loader: prompts.Loader{}, Store: st,
		PassageText: func(ctx context.Context, chunkID int64) (string, bool) {
			texts, err := st.ListChunkTexts(ctx, []int64{chunkID})
			if err != nil || len(texts) == 0 {
				return "", false
			}
			return texts[0].Text, true
		},
	}
	svc := &research.Service{
		Engine: &research.Engine{
			Backend: research.StoreBackend{Store: st}, BudgetUSD: budget, Lease: lease,
			Log: log,
		},
		Model: mdl, MethodNames: methods, Ground: ground, Store: st,
		Harvest: deps, Hub: hub, Methods: &catalog, Writer: writer,
		Conversations: st, Log: log,
	}
	// A clarification cannot run without a chat model, so the zero Clarifier is left in
	// place then: it reports "no report" rather than panicking on a nil chain. The case
	// is also unreachable in practice, because writing a report needs that same model.
	if chain != nil {
		engine := clarify.NewEngine(retriever, chain, log, cfg.SearchKeep)
		engine.Budget = reading.Budget{
			Tokens:      cfg.ChatContextBudgetTokens,
			MinPassages: cfg.ChatMinPassages,
		}
		svc.Clarifier = research.CorpusClarifier{Store: st, Engine: engine, Prompts: prompts.Loader{}}
	}
	return svc
}
