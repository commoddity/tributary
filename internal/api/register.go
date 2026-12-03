package api

import (
	"log/slog"
	"net/http"

	"github.com/commoddity/tributary/internal/auth"
	"github.com/commoddity/tributary/internal/logx"
	"github.com/commoddity/tributary/internal/policy"
	"github.com/commoddity/tributary/internal/search"
	"github.com/commoddity/tributary/internal/server"
)

const (
	defaultMaxChars  = 4000
	maxMaxChars      = 20000
	maxSectionBytes  = 256
	maxSectionValues = 16
	maxSearchBody    = 65536
	maxExpandBody    = 4096
)

// Deps wires the retrieval HTTP handlers.
type Deps struct {
	Retriever search.Retriever
	Policy    policy.Settings
	Keep      int
	Log       *slog.Logger
}

type handler struct {
	deps Deps
	log  *slog.Logger
}

// Register mounts the retrieval routes on srv.
func Register(srv *server.Server, d Deps) {
	if d.Log == nil {
		d.Log = slog.New(slog.DiscardHandler)
	}
	h := &handler{deps: d, log: logx.WithComponent(d.Log.Handler(), "api")}
	srv.Handle("GET /v1/search", auth.ChatUse, http.HandlerFunc(h.getSearch))
	srv.Handle("POST /v1/search", auth.ChatUse, http.HandlerFunc(h.postSearch))
	srv.Handle("GET /v1/documents/{id}/content", auth.ChatUse, http.HandlerFunc(h.getContent))
	srv.Handle("GET /v1/documents/{id}", auth.ChatUse, http.HandlerFunc(h.getDocument))
	srv.Handle("POST /v1/expand", auth.ChatUse, http.HandlerFunc(h.postExpand))
	srv.Handle("GET /v1/facets", auth.ChatUse, http.HandlerFunc(h.getFacets))
}
