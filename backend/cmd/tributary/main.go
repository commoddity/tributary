// Command tributary starts the HTTP API.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/commoddity/tributary/backend/admin"
	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/balance"
	"github.com/commoddity/tributary/backend/branding"
	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/identity"
	"github.com/commoddity/tributary/backend/ingest"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/mcp"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/research"
	"github.com/commoddity/tributary/backend/server"
	"github.com/commoddity/tributary/backend/skills"
	"github.com/commoddity/tributary/backend/stack"
	usagepkg "github.com/commoddity/tributary/backend/usage"
	"github.com/commoddity/tributary/backend/websession"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "health" {
		os.Exit(runHealthProbe(os.Args[2:], os.Stdout, os.Stderr))
	}
	pprofEnabled, pprofAddr, err := parseServeArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "tributary: %v\n", err)
		os.Exit(2)
	}
	cfg, err := config.Open()
	if err != nil {
		fmt.Fprintf(os.Stderr, "tributary: %v\n", err)
		os.Exit(1)
	}

	handler := logx.NewHandler(os.Stderr, cfg.LogLevel)
	methods, err := skills.Load(cfg.ResearchMethodDirs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tributary: %v\n", err)
		os.Exit(1)
	}
	skills.LogLoaded(logx.WithComponent(handler, "skills"), methods)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	var st *store.Store
	checks := readyChecks(ctx, cfg.DatabaseURL, func(ctx context.Context, url string) (readier, error) {
		s, err := store.Open(ctx, url)
		if err != nil {
			return nil, err
		}
		st = s
		return s, nil
	})
	if st != nil {
		defer st.Close()
	}
	logx.WithComponent(handler, "server").Info("database_check", "outcome", "database_check", "status", checks[0].Status(ctx))

	authn, err := newAuthenticator(cfg, logx.WithComponent(handler, "identity"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "tributary: %v\n", err)
		os.Exit(1)
	}
	_ = authn.Refresh(ctx)

	if err := checkStartupSignUp(ctx, cfg, handler); err != nil {
		fmt.Fprintf(os.Stderr, "tributary: %v\n", err)
		os.Exit(1)
	}
	keyring, err := checkStartupKeys(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tributary: %v\n", err)
		os.Exit(1)
	}
	if st != nil && keyring != nil {
		st.UseKeyring(keyring)
	}
	srv, err := buildServer(cfg, handler, st, checks, authn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tributary: embed: invalid configuration: %v\n", err)
		os.Exit(1)
	}
	startPprof(ctx, pprofEnabled, pprofAddr, handler)

	if err := srv.Run(ctx); err != nil {
		os.Exit(1)
	}
}

func startPprof(ctx context.Context, enabled bool, addr string, handler slog.Handler) {
	if !enabled {
		return
	}
	if err := server.StartPprof(ctx, addr, handler); err != nil {
		logx.WithComponent(handler, "pprof").Error("listen", "outcome", "error", "operation", "listen", "error_class", fmt.Sprintf("%T", err), "error", err.Error())
	}
}

func parseServeArgs(args []string) (bool, string, error) {
	if len(args) == 0 {
		return false, "127.0.0.1:6060", nil
	}
	if args[0] != "serve" {
		return false, "127.0.0.1:6060", nil
	}
	args = args[1:]
	fs := flag.NewFlagSet("tributary serve", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	pprofFlag := fs.Bool("pprof", false, "enable the opt-in pprof profiling listener")
	pprofAddr := fs.String("pprof-addr", "127.0.0.1:6060", "loopback listen address for pprof")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return false, "", nil
		}
		return false, "", err
	}
	if fs.NArg() > 0 {
		return false, "", fmt.Errorf("serve: unexpected arguments")
	}
	return *pprofFlag, *pprofAddr, nil
}

const jwksMinRefresh = 30 * time.Second

// recentConversations adapts the store to the session handler's landing target.
// A nil store yields nil, which leaves the shell on its default route.
func recentConversations(st *store.Store) websession.RecentConversations {
	if st == nil {
		return nil
	}
	return conversationReader{st: st}
}

type conversationReader struct{ st *store.Store }

func (c conversationReader) LatestConversationID(ctx context.Context, owner string) (string, error) {
	return c.st.LatestConversationID(ctx, owner)
}

// newWebSession builds the browser session: one confidential OIDC client plus the
// in-memory store its tokens live in. It returns nil handlers when the web app is
// not configured, which leaves the bearer-token routes exactly as they were.
func newWebSession(cfg config.Config, handler slog.Handler, st *store.Store) (*websession.Handlers, error) {
	if cfg.WebAuth.Issuer == "" || cfg.WebAuth.ClientID == "" {
		return nil, nil
	}
	if cfg.WebAuth.ClientSecret == "" {
		return nil, errors.New("web_auth.client_secret is not configured; set TRIBUTARY_WEB_AUTH__CLIENT_SECRET")
	}
	httpClient, err := identity.NewHTTPClient(cfg.IdentityCAFile)
	if err != nil {
		return nil, fmt.Errorf("identity.ca_file: %w", err)
	}
	client, err := websession.NewClient(websession.ClientConfig{
		Issuer:       cfg.WebAuth.Issuer,
		ClientID:     cfg.WebAuth.ClientID,
		ClientSecret: cfg.WebAuth.ClientSecret,
		Audience:     cfg.WebAuth.Audience,
		RedirectURI:  cfg.WebAuth.RedirectURI,
		Scope:        "openid profile email offline_access",
	}, httpClient, nil)
	if err != nil {
		return nil, err
	}
	sessions := websession.SessionStore(websession.New(websession.Settings{Refresher: client}))
	if st != nil {
		sessions = websession.NewPostgres(websession.PostgresSettings{
			Repository: store.SessionRepository{Store: st},
			Refresher:  client,
			CacheTTL:   cfg.WebAuth.SessionCacheTTL,
		})
	}
	handlers, err := websession.NewHandlers(websession.HandlerConfig{
		Client:     client,
		Store:      sessions,
		Recent:     recentConversations(st),
		Secure:     !websession.IsLoopback(cfg.WebAuth.RedirectURI),
		PostLogout: cfg.WebAuth.LogoutRedirectURI,
		Log:        logx.WithComponent(handler, "websession"),
	})
	if err != nil {
		return nil, err
	}
	return handlers, nil
}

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

// headChatModel returns a callback priced against the live chat head when a chain
// exists, otherwise the configured default.
func headChatModel(cfg config.Config, chain **model.Chain) func() (string, string) {
	return func() (string, string) {
		if chain != nil && *chain != nil {
			if provider, modelID := (*chain).ChatHead(); modelID != "" {
				return provider, modelID
			}
		}
		if len(cfg.Models.ChatChain) == 0 {
			return "", ""
		}
		head := cfg.Models.ChatChain[0]
		return head.Provider, head.Model
	}
}

func buildServer(
	cfg config.Config,
	handler slog.Handler,
	st *store.Store,
	checks []server.ReadyCheck,
	authn auth.Authenticator,
) (*server.Server, error) {
	// The embedder needs the config.
	emb, err := stack.NewEmbedder(cfg)
	if err != nil {
		return nil, err
	}
	// The browser's session is built before the server so its middleware can be
	// part of the server's own configuration.
	webSession, err := newWebSession(cfg, handler, st)
	if err != nil {
		return nil, err
	}
	var sessionBearer func(http.Handler) http.Handler
	if webSession != nil {
		sessionBearer = webSession.Bearer
	}
	srv := server.New(server.Options{
		Listen: cfg.HTTPListen, ShutdownTimeout: cfg.ShutdownTimeout,
		Handler: handler, Auth: authn, Ready: checks,
		SessionBearer: sessionBearer,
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
	routes := server.Deps{}
	if cfg.AcceptWrites {
		routes.Ingest = &ingestDeps
	}
	retriever, err := stack.NewRetriever(cfg, st, emb, handler)
	if err != nil {
		return nil, err
	}
	routes.Retrieval = &api.Deps{
		Retriever: retriever,
		Policy:    policy.Settings{FullText: cfg.DisplayFullText, QuoteWords: cfg.DisplayQuoteWords},
		Keep:      cfg.SearchKeep,
		Log:       slog.New(handler),
	}
	if st != nil {
		routes.Retrieval.Documents = st
	}
	if cfg.AcceptMCP {
		routes.MCP = &mcp.Options{
			Retriever:    retriever,
			Policy:       policy.Settings{FullText: cfg.DisplayFullText, QuoteWords: cfg.DisplayQuoteWords},
			Keep:         cfg.SearchKeep,
			Name:         cfg.MCPName,
			Instructions: cfg.MCPInstructions,
			Log:          slog.New(handler),
		}
	}
	var overrides usagepkg.Overrides = usagepkg.ConfigOverrides{
		Limits: usagepkg.Limits{DailyQuick: cfg.UsageDailyQuick, DailyResearch: cfg.UsageDailyResearch},
	}

	var invalidator *identity.Overrides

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
	var chain *model.Chain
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
			Prices:    model.NewPricesFromConfig(cfg.Models),
			MaxOutput: cfg.UsageEstimateOutputTokens,
			HeadModel: headChatModel(cfg, &chain),
			Handler:   handler,
		})
		if st != nil {
			routes.Usage = &api.UsageDeps{Store: st, Overrides: limiter.Overrides, Log: slog.New(handler)}
		}
	}
	if retriever != nil && len(cfg.Models.ChatChain) > 0 {
		var err error
		prices := model.NewPricesFromConfig(cfg.Models)
		if err := model.RequirePrices(prices,
			model.ChainRefs(cfg.Models.ChatChain, cfg.Models.UtilityChain, cfg.Models.JudgeChain, cfg.Models.Providers)); err != nil {
			return nil, err
		}
		chain, err = model.NewChainFromConfig(context.Background(), cfg.Models, cfg.ModelAPIKeys, &model.RefusalDetector{}, usagepkg.ChainRecorder{})
		if err != nil {
			return nil, err
		}
		if st != nil {
			chain.UseResolver(stack.ProviderKeyResolver{Store: st})
		}
	}
	routes.WebAuth = &cfg.WebAuth
	if webSession != nil {
		routes.WebSession = webSession
		// Sessions expire on access, so an abandoned one would otherwise hold a
		// refresh token for the life of the process.
		srv.SetBackground(func(ctx context.Context) {
			ticker := time.NewTicker(15 * time.Minute)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					if n := webSession.Sweep(); n > 0 {
						logx.WithComponent(handler, "websession").Info("sweep", "outcome", "success", "dropped", n)
					}
				}
			}
		})
	}
	chatDescribe := model.DescribeChat(cfg.Models, cfg.ModelAPIKeys, chain)
	routes.Runtime = &api.RuntimeDeps{
		Chat: chatDescribe,
	}
	if st != nil {
		routes.Branding = &branding.Deps{Store: branding.StoreAdapter{Store: st}, Log: slog.New(handler)}
		svc, svcErr := stack.NewResearchService(cfg, st, retriever, chain, handler)
		if svcErr != nil {
			return nil, svcErr
		}
		// The empty state's examples: a stored pool, generated in the background so a new
		// chat never waits for a model call.
		pool := stack.NewSuggestionPool(st, retriever, chain, limiter, handler)
		routes.Research = &server.ResearchDeps{
			Runner:       svc,
			Suggestions:  &research.Suggester{Store: st},
			Log:          slog.New(handler),
			EvalClientID: cfg.EvalClientID,
		}
		clarifyDeps := api.ClarifyDeps{
			Runner: svc, Store: st,
			Policy:          policy.Settings{FullText: cfg.DisplayFullText, QuoteWords: cfg.DisplayQuoteWords},
			MaxMessageBytes: cfg.SearchMaxQueryBytes, Prompts: prompts.Loader{},
			Limiter: api.UsageAdapter{Limiter: limiter},
			Debug:   svc,
			Log:     slog.New(handler),
		}
		routes.Chat = &clarifyDeps
		srv.SetBackground(func(ctx context.Context) {
			svc.Steps()
			if pool != nil {
				go stack.SuggestionRefresher{
					Deps: pool, Log: logx.WithComponent(handler, "research"),
				}.Run(ctx)
			}
			if svc.Harvest.Retriever == nil || svc.Harvest.Model == nil {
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
				balanceStore := admin.BalanceAdapter{Store: st}
				instance := instanceBalance(cfg)
				read := admin.Deps{
					Directory: mgmt,
					Usage:     admin.SettingsAdapter{Store: st},
					Keys:      admin.ProviderKeyAdapter{Store: st},
					Chat:      chain,
					Balance:   admin.BalanceReaderFunc(balance.Read),
					Balances:  balanceStore,
					Reveal:    st,
					Instance:  instance,
					Pricing:   admin.PricingAdapter{Store: st},
					Log:       slog.New(handler),
				}
				write := admin.WriteDeps{
					Writer: mgmt, Overrides: invalidator,
					Settings:   admin.SettingsAdapter{Store: st},
					Keys:       admin.ProviderKeyAdapter{Store: st},
					Chat:       chain,
					Roles:      adminRoles(mgmt),
					Connection: cfg.IdentityConnection,
					ResultURL:  cfg.WebAuth.LogoutRedirectURI,
					Log:        slog.New(handler),
				}
				routes.Admin = &server.AdminDeps{Read: &read, Write: &write}
				srv.SetBackground(func(ctx context.Context) {
					admin.BalanceSampler{
						Reader: admin.BalanceReaderFunc(balance.Read), Store: balanceStore,
						Subjects: st, Instance: instance,
						Log: logx.WithComponent(handler, "admin"),
					}.Run(ctx)
				})
			}
		}
	}
	server.Mount(srv, routes)
	return srv, nil
}

func instanceBalance(cfg config.Config) admin.InstanceBalance {
	if len(cfg.Models.ChatChain) == 0 {
		return admin.InstanceBalance{}
	}
	head := cfg.Models.ChatChain[0]
	pc, ok := cfg.Models.Providers[head.Provider]
	if !ok {
		return admin.InstanceBalance{}
	}
	return admin.InstanceBalance{
		Provider: head.Provider, Kind: pc.Kind, BaseURL: pc.BaseURL,
		Key: cfg.ModelAPIKeys[head.Provider],
	}
}
