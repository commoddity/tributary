package main

import (
	"log/slog"

	"github.com/commoddity/tributary/internal/auth"
	"github.com/commoddity/tributary/internal/config"
	"github.com/commoddity/tributary/internal/embed"
	"github.com/commoddity/tributary/internal/ingest"
	"github.com/commoddity/tributary/internal/logx"
	"github.com/commoddity/tributary/internal/server"
	"github.com/commoddity/tributary/internal/store"
)

func buildServer(cfg config.Config, handler slog.Handler, st *store.Store, checks []server.ReadyCheck) (*server.Server, error) {
	var emb *embed.Client
	if cfg.EmbedBaseURL != "" && cfg.EmbedModel != "" {
		c, err := embed.New(embed.Settings{
			BaseURL: cfg.EmbedBaseURL, Model: cfg.EmbedModel, APIKey: cfg.EmbedAPIKey,
			BatchSize: cfg.EmbedBatchSize, Concurrency: cfg.EmbedConcurrency,
			RequestTimeout: cfg.EmbedRequestTimeout, MaxRetries: cfg.EmbedMaxRetries,
			MaxInputTokens: cfg.EmbedMaxInputTokens, QueryInstruction: cfg.EmbedQueryInstruction,
		})
		if err != nil {
			return nil, err
		}
		emb = c
	}
	srv := server.New(server.Options{
		Listen: cfg.HTTPListen, ShutdownTimeout: cfg.ShutdownTimeout,
		Handler: handler, Auth: auth.NewDevToken(cfg.DevToken), Ready: checks,
	})
	svc := &ingest.Pipeline{
		Store: st, Embedder: emb, Log: logx.WithComponent(handler, "ingest"),
		MaxDocumentBytes: cfg.MaxDocumentBytes, MaxTokens: cfg.MaxTokens,
		TranscriptWindow: cfg.TranscriptWindow, EmbedModel: cfg.EmbedModel,
		EmbedEndpointLabel: cfg.EmbedEndpointLabel,
	}
	ingest.Register(srv, ingest.Deps{
		Service: svc, MaxDocuments: cfg.MaxDocuments, MaxRequestBytes: cfg.MaxRequestBytes,
		MaxDocumentBytes: cfg.MaxDocumentBytes, Log: logx.WithComponent(handler, "ingest"),
	})
	return srv, nil
}
