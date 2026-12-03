package mcp

import (
	"log/slog"
	"net/http"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/commoddity/tributary/internal/auth"
	"github.com/commoddity/tributary/internal/logx"
	"github.com/commoddity/tributary/internal/policy"
	"github.com/commoddity/tributary/internal/search"
	"github.com/commoddity/tributary/internal/server"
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

// Register mounts the stateless MCP endpoint at /mcp.
func Register(srv *server.Server, opts Options) {
	session := NewServer(opts)
	handler := sdkmcp.NewStreamableHTTPHandler(func(*http.Request) *sdkmcp.Server { return session }, &sdkmcp.StreamableHTTPOptions{
		Stateless: true, JSONResponse: true,
	})
	srv.Handle("POST /mcp", auth.MCPRead, handler)
}
