package server

import (
	"log/slog"
	"net/http"

	"github.com/commoddity/tributary/backend/admin"
	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth"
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
}

// ResearchDeps is the research family.
type ResearchDeps struct {
	Runner api.ResearchRunner
	// Suggestions answers the empty state's example questions. Nil leaves the route
	// serving an empty list, so an instance with no suggester still opens a new chat.
	Suggestions api.SuggestionReader
	Log         *slog.Logger
}

// AdminDeps is the admin family. Either side may be nil when tests mount one half.
type AdminDeps struct {
	Read  *admin.Deps
	Write *admin.WriteDeps
}

// Mount registers every endpoint this process should serve from d.
func Mount(srv *Server, d Deps) {
	// Health and readiness are public so probes work without a token.
	srv.HandlePublic("GET /healthz", HealthHandler())
	srv.HandlePublic("GET /readyz", srv.ReadyHandler())
	srv.Handle("GET /v1/whoami", auth.ChatUse, WhoamiHandler())

	if d.WebAuth != nil {
		srv.HandlePublic("GET /v1/auth/config", api.AuthConfigHandler(*d.WebAuth))
	}
	// The browser's sign-in. Login and callback are public by necessity: the
	// point of them is that no session exists yet. Logout and session are public
	// for the same reason in reverse, and neither grants access to anything.
	if d.WebSession != nil {
		srv.HandlePublic("GET /v1/auth/login", http.HandlerFunc(d.WebSession.Login))
		srv.HandlePublic("GET /v1/auth/callback", http.HandlerFunc(d.WebSession.Callback))
		srv.HandlePublic("GET /v1/auth/logout", http.HandlerFunc(d.WebSession.Logout))
		srv.HandlePublic("GET /v1/auth/session", http.HandlerFunc(d.WebSession.Session))
	}
	if d.Runtime != nil {
		srv.Handle("GET /v1/runtime", auth.ChatUse, api.NewRuntime(*d.Runtime))
	}
	if d.Retrieval != nil {
		h := api.NewRetrieval(*d.Retrieval)
		srv.Handle("GET /v1/search", auth.ChatUse, h.GetSearch)
		srv.Handle("POST /v1/search", auth.ChatUse, h.PostSearch)
		srv.Handle("GET /v1/documents/{id}/content", auth.ChatUse, h.GetContent)
		srv.Handle("GET /v1/documents/{id}", auth.ChatUse, h.GetDocument)
		srv.Handle("POST /v1/expand", auth.ChatUse, h.PostExpand)
		srv.Handle("GET /v1/facets", auth.ChatUse, h.GetFacets)
	}
	if d.Chat != nil {
		h := api.NewClarify(*d.Chat)
		srv.Handle("POST /v1/research/{id}/clarify", auth.ResearchRun, h.Post)
		srv.Handle("GET /v1/conversations", auth.ChatUse, h.List)
		srv.Handle("GET /v1/conversations/{id}", auth.ChatUse, h.Get)
		srv.Handle("PATCH /v1/conversations/{id}", auth.ChatUse, h.Patch)
		srv.Handle("DELETE /v1/conversations/{id}", auth.ChatUse, h.Delete)
	}
	if d.Research != nil {
		h := api.NewResearch(d.Research.Runner, d.Research.Log)
		srv.Handle("POST /v1/research", auth.ResearchRun, h.Post)
		srv.Handle("GET /v1/research", auth.ResearchRun, h.List)
		// The empty state's examples. Registered under the research family but its own
		// reader: it is a cheap read a first paint waits on, not a job lookup.
		srv.Handle("GET /v1/research/suggestions", auth.ResearchRun,
			http.HandlerFunc(api.NewSuggestions(d.Research.Suggestions).Get))
		srv.Handle("GET /v1/research/methods", auth.ResearchRun, h.Methods)
		srv.Handle("GET /v1/research/sources", auth.ResearchRun, h.Sources)
		srv.Handle("GET /v1/research/{id}", auth.ResearchRun, h.Get)
		srv.Handle("PATCH /v1/research/{id}/plan", auth.ResearchRun, h.PatchPlan)
		srv.Handle("POST /v1/research/{id}/edit", auth.ResearchRun, h.Edit)
		srv.Handle("POST /v1/research/{id}/approve", auth.ResearchRun, h.Approve)
		srv.Handle("POST /v1/research/{id}/cancel", auth.ResearchRun, h.Cancel)
		srv.Handle("GET /v1/research/{id}/events", auth.ResearchRun, h.Events)
		srv.Handle("GET /v1/research/{id}/report", auth.ResearchRun, h.Report)
		srv.Handle("GET /v1/research/{id}/export.md", auth.ResearchRun, h.ExportMarkdown)
		srv.Handle("GET /v1/research/{id}/export.html", auth.ResearchRun, h.ExportHTML)
		srv.Handle("GET /v1/research/{id}/export.epub", auth.ResearchRun, h.ExportEPUB)
		// A thread holds several reports once it is followed up. Compiling writes one
		// combined report into the thread; the formats are the same renderer over it.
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
		}
		if d.Admin.Write != nil {
			write := admin.NewWrites(*d.Admin.Write)
			srv.Handle("POST /v1/admin/users", auth.AdminManage, write.Invite)
			srv.Handle("PUT /v1/admin/users/{id}/roles", auth.AdminManage, write.SetRoles)
			srv.Handle("PUT /v1/admin/users/{id}/limits", auth.AdminManage, write.SetLimits)
			srv.Handle("PUT /v1/admin/settings", auth.AdminManage, write.Save)
		}
	}
}
