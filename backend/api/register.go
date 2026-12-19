package api

import (
	"log/slog"
	"net/http"

	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/search"
)

const (
	defaultMaxChars  = 4000
	maxMaxChars      = 20_000
	maxSectionBytes  = 256
	maxSectionValues = 16
	maxSearchBody    = 65_536
	maxExpandBody    = 4096
)

// Deps wires the retrieval HTTP handlers.
type Deps struct {
	Retriever search.Retriever
	Policy    policy.Settings
	Keep      int
	Log       *slog.Logger
	Documents DocumentBrowser
}

type handler struct {
	deps Deps
	log  *slog.Logger
}

// RetrievalHandlers are the retrieval routes, bound by the router.
type RetrievalHandlers struct {
	GetSearch       http.Handler
	PostSearch      http.Handler
	GetContent      http.Handler
	GetDocument     http.Handler
	PostExpand      http.Handler
	GetFacets       http.Handler
	GetCorpus       http.Handler
	GetDocuments    http.Handler
	GetFavourites   http.Handler
	PutFavourite    http.Handler
	DeleteFavourite http.Handler
}

// NewRetrieval builds the retrieval handlers.
func NewRetrieval(d Deps) RetrievalHandlers {
	if d.Log == nil {
		d.Log = slog.New(slog.DiscardHandler)
	}
	h := &handler{deps: d, log: logx.WithComponent(d.Log.Handler(), "api")}
	return RetrievalHandlers{
		GetSearch:       http.HandlerFunc(h.getSearch),
		PostSearch:      http.HandlerFunc(h.postSearch),
		GetContent:      http.HandlerFunc(h.getContent),
		GetDocument:     http.HandlerFunc(h.getDocument),
		PostExpand:      http.HandlerFunc(h.postExpand),
		GetFacets:       http.HandlerFunc(h.getFacets),
		GetCorpus:       http.HandlerFunc(h.getCorpusStats),
		GetDocuments:    http.HandlerFunc(h.getDocuments),
		GetFavourites:   http.HandlerFunc(h.getFavourites),
		PutFavourite:    http.HandlerFunc(h.putFavourite),
		DeleteFavourite: http.HandlerFunc(h.deleteFavouriteByID),
	}
}
