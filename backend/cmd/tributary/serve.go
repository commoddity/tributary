package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/commoddity/tributary/backend/admin"
	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/chat"
	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/identity"
	"github.com/commoddity/tributary/backend/ingest"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/mcp"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/research"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/server"
	"github.com/commoddity/tributary/backend/skills"
	usagepkg "github.com/commoddity/tributary/backend/usage"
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
	emb, err := newEmbedder(cfg)
	if err != nil {
		return nil, err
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
	ingestDeps := ingest.Deps{
		Service: svc, MaxDocuments: cfg.MaxDocuments, MaxRequestBytes: cfg.MaxRequestBytes,
		MaxDocumentBytes: cfg.MaxDocumentBytes, Log: logx.WithComponent(handler, "ingest"),
	}
	routes := server.Deps{Ingest: &ingestDeps}
	retriever, err := newRetriever(cfg, st, emb, handler)
	if err != nil {
		return nil, err
	}
	routes.Retrieval = &api.Deps{
		Retriever: retriever,
		Policy:    policy.Settings{FullText: cfg.DisplayFullText, QuoteWords: cfg.DisplayQuoteWords},
		Keep:      cfg.SearchKeep,
		Log:       slog.New(handler),
	}
	routes.MCP = &mcp.Options{
		Retriever:    retriever,
		Policy:       policy.Settings{FullText: cfg.DisplayFullText, QuoteWords: cfg.DisplayQuoteWords},
		Keep:         cfg.SearchKeep,
		Name:         cfg.MCPName,
		Instructions: cfg.MCPInstructions,
		Log:          slog.New(handler),
	}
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
			chatEng.Budget = reading.Budget{
				Tokens:      cfg.ChatContextBudgetTokens,
				MinPassages: cfg.ChatMinPassages,
			}
		}
	}
	routes.WebAuth = &cfg.WebAuth
	chatDescribe := model.DescribeChat(cfg.Models, cfg.ModelAPIKeys, chain)
	routes.Runtime = &api.RuntimeDeps{Chat: chatDescribe}
	if st != nil {
		chatDeps := api.ChatDeps{
			Engine: chatEng, Store: st,
			Policy:          policy.Settings{FullText: cfg.DisplayFullText, QuoteWords: cfg.DisplayQuoteWords},
			MaxMessageBytes: cfg.SearchMaxQueryBytes, Prompts: prompts.Loader{},
			Limiter: api.UsageAdapter{Limiter: limiter},
			Log:     slog.New(handler),
		}
		routes.Chat = &chatDeps
		svc := researchService(cfg, st, retriever, chain, handler)
		routes.Research = &server.ResearchDeps{Runner: svc, Log: slog.New(handler)}
		srv.SetBackground(func(ctx context.Context) {
			svc.Steps()
			if svc.Harvest.Retriever == nil || svc.Harvest.Model == nil {
				// No retrieval or model configured: a job stays in harvesting
				// rather than failing at the first tool call.
				return
			}
			(&research.Worker{Engine: svc.Engine, Hub: svc.Hub, Log: logx.WithComponent(handler, "research")}).Run(ctx)
		})
		// The admin screen needs the Management API. Without it the routes are
		// simply absent, so an instance with no auth server still starts.
		if mgmtClient, err := identity.NewHTTPClient(cfg.IdentityCAFile); err == nil {
			if mgmt, merr := newManagement(cfg, logx.WithComponent(handler, "admin"), mgmtClient); merr != nil {
				return nil, merr
			} else if mgmt != nil {
				read := admin.Deps{
					Directory: mgmt,
					Usage:     admin.SettingsAdapter{Store: st},
					Log:       slog.New(handler),
				}
				write := admin.WriteDeps{
					Writer: mgmt, Overrides: invalidator,
					Settings:   admin.SettingsAdapter{Store: st},
					Roles:      adminRoles(mgmt),
					Connection: cfg.IdentityConnection,
					ResultURL:  cfg.WebAuth.LogoutRedirectURI,
					Log:        slog.New(handler),
				}
				routes.Admin = &server.AdminDeps{Read: &read, Write: &write}
			}
		}
	}
	server.Mount(srv, routes)
	return srv, nil
}

func researchService(cfg config.Config, st *store.Store, retriever search.Retriever, chain *model.Chain, handler slog.Handler) *research.Service {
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
		// Research gets its own view of the chain, so research.temperature reaches the
		// research steps and not the chat path that shares the same chain.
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
		// The writer reads the passage a citation points at, not only the sentence the
		// harvest clipped. The stored quote averages under 200 characters and the chunk it
		// came from over 1,800, so a writer given only the sentence makes claims about an
		// argument it cannot see — and the citation then fails against the section a reader
		// would open when they click it.
		PassageText: func(ctx context.Context, chunkID int64) (string, bool) {
			texts, err := st.ListChunkTexts(ctx, []int64{chunkID})
			if err != nil || len(texts) == 0 {
				return "", false
			}
			return texts[0].Text, true
		},
	}
	return &research.Service{
		Engine: &research.Engine{
			Backend: research.StoreBackend{Store: st}, BudgetUSD: budget, Lease: lease,
			Log: log,
		},
		Model: mdl, MethodNames: methods, Ground: ground, Store: st,
		Harvest: deps, Hub: hub, Methods: &catalog, Writer: writer,
		Conversations: st, Log: log,
	}
}
