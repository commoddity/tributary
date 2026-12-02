// Package webui serves the embedded Astro static build when HTTP serve_web_ui is on.
package webui

import (
	"embed"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/commoddity/tributary/internal/server"
)

//go:embed all:dist
var tree embed.FS

// Register mounts the embedded UI on the server. Call only when config ServeWebUI is true.
func Register(s *server.Server) {
	root, err := fs.Sub(tree, "dist")
	if err != nil {
		panic("webui: dist: " + err.Error())
	}
	h := &handler{root: root}
	s.HandlePublic("GET /{$}", h)
	s.HandlePublic("GET /{path...}", h)
}

type handler struct{ root fs.FS }

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	reqPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if reqPath == "" {
		h.serveFile(w, r, "index.html")
		return
	}
	if reserved(reqPath) {
		http.NotFound(w, r)
		return
	}
	base := path.Base(reqPath)
	if strings.Contains(base, ".") {
		if h.serveFile(w, r, reqPath) {
			return
		}
		http.NotFound(w, r)
		return
	}
	if h.serveFile(w, r, path.Join(reqPath, "index.html")) {
		return
	}
	if strings.HasPrefix(reqPath, "read/") {
		if h.serveFile(w, r, "read/index.html") {
			return
		}
	}
	h.serveFile(w, r, "index.html")
}

func reserved(p string) bool {
	switch {
	case p == "healthz", p == "readyz", p == "mcp":
		return true
	case strings.HasPrefix(p, "v1/"):
		return true
	default:
		return false
	}
}

const htmlContentSecurityPolicy = "default-src 'self'; " +
	"script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data:; connect-src 'self'; media-src 'self' https:; " +
	"frame-src https://www.youtube-nocookie.com"

func (h *handler) serveFile(w http.ResponseWriter, r *http.Request, name string) bool {
	data, err := fs.ReadFile(h.root, name)
	if err != nil {
		return false
	}
	if ctype := mime.TypeByExtension(path.Ext(name)); ctype != "" {
		w.Header().Set("Content-Type", ctype)
		if strings.HasPrefix(ctype, "text/html") {
			w.Header().Set("Content-Security-Policy", htmlContentSecurityPolicy)
		}
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return true
	}
	w.Header().Set("Last-Modified", time.Unix(0, 0).UTC().Format(http.TimeFormat))
	_, err = w.Write(data)
	return err == nil
}
