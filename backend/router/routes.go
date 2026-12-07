// Package router is the HTTP route table. It is the only package that
// registers endpoints. Handler bodies stay in the packages that own them.
package router

import (
	"log/slog"

	"github.com/commoddity/tributary/backend/admin"
	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/ingest"
	"github.com/commoddity/tributary/backend/mcp"
	"github.com/commoddity/tributary/backend/server"
)

// Deps is everything the route table binds. A nil chat, research, or admin
// value omits that family, which is how an instance without a database or
// without the Management API starts.
type Deps struct {
	Ingest    ingest.Deps
	Retrieval api.Deps
	MCP       mcp.Options
	WebAuth   config.WebAuthConfig
	Runtime   api.RuntimeDeps
	Chat      *api.ChatDeps
	Research  *Research
	Admin     *Admin
}

// Research is the research family. It is mounted only when the database is open.
type Research struct {
	Runner api.ResearchRunner
	Log    *slog.Logger
}

// Admin is the admin family. It is mounted only when the Management API is configured.
type Admin struct {
	Read  admin.Deps
	Write admin.WriteDeps
}

// Mount registers every endpoint that this process serves.
func Mount(srv *server.Server, d Deps) {
	MountShell(srv)
	MountIngest(srv, d.Ingest)
	MountRetrieval(srv, d.Retrieval)
	MountMCP(srv, d.MCP)
	MountAuthConfig(srv, d.WebAuth)
	MountRuntime(srv, d.Runtime)
	if d.Chat != nil {
		MountChat(srv, *d.Chat)
	}
	if d.Research != nil {
		MountResearch(srv, d.Research.Runner, d.Research.Log)
	}
	if d.Admin != nil {
		MountAdmin(srv, d.Admin.Read)
		MountAdminWrites(srv, d.Admin.Write)
	}
}

// MountShell registers health, readiness, and whoami.
func MountShell(srv *server.Server) {
	// Health and readiness are public so probes work without a token.
	srv.HandlePublic("GET /healthz", server.HealthHandler())
	srv.HandlePublic("GET /readyz", srv.ReadyHandler())
	srv.Handle("GET /v1/whoami", auth.ChatUse, server.WhoamiHandler())
}

// MountAuthConfig registers the public browser sign-in settings.
func MountAuthConfig(srv *server.Server, cfg config.WebAuthConfig) {
	srv.HandlePublic("GET /v1/auth/config", api.AuthConfigHandler(cfg))
}

// MountRuntime registers the runtime description.
func MountRuntime(srv *server.Server, d api.RuntimeDeps) {
	srv.Handle("GET /v1/runtime", auth.ChatUse, api.NewRuntime(d))
}

// MountRetrieval registers search, document reads, expand, and facets.
func MountRetrieval(srv *server.Server, d api.Deps) {
	h := api.NewRetrieval(d)
	srv.Handle("GET /v1/search", auth.ChatUse, h.GetSearch)
	srv.Handle("POST /v1/search", auth.ChatUse, h.PostSearch)
	srv.Handle("GET /v1/documents/{id}/content", auth.ChatUse, h.GetContent)
	srv.Handle("GET /v1/documents/{id}", auth.ChatUse, h.GetDocument)
	srv.Handle("POST /v1/expand", auth.ChatUse, h.PostExpand)
	srv.Handle("GET /v1/facets", auth.ChatUse, h.GetFacets)
}

// MountChat registers chat and conversation routes.
func MountChat(srv *server.Server, d api.ChatDeps) {
	h := api.NewChat(d)
	srv.Handle("POST /v1/chat", auth.ChatUse, h.Post)
	srv.Handle("GET /v1/conversations", auth.ChatUse, h.List)
	srv.Handle("GET /v1/conversations/{id}", auth.ChatUse, h.Get)
	srv.Handle("PATCH /v1/conversations/{id}", auth.ChatUse, h.Patch)
	srv.Handle("DELETE /v1/conversations/{id}", auth.ChatUse, h.Delete)
}

// MountResearch registers the research job routes.
func MountResearch(srv *server.Server, runner api.ResearchRunner, log *slog.Logger) {
	h := api.NewResearch(runner, log)
	srv.Handle("POST /v1/research", auth.ResearchRun, h.Post)
	srv.Handle("GET /v1/research", auth.ResearchRun, h.List)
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
}

// MountIngest registers document write and reconcile routes.
func MountIngest(srv *server.Server, d ingest.Deps) {
	h := ingest.NewHandlers(d)
	srv.Handle("PUT /v1/documents", auth.IngestWrite, h.PutDocuments)
	srv.Handle("DELETE /v1/documents", auth.IngestWrite, h.Delete)
	srv.Handle("POST /v1/providers/{provider}/reconcile", auth.IngestWrite, h.Reconcile)
	srv.Handle("GET /v1/ingest/runs/{id}", auth.IngestWrite, h.GetRun)
}

// MountMCP registers the MCP endpoint.
func MountMCP(srv *server.Server, opts mcp.Options) {
	srv.Handle("POST /mcp", auth.MCPRead, mcp.HTTPHandler(opts))
}

// MountAdmin registers the admin read routes.
func MountAdmin(srv *server.Server, d admin.Deps) {
	h := admin.NewRead(d)
	srv.Handle("GET /v1/admin/users", auth.AdminManage, h.ListUsers)
	srv.Handle("GET /v1/admin/settings", auth.AdminManage, h.GetSettings)
	srv.Handle("GET /v1/admin/spend", auth.AdminManage, h.GetSpend)
}

// MountAdminWrites registers the admin mutation routes.
func MountAdminWrites(srv *server.Server, d admin.WriteDeps) {
	h := admin.NewWrites(d)
	srv.Handle("POST /v1/admin/users", auth.AdminManage, h.Invite)
	srv.Handle("PUT /v1/admin/users/{id}/roles", auth.AdminManage, h.SetRoles)
	srv.Handle("PUT /v1/admin/users/{id}/limits", auth.AdminManage, h.SetLimits)
	srv.Handle("PUT /v1/admin/settings", auth.AdminManage, h.Save)
}
