package api

import (
	"net/http"

	"github.com/commoddity/tributary/backend/model"
)

// DebugRuntime reports the debug switches this instance has turned on.
type DebugRuntime struct {
	ResearchExport bool `json:"research_export"`
}

// RuntimeDeps exposes non-secret process capabilities for the web UI.
type RuntimeDeps struct {
	Chat  model.ChatDescribe
	Debug DebugRuntime
}

type runtimeHandler struct {
	chat  model.ChatDescribe
	debug DebugRuntime
}

// NewRuntime builds the runtime handler.
func NewRuntime(d RuntimeDeps) http.Handler {
	h := &runtimeHandler{chat: d.Chat, debug: d.Debug}
	return http.HandlerFunc(h.getRuntime)
}

func (h *runtimeHandler) getRuntime(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"chat": h.chat, "debug": h.debug})
}
