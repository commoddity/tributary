package api_test

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/admin"
	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/branding"
	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/identity"
	"github.com/commoddity/tributary/backend/ingest"
	"github.com/commoddity/tributary/backend/mcp"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/server"
	"github.com/commoddity/tributary/backend/websession"
)

// mustClient returns a session client with an unreachable issuer: this test only
// needs the routes registered, never a sign-in.
func mustClient(t *testing.T) *websession.Client {
	t.Helper()
	c, err := websession.NewClient(websession.ClientConfig{
		Issuer:       "https://auth.example.test/",
		ClientID:     "tributary-web",
		ClientSecret: "test-secret",
		RedirectURI:  "https://app.example.test/v1/auth/callback",
	}, nil, nil)
	if err != nil {
		t.Fatalf("websession.NewClient: %v", err)
	}
	return c
}

func TestRoutesMatchSpec(t *testing.T) {
	tests := []struct {
		name     string
		spec     string
		patterns []string
		wantErr  bool
	}{
		{
			name:     "drops a path",
			spec:     "paths:\n  /healthz:\n    get: {}\n",
			patterns: []string{"GET /healthz", "GET /readyz"},
			wantErr:  true,
		},
		{
			name:     "match",
			spec:     "paths:\n  /healthz:\n    get: {}\n  /readyz:\n    get: {}\n",
			patterns: []string{"GET /readyz", "GET /healthz"},
			wantErr:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := api.CheckRoutes([]byte(tt.spec), tt.patterns)
			if tt.wantErr && err == nil {
				t.Fatal("expected error")
			}
			if !tt.wantErr && err != nil {
				t.Fatal(err)
			}
		})
	}

	t.Run("committed spec", func(t *testing.T) {
		spec, err := os.ReadFile("../openapi.yaml")
		if err != nil {
			t.Fatal(err)
		}
		srv := server.New(server.Options{Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil)})
		ingestDeps := ingest.Deps{Service: &ingest.FakeService{}, MaxDocuments: 1, MaxRequestBytes: 1, MaxDocumentBytes: 1}
		retrieval := api.Deps{Policy: policy.Settings{FullText: policy.All, QuoteWords: 60}, Keep: 12}
		runtime := api.RuntimeDeps{}
		chat := api.ClarifyDeps{Store: &store.Store{}, Policy: policy.Settings{FullText: policy.All, QuoteWords: 60}}
		mcpOpts := mcp.Options{Keep: 12, Name: "tributary", Instructions: "instructions"}
		adminRead := admin.Deps{Directory: adminFakeDirectory{}, Usage: adminFakeUsage{}, Pricing: adminFakePricing{}}
		adminWrite := admin.WriteDeps{Writer: adminFakeWriter{}, Overrides: nil, Settings: adminFakeSettings{}}
		session, err := websession.NewHandlers(websession.HandlerConfig{
			Client: mustClient(t), Store: websession.New(websession.Settings{}),
		})
		if err != nil {
			t.Fatal(err)
		}
		server.Mount(srv, server.Deps{
			Ingest: &ingestDeps, Retrieval: &retrieval, Runtime: &runtime, Chat: &chat,
			Research:   &server.ResearchDeps{},
			Usage:      &api.UsageDeps{Store: &openapiUsageStore{}},
			MCP:        &mcpOpts,
			Admin:      &server.AdminDeps{Read: &adminRead, Write: &adminWrite},
			Branding:   &branding.Deps{Store: openapiBrandingStore{}},
			WebAuth:    &config.WebAuthConfig{},
			WebSession: session,
		})
		if err := api.CheckRoutes(spec, srv.Patterns()); err != nil {
			t.Fatal(err)
		}
	})
}

// The admin fakes exist only so the route-coverage check sees every admin
// route. They answer nothing; no request is made in this test.
type adminFakeDirectory struct{}

func (adminFakeDirectory) ListUsers(context.Context) ([]identity.User, error) { return nil, nil }
func (adminFakeDirectory) ListRoles(context.Context) ([]identity.Role, error) { return nil, nil }
func (adminFakeDirectory) RoleMembers(context.Context, []string) (map[string][]string, error) {
	return nil, nil
}

type adminFakeUsage struct{}

func (adminFakeUsage) DailyCountsBySubject(context.Context, time.Time) (map[string]int, error) {
	return nil, nil
}
func (adminFakeUsage) MonthlySpend(context.Context, time.Time, string) (float64, error) {
	return 0, nil
}
func (adminFakeUsage) OutstandingReservations(context.Context, time.Time, string) (float64, error) {
	return 0, nil
}
func (adminFakeUsage) MonthlySpendBySubject(context.Context, time.Time) (map[string]float64, error) {
	return nil, nil
}
func (adminFakeUsage) OutstandingReservationsBySubject(context.Context, time.Time) (map[string]float64, error) {
	return nil, nil
}
func (adminFakeUsage) Settings(context.Context) (admin.UsageSettings, error) {
	return admin.UsageSettings{}, nil
}

type adminFakePricing struct{}

func (adminFakePricing) MonthPricing(context.Context, time.Time) ([]store.UserPricing, error) {
	return nil, nil
}
func (adminFakePricing) MonthJobsForSubject(context.Context, string, time.Time) ([]store.JobPricing, error) {
	return nil, nil
}

type adminFakeWriter struct{}

func (adminFakeWriter) CreateUser(context.Context, string, string, identity.Limits) (string, error) {
	return "", nil
}
func (adminFakeWriter) SetRoles(context.Context, string, []string) error { return nil }
func (adminFakeWriter) UpdateLimits(context.Context, string, identity.Limits) error {
	return nil
}
func (adminFakeWriter) PasswordChangeTicket(context.Context, string, string) (string, error) {
	return "", nil
}

type openapiBrandingStore struct{}

func (openapiBrandingStore) GetInstanceBranding(context.Context) (store.InstanceBranding, error) {
	return store.InstanceBranding{}, store.ErrBrandingNotFound
}

func (openapiBrandingStore) SaveInstanceBranding(context.Context, store.InstanceBranding) error {
	return nil
}

func (openapiBrandingStore) ClearInstanceBranding(context.Context) error { return nil }

type adminFakeSettings struct{}

func (adminFakeSettings) Settings(context.Context) (admin.UsageSettings, error) {
	return admin.UsageSettings{}, nil
}
func (adminFakeSettings) SaveSettings(context.Context, admin.UsageSettings) error { return nil }

type openapiUsageStore struct{}

func (openapiUsageStore) Settings(context.Context) (store.UsageSettings, error) {
	return store.UsageSettings{}, nil
}
func (openapiUsageStore) DailyQuickRequests(context.Context, string, time.Time) (int, error) {
	return 0, nil
}
func (openapiUsageStore) CountOwnedResearchJobsSince(context.Context, string, time.Time) (int, error) {
	return 0, nil
}
func (openapiUsageStore) CountOwnedResearchJobs(context.Context, string) (int, error) {
	return 0, nil
}
