package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/commoddity/tributary/internal/admin"
	"github.com/commoddity/tributary/internal/api"
	"github.com/commoddity/tributary/internal/auth"
	"github.com/commoddity/tributary/internal/chat"
	"github.com/commoddity/tributary/internal/config"
	"github.com/commoddity/tributary/internal/embed"
	"github.com/commoddity/tributary/internal/identity"
	"github.com/commoddity/tributary/internal/ingest"
	"github.com/commoddity/tributary/internal/logx"
	"github.com/commoddity/tributary/internal/mcp"
	"github.com/commoddity/tributary/internal/model"
	"github.com/commoddity/tributary/internal/policy"
	"github.com/commoddity/tributary/internal/prompts"
	"github.com/commoddity/tributary/internal/rerank"
	"github.com/commoddity/tributary/internal/search"
	"github.com/commoddity/tributary/internal/server"
	"github.com/commoddity/tributary/internal/store"
	usagepkg "github.com/commoddity/tributary/internal/usage"
)

// jwksMinRefresh bounds how often an unknown kid may force a JWKS refresh.
const jwksMinRefresh = 30 * time.Second

// newAuthenticator builds the access-token validator from the identity
// settings. serve refuses to start when they are missing.
func newAuthenticator(cfg config.Config, log *slog.Logger) (*identity.Validator, error) {
	if cfg.IdentityIssuer == "" {
		return nil, errors.New("identity.issuer is not configured")
	}
	if cfg.IdentityAudience == "" {
		return nil, errors.New("identity.audience is not configured")
	}
	client, err := identity.NewHTTPClient(cfg.IdentityCAFile)
	if err != nil {
		return nil, fmt.Errorf("identity.ca_file: %w", err)
	}
	return identity.New(identity.Settings{
		Issuer: cfg.IdentityIssuer, Audience: cfg.IdentityAudience,
		CacheTTL: cfg.IdentityJWKSCacheTTL, Leeway: cfg.IdentityLeeway,
		MinRefresh: jwksMinRefresh, Client: client, Log: log,
	})
}

// newManagement builds the Management API client the admin screen uses. It is
// optional: without a client id and secret the admin routes are not mounted, and
// the rest of the service behaves exactly as before.
func newManagement(cfg config.Config, log *slog.Logger, client *http.Client) (*identity.Management, error) {
	if cfg.ManagementClientID == "" || cfg.ManagementClientSecret == "" {
		return nil, nil
	}
	return identity.NewManagement(identity.ManagementSettings{
		Issuer: cfg.IdentityIssuer, ClientID: cfg.ManagementClientID,
		ClientSecret: cfg.ManagementClientSecret, Client: client, Log: log,
	})
}

// overrideAdapter bridges identity.Limits to usage.Limits. Both are the same
// two fields, but neither package should import the other's type.
type overrideAdapter struct{ inner *identity.Overrides }

func (a overrideAdapter) For(ctx context.Context, subject string) (usagepkg.Limits, error) {
	l, err := a.inner.For(ctx, subject)
	return usagepkg.Limits{DailyQuick: l.DailyQuick, DailyResearch: l.DailyResearch}, err
}

// adminRoles reads the auth server's roles once at startup. The screen assigns
// only roles that exist, so a renamed role cannot be written by mistake.
func adminRoles(mgmt *identity.Management) []identity.Role {
	roles, err := mgmt.ListRoles(context.Background())
	if err != nil {
		return nil
	}
	out := make([]identity.Role, 0, len(roles))
	for _, r := range roles {
		switch r.Name {
		case "reader", "researcher", "admin":
			out = append(out, r)
		}
	}
	return out
}

// headChatModel returns the first provider and model of the chat chain, which
// the reservation estimate is priced against.
func headChatModel(cfg config.Config) func() (string, string) {
	return func() (string, string) {
		if len(cfg.Models.ChatChain) == 0 {
			return "", ""
		}
		head := cfg.Models.ChatChain[0]
		return head.Provider, head.Model
	}
}

func buildServer(cfg config.Config, handler slog.Handler, st *store.Store, checks []server.ReadyCheck, authn auth.Authenticator) (*server.Server, error) {
	var emb *embed.Client
	if cfg.EmbedBaseURL != "" && cfg.EmbedModel != "" {
		c, err := embed.New(embed.Settings{
			BaseURL: cfg.EmbedBaseURL, Model: cfg.EmbedModel, APIKey: cfg.EmbedAPIKey,
			BatchSize: cfg.EmbedBatchSize, Concurrency: cfg.EmbedConcurrency,
			RequestTimeout: cfg.EmbedRequestTimeout, MaxRetries: cfg.EmbedMaxRetries,
			MaxInputTokens: cfg.EmbedMaxInputTokens, QueryInstruction: cfg.EmbedQueryInstruction,
			Dimensions: cfg.EmbedDimensions,
		})
		if err != nil {
			return nil, err
		}
		emb = c
	}
	srv := server.New(server.Options{
		Listen: cfg.HTTPListen, ShutdownTimeout: cfg.ShutdownTimeout,
		Handler: handler, Auth: authn, Ready: checks,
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
	var retriever search.Retriever
	if st != nil {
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
		if emb == nil {
			retriever = search.New(st, nil, slog.New(handler), settings)
		} else {
			retriever = search.New(st, emb, slog.New(handler), settings)
		}
	}
	api.Register(srv, api.Deps{
		Retriever: retriever,
		Policy:    policy.Settings{FullText: cfg.DisplayFullText, QuoteWords: cfg.DisplayQuoteWords},
		Keep:      cfg.SearchKeep,
		Log:       slog.New(handler),
	})
	mcp.Register(srv, mcp.Options{
		Retriever:    retriever,
		Policy:       policy.Settings{FullText: cfg.DisplayFullText, QuoteWords: cfg.DisplayQuoteWords},
		Keep:         cfg.SearchKeep,
		Name:         cfg.MCPName,
		Instructions: cfg.MCPInstructions,
		Log:          slog.New(handler),
	})
	var overrides usagepkg.Overrides = usagepkg.ConfigOverrides{
		Limits: usagepkg.Limits{DailyQuick: cfg.UsageDailyQuick, DailyResearch: cfg.UsageDailyResearch},
	}

	var invalidator *identity.Overrides

	// The admin screen and the quota overrides both need the Management API.
	// Without a client id and secret neither is wired, and the instance behaves
	// exactly as before.
	var mgmt *identity.Management
	if cfg.ManagementClientID != "" && cfg.ManagementClientSecret != "" {
		mgmtHTTP, err := identity.NewHTTPClient(cfg.IdentityCAFile)
		if err != nil {
			return nil, fmt.Errorf("identity.ca_file: %w", err)
		}
		mgmt, err = newManagement(cfg, logx.WithComponent(handler, "admin"), mgmtHTTP)
		if err != nil {
			return nil, err
		}
	}
	if mgmt != nil {
		invalidator = identity.NewOverrides(identity.OverridesSettings{
			Provider: mgmt,
			Defaults: identity.Limits{DailyQuick: cfg.UsageDailyQuick, DailyResearch: cfg.UsageDailyResearch},
			TTL:      5 * time.Minute,
			Log:      logx.WithComponent(handler, "identity"),
		})
		overrides = overrideAdapter{inner: invalidator}
	}

	// The limiter needs the database; without one chat stays unmetered.
	var limiter *usagepkg.Limiter
	if st != nil {
		limiter = usagepkg.NewLimiter(usagepkg.Config{
			Store:  st,
			Limits: usagepkg.Limits{DailyQuick: cfg.UsageDailyQuick, DailyResearch: cfg.UsageDailyResearch},
			Settings: usagepkg.Settings{
				DailyQuick: cfg.UsageDailyQuick, DailyResearch: cfg.UsageDailyResearch,
				MonthlyCapUSD: cfg.UsageMonthlyCapUSD,
			},
			Overrides: overrides,
			Prices:    model.NewPriceTable(cfg.Models.Prices),
			MaxOutput: cfg.UsageEstimateOutputTokens,
			HeadModel: headChatModel(cfg),
			Handler:   handler,
		})
	}

	var chatEng *chat.Engine
	var chain *model.Chain
	if retriever != nil && len(cfg.Models.ChatChain) > 0 {
		var err error
		chain, err = model.NewChainFromConfig(context.Background(), cfg.Models, cfg.ModelAPIKeys, &model.RefusalDetector{}, usagepkg.ChainRecorder{})
		if err != nil {
			return nil, err
		}
		if len(chain.Chat) > 0 {
			chatEng = chat.NewEngine(retriever, chain, slog.New(handler), cfg.SearchKeep)
		}
	}
	api.RegisterAuthConfig(srv, cfg.WebAuth)
	chatDescribe := model.DescribeChat(cfg.Models, cfg.ModelAPIKeys, chain)
	api.RegisterRuntime(srv, api.RuntimeDeps{Chat: chatDescribe})
	if st != nil {
		api.RegisterChat(srv, api.ChatDeps{
			Engine: chatEng, Store: st,
			Policy:          policy.Settings{FullText: cfg.DisplayFullText, QuoteWords: cfg.DisplayQuoteWords},
			MaxMessageBytes: cfg.SearchMaxQueryBytes, Prompts: prompts.Loader{},
			Limiter: api.UsageAdapter{Limiter: limiter},
			Log:     slog.New(handler),
		})

		// The admin screen needs the Management API. Without it the routes are
		// simply absent, so an instance with no auth server still starts.
		if mgmtClient, err := identity.NewHTTPClient(cfg.IdentityCAFile); err == nil {
			if mgmt, merr := newManagement(cfg, logx.WithComponent(handler, "admin"), mgmtClient); merr != nil {
				return nil, merr
			} else if mgmt != nil {
				admin.Register(srv, admin.Deps{
					Directory: mgmt,
					Usage:     admin.SettingsAdapter{Store: st},
					Log:       slog.New(handler),
				})
				admin.RegisterWrites(srv, admin.WriteDeps{
					Writer: mgmt, Overrides: invalidator,
					Settings:   admin.SettingsAdapter{Store: st},
					Roles:      adminRoles(mgmt),
					Connection: cfg.IdentityConnection,
					ResultURL:  cfg.WebAuth.LogoutRedirectURI,
					Log:        slog.New(handler),
				})
			}
		}
	}
	return srv, nil
}
