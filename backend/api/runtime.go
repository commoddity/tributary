package api

import (
	"net/http"

	"github.com/commoddity/tributary/backend/buildinfo"
	"github.com/commoddity/tributary/backend/model"
)

// RuntimeDeps exposes non-secret process capabilities for the web UI.
type RuntimeDeps struct {
	Chat model.ChatDescribe
}

type runtimeHandler struct {
	chat model.ChatDescribe
}

// NewRuntime builds the runtime handler.
func NewRuntime(d RuntimeDeps) http.Handler {
	h := &runtimeHandler{chat: d.Chat}
	return http.HandlerFunc(h.getRuntime)
}

func (h *runtimeHandler) getRuntime(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"chat": h.chat, "version": buildinfo.Version()})
}
