package webui

import (
	"net/http"
	"strings"

	"github.com/commoddity/tributary/internal/server"
)

const offHintHTML = `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><title>Tributary</title></head>
<body>
<h1>Tributary API is running</h1>
<p>The browser UI is off (<code>http.serve_web_ui: false</code> or <code>TRIBUTARY_HTTP__SERVE_WEB_UI=false</code>).</p>
<ol>
<li><code>make web-build</code> (once, or use <code>make verify</code>)</li>
<li>Set <code>http.serve_web_ui: true</code> in your config or <code>export TRIBUTARY_HTTP__SERVE_WEB_UI=true</code></li>
<li>Restart <code>tributary serve</code></li>
</ol>
<p>Or use tracked <code>tributary.dev.yaml</code> and <code>make dev-up</code>.</p>
<p>Health: <a href="/healthz">/healthz</a> · <a href="/readyz">/readyz</a> (Bearer token required).</p>
</body>
</html>
`

// RegisterOffHint serves GET / when the embedded UI is disabled (headless mode).
func RegisterOffHint(s *server.Server) {
	s.HandlePublic("GET /{$}", http.HandlerFunc(offHint))
}

func offHint(w http.ResponseWriter, r *http.Request) {
	if strings.Contains(r.Header.Get("Accept"), "text/html") {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(offHintHTML))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte(`{"error":"not_found","message":"not found"}`))
}
