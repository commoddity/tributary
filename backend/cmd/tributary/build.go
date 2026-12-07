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
	if st == nil {
		return nil, nil
	}
	settings := search.Settings{
		BM25Limit: cfg.SearchBM25Limit, VectorLimit: cfg.SearchVectorLimit, RRFK: cfg.SearchRRFK,
		Keep: cfg.SearchKeep, MaxPerDocument: cfg.SearchMaxPerDocument, MaxPerSource: cfg.SearchMaxPerSource,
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
