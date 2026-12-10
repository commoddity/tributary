package main

import (
	"log/slog"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/embed"
	"github.com/commoddity/tributary/backend/rerank"
	"github.com/commoddity/tributary/backend/search"
)

// newEmbedder builds the embedding client when the config supplies one.
func newEmbedder(cfg config.Config) (*embed.Client, error) {
	if cfg.EmbedBaseURL == "" || cfg.EmbedModel == "" {
		return nil, nil
	}
	return embed.New(embed.Settings{
		BaseURL: cfg.EmbedBaseURL, Model: cfg.EmbedModel, APIKey: cfg.EmbedAPIKey,
		BatchSize: cfg.EmbedBatchSize, Concurrency: cfg.EmbedConcurrency,
		RequestTimeout: cfg.EmbedRequestTimeout, MaxRetries: cfg.EmbedMaxRetries,
		MaxInputTokens: cfg.EmbedMaxInputTokens, QueryInstruction: cfg.EmbedQueryInstruction,
		Dimensions: cfg.EmbedDimensions,
	})
}

// newRetriever builds the search service the API, MCP and eval all read through.
//
// serve and eval must query the same pipeline, or an evaluation would be
// measuring a system nobody runs. Keeping construction in one place is what
// makes that true rather than intended.
func newRetriever(cfg config.Config, st *store.Store, emb *embed.Client, handler slog.Handler) (search.Retriever, error) {
	return newRetrieverWithKeep(cfg, st, emb, handler, 0)
}

// newRetrieverWithKeep builds the retriever with an optional larger keep.
//
// keepOverride exists for evaluation. A run measures recall at 5, 10 and 20, and
// the search service rejects a request whose limit exceeds its configured keep —
// so scoring at twenty is impossible unless the keep is raised for that run.
// Raising it here rather than lowering the measurement keeps recall@20 meaning
// what it says.
func newRetrieverWithKeep(cfg config.Config, st *store.Store, emb *embed.Client, handler slog.Handler, keepOverride int) (search.Retriever, error) {
	if st == nil {
		return nil, nil
	}
	keep := cfg.SearchKeep
	if keepOverride > keep {
		keep = keepOverride
	}
	settings := search.Settings{
		BM25Limit: cfg.SearchBM25Limit, VectorLimit: cfg.SearchVectorLimit, RRFK: cfg.SearchRRFK,
		Keep: keep, MaxPerDocument: cfg.SearchMaxPerDocument, MaxPerSource: cfg.SearchMaxPerSource,
		MaxQueryBytes: cfg.SearchMaxQueryBytes, TranscriptPad: cfg.ReadingTranscriptPad,
		DenyHosts: cfg.LinksDenyHosts, RerankCandidates: cfg.SearchRerankCandidates,
		RerankTimeout: cfg.RerankTimeout,
	}
	if cfg.RerankProvider == rerank.ProviderVoyage {
		client, err := rerank.New(rerank.Settings{
			BaseURL: cfg.RerankBaseURL, Model: cfg.RerankModel, APIKey: cfg.RerankAPIKey,
			Timeout: cfg.RerankTimeout, MaxDocTokens: cfg.RerankMaxDocTokens,
			MaxQueryTokens: cfg.RerankMaxQueryTokens, LogHandler: handler,
		})
		if err != nil {
			return nil, err
		}
		settings.Reranker = client
	}
	if cfg.RerankProvider == rerank.ProviderDeepInfra {
		client, err := rerank.NewDeepInfra(rerank.DeepInfraSettings{
			BaseURL: cfg.RerankBaseURL, Model: cfg.RerankModel, APIKey: cfg.RerankAPIKey,
			Timeout: cfg.RerankTimeout, MaxDocTokens: cfg.RerankMaxDocTokens,
			MaxQueryTokens: cfg.RerankMaxQueryTokens, Instruction: cfg.RerankInstruction,
			LogHandler: handler,
		})
		if err != nil {
			return nil, err
		}
		settings.Reranker = client
	}
	return search.New(st, emb, slog.New(handler), settings), nil
}
