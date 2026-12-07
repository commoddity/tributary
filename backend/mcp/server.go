package mcp

import (
	"log/slog"
	"net/http"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/search"
)

const version = "0.1.0"

// Options configures the MCP server.
type Options struct {
	Retriever    search.Retriever
	Policy       policy.Settings
	Keep         int
	Name         string
	Instructions string
	Log          *slog.Logger
}

type svc struct {
	ret  search.Retriever
	pol  policy.Settings
	keep int
	log  *slog.Logger
}

// NewServer registers the read-only tools and returns the SDK server.
func NewServer(opts Options) *sdkmcp.Server {
	if opts.Log == nil {
		opts.Log = slog.New(slog.DiscardHandler)
	}
	s := &svc{
		ret: opts.Retriever, pol: opts.Policy, keep: opts.Keep,
		log: logx.WithComponent(opts.Log.Handler(), "mcp"),
	}
	srv := sdkmcp.NewServer(&sdkmcp.Implementation{Name: opts.Name, Version: version}, &sdkmcp.ServerOptions{
		Instructions: opts.Instructions,
	})
	sdkmcp.AddTool(srv, tool("search", "Search passages by a natural-language query and optional filters."), s.search)
	sdkmcp.AddTool(srv, tool("fetch", "Read one page of a document by id."), s.fetch)
	sdkmcp.AddTool(srv, tool("expand", "Read the section or window that contains a chunk."), s.expand)
	sdkmcp.AddTool(srv, tool("list_facets", "List topics, sources, kinds, and publication months."), s.facets)
	return srv
}

func tool(name, description string) *sdkmcp.Tool {
	return &sdkmcp.Tool{
		Name: name, Description: description,
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}
}

// HTTPHandler is the stateless MCP endpoint, bound by the router at POST /mcp.
func HTTPHandler(opts Options) http.Handler {
	session := NewServer(opts)
	return sdkmcp.NewStreamableHTTPHandler(func(*http.Request) *sdkmcp.Server { return session }, &sdkmcp.StreamableHTTPOptions{
		Stateless: true, JSONResponse: true,
	})
}
