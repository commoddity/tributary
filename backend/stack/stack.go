// Package stack constructs the embedding client and search retriever the server and eval share.
package stack

import (
	"log/slog"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/embed"
	"github.com/commoddity/tributary/backend/rerank"
	"github.com/commoddity/tributary/backend/search"
)

// NewEmbedder builds the embedding client when the config supplies one.
func NewEmbedder(cfg config.Config) (*embed.Client, error) {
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

// NewRetriever builds the search service the API, MCP and eval all read through.
func NewRetriever(cfg config.Config, st *store.Store, emb *embed.Client, handler slog.Handler) (search.Retriever, error) {
	return NewRetrieverWithKeep(cfg, st, emb, handler, 0)
}

// NewRetrieverWithKeep builds the retriever with an optional larger keep for evaluation recall@20.
func NewRetrieverWithKeep(cfg config.Config, st *store.Store, emb *embed.Client, handler slog.Handler, keepOverride int) (search.Retriever, error) {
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
