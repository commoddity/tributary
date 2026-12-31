package server

import (
	"log/slog"
	"net/http"

	"github.com/commoddity/tributary/backend/admin"
	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/branding"
	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/ingest"
	"github.com/commoddity/tributary/backend/mcp"
	"github.com/commoddity/tributary/backend/websession"
)

// Deps is everything the route table binds. A nil value omits that family,
// which is how tests register a subset or how an instance without a database
// or Management API starts.
type Deps struct {
	Ingest     *ingest.Deps
	Retrieval  *api.Deps
	MCP        *mcp.Options
	WebAuth    *config.WebAuthConfig
	WebSession *websession.Handlers
	Runtime    *api.RuntimeDeps
	Chat       *api.ClarifyDeps
	Research   *ResearchDeps
	Admin      *AdminDeps
	Usage      *api.UsageDeps
	Branding   *branding.Deps
}

// ResearchDeps is the research family.
type ResearchDeps struct {
	Runner api.ResearchRunner
	// Suggestions answers the empty state's example questions. Nil leaves the route
	// serving an empty list, so an instance with no suggester still opens a new chat.
	Suggestions  api.SuggestionReader
	Log          *slog.Logger
	EvalClientID string
}

// AdminDeps is the admin family. Either side may be nil when tests mount one half.
type AdminDeps struct {
	Read  *admin.Deps
	Write *admin.WriteDeps
}

// Mount registers every endpoint this process should serve from d.
func Mount(srv *Server, d Deps) {
	srv.HandlePublic("GET /healthz", HealthHandler())
	srv.HandlePublic("GET /readyz", srv.ReadyHandler())
	srv.Handle("GET /v1/whoami", auth.ChatUse, WhoamiHandler())

	if d.WebAuth != nil {
		srv.HandlePublic("GET /v1/auth/config", api.AuthConfigHandler(*d.WebAuth))
	}
	if d.WebSession != nil {
		srv.HandlePublic("GET /v1/auth/login", http.HandlerFunc(d.WebSession.Login))
		srv.HandlePublic("GET /v1/auth/callback", http.HandlerFunc(d.WebSession.Callback))
		srv.HandlePublic("GET /v1/auth/logout", http.HandlerFunc(d.WebSession.Logout))
		srv.HandlePublic("GET /v1/auth/session", http.HandlerFunc(d.WebSession.Session))
	}
	if d.Runtime != nil {
		srv.Handle("GET /v1/runtime", auth.ChatUse, api.NewRuntime(*d.Runtime))
	}
	if d.Usage != nil {
		srv.Handle("GET /v1/usage/me", auth.ChatUse, api.NewUsage(*d.Usage))
	}
	if d.Branding != nil {
		h := branding.New(*d.Branding)
		srv.HandlePublic("GET /v1/branding/logo", h.PublicLogo)
		srv.HandlePublic("GET /v1/branding/favicon", h.PublicFavicon)
		srv.HandlePublic("GET /v1/branding/meta", h.PublicMeta)
		srv.HandlePublic("GET /v1/branding/og-image", h.PublicOGImage)
		srv.HandlePublic("GET /robots.txt", h.PublicRobots)
		srv.Handle("PUT /v1/admin/branding/logo", auth.AdminManage, h.PutAdmin)
		srv.Handle("DELETE /v1/admin/branding/logo", auth.AdminManage, h.DelAdmin)
	}
	if d.Retrieval != nil {
		h := api.NewRetrieval(*d.Retrieval)
		srv.Handle("GET /v1/search", auth.ChatUse, h.GetSearch)
		srv.Handle("POST /v1/search", auth.ChatUse, h.PostSearch)
		srv.Handle("GET /v1/documents/{id}/content", auth.ChatUse, h.GetContent)
		srv.Handle("GET /v1/documents/{id}", auth.ChatUse, h.GetDocument)
		srv.Handle("POST /v1/expand", auth.ChatUse, h.PostExpand)
		srv.Handle("GET /v1/facets", auth.ChatUse, h.GetFacets)
		srv.Handle("GET /v1/corpus/stats", auth.ChatUse, h.GetCorpus)
		srv.Handle("GET /v1/documents", auth.ChatUse, h.GetDocuments)
		srv.Handle("GET /v1/favourites", auth.ChatUse, h.GetFavourites)
		srv.Handle("PUT /v1/favourites", auth.ChatUse, h.PutFavourite)
		srv.Handle("DELETE /v1/favourites/{id}", auth.ChatUse, h.DeleteFavourite)
	}
	if d.Chat != nil {
		h := api.NewClarify(*d.Chat)
		srv.Handle("POST /v1/research/{id}/clarify", auth.ResearchRun, h.Post)
		srv.Handle("GET /v1/conversations", auth.ChatUse, h.List)
		srv.Handle("GET /v1/conversations/{id}", auth.ChatUse, h.Get)
		srv.Handle("GET /v1/conversations/{id}/debug.json", auth.AdminManage, h.DebugExport)
		srv.Handle("PATCH /v1/conversations/{id}", auth.ChatUse, h.Patch)
		srv.Handle("DELETE /v1/conversations/{id}", auth.ChatUse, h.Delete)
	}
	if d.Research != nil {
		h := api.NewResearch(d.Research.Runner, d.Research.Log, api.ResearchOptions{EvalClientID: d.Research.EvalClientID})
		srv.Handle("POST /v1/research", auth.ResearchRun, h.Post)
		srv.Handle("GET /v1/research", auth.ResearchRun, h.List)
		srv.Handle("GET /v1/research/suggestions", auth.ResearchRun,
			http.HandlerFunc(api.NewSuggestions(d.Research.Suggestions).Get))
		srv.Handle("GET /v1/research/methods", auth.ResearchRun, h.Methods)
		srv.Handle("GET /v1/research/sources", auth.ResearchRun, h.Sources)
		srv.Handle("POST /v1/research/status", auth.ResearchRun, h.PlanningStatus)
		srv.Handle("GET /v1/research/{id}", auth.ResearchRun, h.Get)
		srv.Handle("PATCH /v1/research/{id}/plan", auth.ResearchRun, h.PatchPlan)
		srv.Handle("PATCH /v1/research/{id}/open-questions", auth.ResearchRun, h.SaveOpenQuestions)
		srv.Handle("POST /v1/research/{id}/edit", auth.ResearchRun, h.Edit)
		srv.Handle("POST /v1/research/{id}/approve", auth.ResearchRun, h.Approve)
		srv.Handle("POST /v1/research/{id}/cancel", auth.ResearchRun, h.Cancel)
		srv.Handle("POST /v1/research/{id}/stop", auth.ResearchRun, h.Stop)
		srv.Handle("POST /v1/research/{id}/clear-checkpoint", auth.ResearchRun, h.ClearCheckpoint)
		srv.Handle("GET /v1/research/{id}/events", auth.ResearchRun, h.Events)
		srv.Handle("GET /v1/research/{id}/report", auth.ResearchRun, h.Report)
		srv.Handle("GET /v1/research/{id}/export.md", auth.ResearchRun, h.ExportMarkdown)
		srv.Handle("GET /v1/research/{id}/export.html", auth.ResearchRun, h.ExportHTML)
		srv.Handle("GET /v1/research/{id}/export.epub", auth.ResearchRun, h.ExportEPUB)
		srv.Handle("POST /v1/research/{id}/compile", auth.ResearchRun, h.Compile)
		srv.Handle("GET /v1/research/{id}/compile.md", auth.ResearchRun, h.CompileMarkdown)
		srv.Handle("GET /v1/research/{id}/compile.html", auth.ResearchRun, h.CompileHTML)
		srv.Handle("GET /v1/research/{id}/compile.epub", auth.ResearchRun, h.CompileEPUB)
	}
	if d.Ingest != nil {
		h := ingest.NewHandlers(*d.Ingest)
		srv.Handle("PUT /v1/documents", auth.IngestWrite, h.PutDocuments)
		srv.Handle("DELETE /v1/documents", auth.IngestWrite, h.Delete)
		srv.Handle("POST /v1/providers/{provider}/reconcile", auth.IngestWrite, h.Reconcile)
		srv.Handle("GET /v1/ingest/runs/{id}", auth.IngestWrite, h.GetRun)
	}
	if d.MCP != nil {
		srv.Handle("POST /mcp", auth.MCPRead, mcp.HTTPHandler(*d.MCP))
	}
	if d.Admin != nil {
		if d.Admin.Read != nil {
			read := admin.NewRead(*d.Admin.Read)
			srv.Handle("GET /v1/admin/users", auth.AdminManage, read.ListUsers)
			srv.Handle("GET /v1/admin/settings", auth.AdminManage, read.GetSettings)
			srv.Handle("GET /v1/admin/spend", auth.AdminManage, read.GetSpend)
			srv.Handle("GET /v1/admin/balance", auth.AdminManage, read.GetBalance)
			srv.Handle("GET /v1/admin/users/{id}/balance", auth.AdminManage, read.GetUserBalance)
			srv.Handle("GET /v1/admin/pricing", auth.AdminManage, read.GetPricing)
			srv.Handle("GET /v1/admin/users/{id}/pricing", auth.AdminManage, read.GetUserPricing)
		}
		if d.Admin.Write != nil {
			write := admin.NewWrites(*d.Admin.Write)
			srv.Handle("POST /v1/admin/users", auth.AdminManage, write.Invite)
			srv.Handle("PUT /v1/admin/users/{id}/roles", auth.AdminManage, write.SetRoles)
			srv.Handle("PUT /v1/admin/users/{id}/limits", auth.AdminManage, write.SetLimits)
			srv.Handle("PUT /v1/admin/users/{id}/key", auth.AdminManage, write.SetKey)
			srv.Handle("PUT /v1/admin/settings", auth.AdminManage, write.Save)
		}
	}
}
