package api

import (
	"net/http"

	"github.com/commoddity/tributary/internal/auth"
	"github.com/commoddity/tributary/internal/model"
)

// RuntimeDeps exposes non-secret process capabilities for the web UI.
type RuntimeDeps struct {
	Chat model.ChatDescribe
}

type runtimeHandler struct {
	chat model.ChatDescribe
}

// RegisterRuntime mounts GET /v1/runtime.
func RegisterRuntime(srv interface {
	Handle(pattern string, perm auth.Permission, h http.Handler)
}, d RuntimeDeps) {
	h := &runtimeHandler{chat: d.Chat}
	srv.Handle("GET /v1/runtime", auth.ChatUse, http.HandlerFunc(h.getRuntime))
}

func (h *runtimeHandler) getRuntime(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"chat": h.chat})
}
